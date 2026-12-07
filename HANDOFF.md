# sing-box ZeroTier Endpoint 交接

更新于 2026-12-07 14:31（Asia/Shanghai）。

全局规则以 [`moosetk/agent-guide`](https://github.com/moosetk/agent-guide) 为准；本仓库短抄与红线见 `AGENTS.md`。换手前先读本文件。

## 2026-12-07 诊断补充（GitHub Actions 真机复现，未合并任何引擎改动）

在临时诊断分支（已删除，不合并）上给 zerotier-go 加了只写日志的钩子，用 Linux arm64 / amd64 GitHub-hosted runner 真实 join owner 网络 `dea1cf6acb5e6277`，并在同一 job 里用官方 ZeroTier One 对照（先停 sing-box）。

- 运行：[`47772691674`](https://github.com/moosetk/sing-box/actions/runs/47772691674)（owner 网络）、[`47771221788`](https://github.com/moosetk/sing-box/actions/runs/47771221788)（假网络，仅用于验证协议往返）。

**已确认正常的部分（不是 join / planet / WHOIS 的问题）：**

- 四个 `cafe*` / `778cde7190` 根的 HELLO 与 PLANET 路径都能建立；WHOIS 扇出到所有根都会发出，并能拿到控制器 `dea1cf6acb` 的 identity。
- 网络配置请求每 5 秒发出一次，状态机走 `requesting` → `pending`，没有卡死。
- arm64 runner（identity `403c5e7ef1`）：控制器 `dea1cf6acb` 直接 HELLO 到达，建立了直连路径（控制器公网地址，见 run 日志），控制器回 `NETWORK_ACCESS_DENIED`（error 7）。这说明控制器**已经收到并处理了**该 identity 的请求，只是未授权——即“已到达控制器”，与 ASB 上“控制器看不到节点”不同。
- 日志里出现的 `sendto: network is unreachable`（IPv6 socket 发往 cafe* IPv6 根）只出现在没有 IPv6 默认路由的 runner 上，是 runner 环境问题，不影响 IPv4 路径。

**未通过的部分（与 ASB 症状一致）：**

- amd64 runner（identity `73b4e88a41`）：网络配置请求**全部经 `778cde7190`（103.195.103.66）中继**发出 46 次，始终没有任何来自控制器的包（没有 HELLO，也没有任何根的 rendezvous），因此没有直连路径，也没有收到回复。
- 这与 owner 观察到的 “只 `online via 103.195.103.66:9993`、控制器 `listpeers` 里 `778cde7190` 路径为 `-`” 完全吻合：控制器自己到不了 `778cde7190`，中继到它的请求很可能无法被送达或无法被引入（introduce）。

**官方客户端对照结果（防止把结论说重）：** 同一个失败的 amd64 job（run `47772691674`）里，官方 ZeroTier One 1.16.2（identity `65780fd7cb`）**同样**没有到控制器 `dea1cf6acb` 的任何 peer：`listpeers` 只有 4 个 PLANET（`778cde7190` / `cafe04eba9` / `cafe80ed74` / `cafefd6717`），`listnetworks` 停在 `dea1cf6acb5e6277 ... REQUESTING_CONFIGURATION PRIVATE`。因此 amd64 这一条**目前不能算 sing-box 独有缺陷**：两个客户端在那台 runner 上一样失败。sing-box 侧目前唯一成立的差异观察只是：arm64（`403c5e7ef1`）到达控制器并收到 `NETWORK_ACCESS_DENIED`；amd64（`73b4e88a41`）46 次网络配置请求全经单一中继根 `778cde7190` 且零回包。下文“中继选择”一段仍只是假设，不是结论。

**未取证项：** 本轮没有打印 WHOIS 回包里的地址列表，所以“planet 到底有没有把控制器地址回给 leaf”**未知**。

**官方 One 对照（同一台 amd64 runner，同一 job）：** 官方 ZeroTier One 1.16.2（identity `65780fd7cb`）同样失败：`listpeers` 只有 4 个 PLANET（`778cde7190` / `cafe04eba9` / `cafe80ed74` / `cafefd6717`），没有到控制器的 peer，`listnetworks` 停在 `REQUESTING_CONFIGURATION`。因此 amd64 上的失败与官方客户端不可区分，不能单凭这一轮断定 sing-box 独有缺陷。本轮唯一成立的 sing-box 侧观察是：arm64 到达控制器并收到 `NETWORK_ACCESS_DENIED`；amd64 钉死在 `778cde7190` 无回复。

**WHOIS 回包内容未取证：** 本轮没有打印 WHOIS 回包里的地址列表，所以 planet 是否回了控制器的地址仍然未知。

**关于“leaf 不发 RENDEZVOUS”的排查结论（已推翻一条假设）：** 官方 `node/Peer.cpp::introduce` 只由**中继节点**（根）在转发两端之间的包时发出，`node/Switch.cpp` 的 RELAY 分支就是这么做的。zerotier-go 作为 leaf 不发 RENDEZVOUS 与官方一致，不是 bug。

**中继选择（假设，未证实；官方对照同样失败，不能单独归因于 sing-box）：** 官方 `Topology::getUpstreamPeer` 也是“单根、按 relayQuality 选最优”，但它每次按质量重新选择。zerotier-go 的网络配置请求同样只走 `bestRoot` 单路径，且在无回复时不会切换到其它根（amd64 run 中 46 次都走 `778cde7190`）。arm64 run 则经 `185.152.67.145` 中继，控制器能回。因此“根选择固定 + 无回复时不切根”可能是 ASB 症状的直接原因；未在本仓库修复，需要进一步设计（例如把网络配置请求扇出到所有可用根，或无回复时轮换根）后再做 A/B 验证。

**待 owner 核对（决定性数据）：** 在 ztncui 的 `dea1cf6acb5e6277` 成员列表里查看是否出现以下两个 identity（未授权成员也会出现）：

- `403c5e7ef1`：应出现（arm64 runner，控制器已回 access denied）。
- `73b4e88a41`：若**不出现**，说明 amd64 那条路径的请求从未到达控制器，问题在中继根一侧；若**出现**，说明控制器收到了但回复回不来，问题在回程路径。

查看命令（在 Mac 上，`X-ZT1-Auth` 从本机 authtoken 文件读取，不要粘贴到文档或聊天里）：

```sh
sudo zerotier-cli listpeers | grep -E 'PLANET|LEAF'
TOKEN=$(sudo cat "/Library/Application Support/ZeroTier/One/authtoken.secret")
curl -s -H "X-ZT1-Auth: $TOKEN" http://127.0.0.1:9993/controller/network/dea1cf6acb5e6277/member/73b4e88a41
curl -s -H "X-ZT1-Auth: $TOKEN" http://127.0.0.1:9993/controller/network/dea1cf6acb5e6277/member/403c5e7ef1
```

（若 `/controller/...` 在官方 One 上返回 404，则改用 ztncui 页面检索这两个 ID。）

**下一步建议（未做）：**

1. 先拿到上面 member 结果，确定是“请求未到达控制器”还是“回复未回到 leaf”。
2. 若是前者：在 zerotier-go 的 `sendNetworkConfigRequestPacketLocked` 增加“多根扇出 / 无回复轮换根”，并用同一 GitHub runner + 网络做 A/B（诊断分支已删除，需要时按上文方法在临时分支上重做 `workflow_dispatch` 复现）。
3. 若是后者：检查 leaf 对 `778cde7190` 中继回包的处理与直连 HELLO 的回程路径。
4. 待确认后再跑的 A/B（尚未执行）：同一 amd64 runner 上，sing-box 钉死 `778cde7190` 无回复之后，让官方 ZeroTier One 连续运行 5 分钟，记录它的上游根是否随时间更换、是否最终拿到控制器回包。只有 One 换根后到达控制器而 sing-box 始终钉死单根时，才能成立“单根固定 + 无回复不轮换根”是缺陷。同时打印 WHOIS 回包中的地址列表。
4. **决定性 A/B（未做，须等协调者批准后才跑）：** 在那台失败的 amd64 runner 上，sing-box 持续钉死 `778cde7190` 之后，让官方 ZeroTier One 连续跑满 5 分钟，记录它的上游根是否随时间更换、最终是否拿到控制器回包（`NETWORK_ACCESS_DENIED` 或 `NETWORK_CONFIG`）。只有 One 换根后到达控制器、而 sing-box 始终不动，“单根固定 + 无回复不轮换根”才成立为缺陷；若 One 同样一直拿不到回包，则问题在 runner / 网络环境，不是 sing-box 引擎。
5. 可选补取证（同样须批准）：在诊断钩子里打印 WHOIS 回包的地址列表，回答“planet 有没有回控制器地址”。

**没有做的事：** 未合并任何 zerotier-go 改动，未改 `release/DEFAULT_BUILD_TAGS_*`，未打 tag，未创建 Release，未构建 / 替换 SFA / SFI。诊断用的临时分支与 worktree 已删除。

## 当前状态（2026-12-07 已暂停，问题未解决）

Xiang Xiang 要求**暂停**继续排查 Linux ZeroTier「控制器看不到节点」的问题，并把现状写清，方便其它 agent 接手。**不要**在未另行要求时继续深挖或再打一版。

**未解决：** 官方 Linux sing-box ZeroTier 端点跑在 ASB 云主机上时，**即使已经是 `v1.15.0-alpha.17.2`**，仍不会出现在自建控制器的 peers / members 里。

用户已确认 17.2 确实在跑：

```
sing-box version 1.15.0-alpha.17.2
Environment: go1.27.4 linux/arm64
Tags: …,with_purego,with_zerotier
Revision: f12c0dbdfc98c42f583161a1104fcaff65ee40b5
CGO: disabled
```

启动命令：`sing-box run -C /etc/sing-box`。最新日志仍是：端点 `zt-ep6`，节点 `8fe584fa11`，`waiting for controller configuration; ensure moons/planet can reach controller dea1cf6acb`，随后只有 `is online via 103.195.103.66:9993`。没有 `assigned addresses`。问题**没有**被 17.2 修好。

### 环境

- **控制器：** 仅自建 ZeroTier controller，**没有**自建 Moon。跑在 XX-Studio Mac 上的官方 ZeroTier One **1.16.2**，身份 `dea1cf6acb`（ONLINE）。网络 ID `dea1cf6acb5e6277`。
- **控制面板：** ztncui，https://ztncui.yxyu.top/（需登录）。
- **Mac authtoken 路径**（不要写成 Linux 的 `/var/lib/zerotier-one/`）：
  - `/Library/Application Support/ZeroTier/One/authtoken.secret`
  - 或 `~/Library/Application Support/ZeroTier/One/authtoken.secret`
  - **不要**在文档、日志或对话中回显 authtoken 或 `identity_secret`。
- **在 Mac 上有用的检查：**
  - `sudo zerotier-cli info`（期望 `dea1cf6acb`）
  - `sudo zerotier-cli listpeers`
  - 用 `X-ZT1-Auth` 访问 `http://127.0.0.1:9993/controller/network/dea1cf6acb5e6277/member` 以及 `.../member/<id>`
- **控制器 `listpeers`（2026-12-07 抓取）：** 没有 `8fe584fa11`。PLANET `778cde7190` 路径为 `-`、延迟 -1。有活路径的 PLANET：
  - `cafe04eba9`（`2a02:6ea0:d405::9993/9993`）
  - `cafe80ed74`（`185.152.67.145/9993`）
  - `cafefd6717`（`79.127.159.187/9993`）
- **已认证控制器成员列表**含官方云上 One 节点 `d8e89e99f0`、控制器自身 `dea1cf6acb` 以及其它许多成员，**不含** `8fe584fa11`。
- **云主机：** Debian 13 arm64，主机名 **ASB**，`10.0.0.111`，网卡 `enp0s6`。官方 ZeroTier One 节点曾是 `d8e89e99f0`，**能够**在该控制器上注册。用户已 `systemctl stop/disable` 并可选 `apt remove --purge` 卸掉 `zerotier-one`（purge 会删掉 `/var/lib/zerotier-one` 身份）。**不要**在同一台机器上同时跑官方 One 和 sing-box ZeroTier（端口/路径冲突也会让 `d8e89e99f0` 不稳定）。
- 官方 SFA / SFI 包名保持 `io.nekohasekai.sfa` / `io.nekohasekai.sfajb`。

### 已经试过什么

- **`v1.15.0-alpha.17`（2026-12-06）：** 第一次自动同步后的正式预发布，SFA + SFI + linux-amd64/arm64，tip `05684abc`。Xiang Xiang 的 SFA / SFI 在**同一自建网络**上工作正常。
- **Linux 17 / 17.1 日志：** 能启动、没有硬错误；`authorize this ID`；随后 `online via 103.195.103.66:9993`（`778cde7190` / root-mia-01.zerotier.com）；没有 `assigned addresses`。17 还曾大约每 30 秒出现 IPv6 shared-UDP `bound port X instead of Y`，TCP 回退到官方中继 `204.80.128.1:443` 并 i/o timeout，约 225s 后 `direct UDP recovered`——仍然没有在控制器上注册。
- **只开放入站 UDP 9993 没有帮助。** sing-box 默认 `listen_port` 是临时端口，不是官方 One 的 9993。
- **PR #11 / `v1.15.0-alpha.17.1`（merge `1ec2ffb5`）：** 修好 `listen_port` / `secondary_port` 绑定；`EventNetworkConfigPending` 打 info 日志。仅 Linux。绑定失败日志消失。日志出现 `waiting for controller configuration; ensure moons/planet can reach controller dea1cf6acb`，但仍然只有 `online via 103.195.103.66:9993`。控制器 peers/members 里依然没有该节点。
- **当时判断（部分已被后续事实修正）：** 这个环境**不是**「必须配置 moons」——官方 One 不用 Moon 就能注册。pinned `zerotier-go@13fa6f45` 内置 Earth 约 2022-02（`cafe9efeb9`、`778cde7190`、`62f865ae71`、`cafe04eba9`），缺少当时控制器活着的 `cafe80ed74` / `cafefd6717`。WHOIS 只发给 `bestRoot`。若 bestRoot 是 `778cde7190` 而控制器到不了该根，`Join` 会在无硬错误的情况下卡住（只剩 pending 日志）。
- **PR #13 / `v1.15.0-alpha.17.2`（merge `f12c0dbd`；HANDOFF 后续 PR #14 → `6971d684`）：** 更新当前 Earth planet，并把 WHOIS 扇出到所有存活的 planet/moon 根；zerotier-go 放到 `third_party/`（`go.mod` replace）。仅 Linux。Workflow [`47763325812`](https://github.com/moosetk/sing-box/actions/runs/47763325812)。资产：
  - linux-amd64 SHA-256 `ddf75d2a2ddfc6d0759ce4dd981ecd1c8f8364c0178dac66fd22abc5ef369f3e`
  - linux-arm64 SHA-256 `31ad1fc1ad20b34afbb510a483f51d1dcc5077548b1b56d00b4b933212bbde62`
  - 发布前已确认二进制含当前根 IPv4（`185.152.67.145`、`79.127.159.187`、`84.17.53.155`、`103.195.103.66`），2022 旧 IP 已不在包内。
- 用户确认 17.2 已在 ASB 运行（见上），日志仍只 `online via 103.195.103.66:9993`。**修复未生效。按 Xiang Xiang 要求暂停，交给其它 agent。**

### SFA / SFI

- alpha.17 客户端里也曾是同一份 zerotier-go、同一份偏旧 planet、同一套只问 `bestRoot` 的 WHOIS；该问题是**条件触发**的：只有当 leaf 首选的活根是控制器到不了的那一个时才会出现。手机/平板很可能走了双方都能到的 cafe* 根（可能是 IPv6 `cafe04eba9`）。
- Xiang Xiang 明确：SFA 和 SFI **等到以后的版本再动**；继续用 https://github.com/moosetk/sing-box/releases/tag/v1.15.0-alpha.17 。**未经要求不要重编它们。**

### 下一任 agent 的未决问题

- 为什么 17.2 已经带上当前 cafe* IPv4 根和 WHOIS 扇出，却仍然只 `online via 103.195.103.66`？ASB 是否根本到不了 cafe* 的 UDP 9993？bestRoot 是否粘住了？`state_directory` 里是否持久化了旧 planet/路径？换一份干净的 state 目录会不会有帮助？debug 日志里能否看到对其它根的 WHOIS？
- 若放行/恢复 XX-Studio 到 `778cde7190` / `103.195.103.66:9993` 的路径，控制器 Mac 会不会重新出现该 PLANET 活路径？
- **不要**重打任何正式 tag（`v1.15.0-alpha.16` / `.16.1` / `.17` / `.17.1` / `.17.2`）。不要跑 Windows / macOS 或其它用不到的 Linux 发行包。在 bot 的 cloud box 上用 `gh` 工作；不要在用户的 Mac 上跑命令，也不要用 Cursor CloudAgent，除非 Xiang Xiang 明确要求。

## 仓库与 PR

- 核心 fork：https://github.com/moosetk/sing-box（默认分支 `testing`，含 ZeroTier Endpoint）
- 客户端 fork：https://github.com/moosetk/sing-box-for-android（`dev` / `feature/zerotier-sfa-abi`）、https://github.com/moosetk/sing-box-for-apple（`dev` / `feature/zerotier-sfi-arm64-deb`）
- 应用 / 同步 PR 一律用 **merge commit** 合并（禁止 squash / rebase）。
- 上游：`SagerNet/sing-box` `testing`。fork 独有 delta 固化在 `patches/`（见 `patches/README.md`）。`github.com/metacubex/zerotier-go` 通过 `replace` 指向 `third_party/zerotier-go`（当前 Earth planet + WHOIS 扇出）。

## 工作日自动同步与发版

- Grok Bot 例行任务名称：**「sing-box 上游同步与正式发版」**（工作日约 11:00 Asia/Shanghai）。
- 有上游更新且合并 / 补丁重放干净 → merge commit 合入 `testing` → 打正式预发布。同步时须保留 `third_party/zerotier-go` 与 `go.mod` 的 replace。
- 冲突无法干净解决，或 Lint/Test 无法修复 → 停止并报告，不合并、不发版。
- 版本跟随上游；若 tag 已存在则追加数字后缀。不要移动 `v1.15.0-alpha.16` / `v1.15.0-alpha.16.1` / `v1.15.0-alpha.17` / `v1.15.0-alpha.17.1` / `v1.15.0-alpha.17.2`。
- 正式资产：SFA armeabi-v7a + arm64-v8a、SFI iphoneos-arm64 deb、`sing-box-$VERSION-linux-amd64.tar.gz`、`sing-box-$VERSION-linux-arm64.tar.gz`、`SHA256SUMS`。Linux 通过 `linux-zerotier-binaries.yml`（`DEFAULT_BUILD_TAGS` + `with_purego` + `with_zerotier`，不改 `DEFAULT_BUILD_TAGS_*`）。
- **当前例外（用户未改口之前）：** 不要重编 SFA / SFI；它们继续使用 `v1.15.0-alpha.17`。若只需 Linux 修复版，只跑 `linux-zerotier-binaries.yml`，不要跑 `sfa-zerotier.yml` / `sfi-zerotier-deb.yml`。

## 正式预发布

### v1.15.0-alpha.17.2（当前 Linux 包；控制器可见性问题仍未解决）

- Tag：`v1.15.0-alpha.17.2`（annotated，指向 `f12c0dbd`；合入 PR #13）
- 预发布：https://github.com/moosetk/sing-box/releases/tag/v1.15.0-alpha.17.2
- 标题：`v1.15.0-alpha.17.2 (Linux-only Earth planet + WHOIS fan-out)`
- **仅** Linux amd64/arm64 + `SHA256SUMS`。**未**重编 SFA / SFI；客户端请继续用 `v1.15.0-alpha.17`。
- Linux：Actions run [`47763325812`](https://github.com/moosetk/sing-box/actions/runs/47763325812)
- **未**移动 `v1.15.0-alpha.16` / `v1.15.0-alpha.16.1` / `v1.15.0-alpha.17` / `v1.15.0-alpha.17.1`。
- ASB 已升级到该版本并核对 Revision `f12c0dbd`，但自建控制器仍看不到 `8fe584fa11`（见上文「当前状态」）。

| 资产 | 大小（字节） | SHA-256 |
| --- | ---: | --- |
| `sing-box-1.15.0-alpha.17.2-linux-amd64.tar.gz` | 31,820,860 | `ddf75d2a2ddfc6d0759ce4dd981ecd1c8f8364c0178dac66fd22abc5ef369f3e` |
| `sing-box-1.15.0-alpha.17.2-linux-arm64.tar.gz` | 29,143,497 | `31ad1fc1ad20b34afbb510a483f51d1dcc5077548b1b56d00b4b933212bbde62` |
| `SHA256SUMS` | 224 | （见 Release 附件） |

### v1.15.0-alpha.17.1（上一版 Linux；保留）

- Tag：`v1.15.0-alpha.17.1`（annotated，指向 `1ec2ffb5`；合入 PR #11）
- 预发布：https://github.com/moosetk/sing-box/releases/tag/v1.15.0-alpha.17.1
- 标题：`v1.15.0-alpha.17.1 (Linux-only ZeroTier listen-port fix)`
- **仅** Linux amd64/arm64 + `SHA256SUMS`。**未**重编 SFA / SFI；客户端请继续用 `v1.15.0-alpha.17`。
- Linux：Actions run [`47759762495`](https://github.com/moosetk/sing-box/actions/runs/47759762495)
- **未**移动 `v1.15.0-alpha.16` / `v1.15.0-alpha.16.1` / `v1.15.0-alpha.17`。

| 资产 | 大小（字节） | SHA-256 |
| --- | ---: | --- |
| `sing-box-1.15.0-alpha.17.1-linux-amd64.tar.gz` | 31,821,459 | `eb313fb3120261896537dfdb0a982460d0b4b4eafa90f2e44bd54b1b2f8305ef` |
| `sing-box-1.15.0-alpha.17.1-linux-arm64.tar.gz` | 29,140,320 | `893a92756b77ee8eaf6e7088bf5c18e58a17b66791f6afa11889b2b6791a70ad` |
| `SHA256SUMS` | 224 | （见 Release 附件） |

### v1.15.0-alpha.17（当前 SFA/SFI；保留）

- Tag：`v1.15.0-alpha.17`（annotated，指向 `05684abc`；上游 tip `fcb5e9cd`）
- 预发布：https://github.com/moosetk/sing-box/releases/tag/v1.15.0-alpha.17
- 标题：`v1.15.0-alpha.17 (moosetk fork, ZeroTier)`
- 同步 PR：https://github.com/moosetk/sing-box/pull/9（merge commit）
- 客户端版本：Android PR https://github.com/moosetk/sing-box-for-android/pull/3（`VERSION_NAME=1.15.0-alpha.17` / `VERSION_CODE=755`）；Apple PR https://github.com/moosetk/sing-box-for-apple/pull/3（`MARKETING_VERSION=1.15.0-alpha.17`）
- 构建（均在 tip `05684abc`）：
  - SFA：Actions run [`47613851652`](https://github.com/moosetk/sing-box/actions/runs/47613851652)
  - SFI：Actions run [`47613854268`](https://github.com/moosetk/sing-box/actions/runs/47613854268)
  - Linux：Actions run [`47613856581`](https://github.com/moosetk/sing-box/actions/runs/47613856581)
- **未**移动 `v1.15.0-alpha.16` / `v1.15.0-alpha.16.1`。
- 手机/平板继续用这一版，直到 Xiang Xiang 要求重编。

| 资产 | 大小（字节） | SHA-256 |
| --- | ---: | --- |
| `SFA-1.15.0-alpha.17-arm64-v8a.apk` | 36,984,219 | `d649415742359216410b1dc314e8f80126ffb0faeed61326e981132df13a587e` |
| `SFA-1.15.0-alpha.17-armeabi-v7a.apk` | 37,077,953 | `c5385189c75aa646225baf63465339a2b01003e6cdee55cba4095fb0f8f8a472` |
| `SFI-1.15.0-alpha.17-iphoneos-arm64.deb` | 28,587,044 | `d6dc1ba2167445b89daea02c8a445712fb2a7f9bf94eeb3de4bb436d31eb2e6d` |
| `sing-box-1.15.0-alpha.17-linux-amd64.tar.gz` | 31,820,775 | `c61178bb2d50588b28cd6b4a50e6eab04180246bdec92a7fb4fd56bc6a6eb7ff` |
| `sing-box-1.15.0-alpha.17-linux-arm64.tar.gz` | 29,138,148 | `7cd40c85a4a955aaf97a85cc9a28f6436cac4e25ac6a7284a9765dfe8a2eb056` |
| `SHA256SUMS` | 527 | （见 Release 附件） |

### v1.15.0-alpha.16.1（上一版，保留）

- Tag：`v1.15.0-alpha.16.1`（annotated，指向 `a6356a73`）
- 预发布：https://github.com/moosetk/sing-box/releases/tag/v1.15.0-alpha.16.1
- 仅 SFA / SFI（当时尚未编 Linux）。**未**移动 `v1.15.0-alpha.16`。

| 资产 | 大小（字节） | SHA-256 |
| --- | ---: | --- |
| `SFA-1.15.0-alpha.16.1-arm64-v8a.apk` | 36,959,927 | `cdb50951ec743e59d538a6ea382a66c67dcfae227b06808aeaa4e5d6912030d7` |
| `SFA-1.15.0-alpha.16.1-armeabi-v7a.apk` | 37,060,501 | `294bbe5e4a637645ede5fce79039a7771507de8e9be62501050ec9780e90b61c` |
| `SFI-1.15.0-alpha.16.1-iphoneos-arm64.deb` | 28,596,396 | `3e6fb9f92b363e3502e24ce3a9c29671bcbb3f48fa152fdf8adc41405c682246` |
| `SHA256SUMS` | 313 | （见 Release 附件） |

### v1.15.0-alpha.16（保留，勿重打 tag）

- Tag：`v1.15.0-alpha.16`（annotated，指向 `28b1e3dd`）
- 预发布：https://github.com/moosetk/sing-box/releases/tag/v1.15.0-alpha.16
- 该次 SFA 挂过旧 artifact；请改用更新 tag。资产继续保留。

包名仍是官方 `io.nekohasekai.sfa` 与 `io.nekohasekai.sfajb`。

## 已完成的实现

原生 `type: "zerotier"` Endpoint 已按设计落地。`with_zerotier` 仅在 libbox shared tags 与窄 Linux workflow 中启用，不写进 `release/DEFAULT_BUILD_TAGS_*`。上游模块仍声明为 `github.com/metacubex/zerotier-go`（原 pin `13fa6f45da5f3a3753e93bebd6b32583f1b3f59d`），源码经 `replace` 使用 `third_party/zerotier-go`（更新后的 Earth `default_planet.bin` + WHOIS 全根扇出；见 `third_party/zerotier-go/FORK.md`）。示例见 `docs/examples/zerotier.md`。

这些改动**尚未**让 ASB 上的 Linux leaf 出现在自建控制器上。

## 按设计推迟或未做的部分

- ZeroTier DNS transport、on-demand、混合 system+userspace 栈、多 network、bonding、remote-trace、官方 TAP。
- `system_interface` 下，入站不经过 sing-box router。
- 未把 `with_zerotier` 加入官方默认标签集。

## 文档与其它已合入

- identity_secret 文档：PR #2 → `7098f24c`
- 示例 identity_secret 占位：PR #4 → `db84b7e3`
- 中间制品 1 天保留：PR #3 → `fd89c8b8`
- 关闭官方 Build / Linux / Docker 自动触发：PR #5 → `39884c9b`
- 发版前 libbox 字符串校验：PR #6 → `4c34262c`
- 校验步骤改用 `grep -a` 避免 SIGPIPE：PR #7 → `a6356a73`
- `patches/`、窄 Linux amd64/arm64 workflow、工作日同步说明：PR #9 → `05684abc`
- ZeroTier listen_port 绑定 + Pending 日志 + 自建 Moon 文档：PR #11 → `1ec2ffb5`（Linux-only 发版 `v1.15.0-alpha.17.1`）
- 当前 Earth planet + WHOIS 全根扇出：PR #13 → `f12c0dbd`（Linux-only 发版 `v1.15.0-alpha.17.2`）
- 记录 17.2 发版：PR #14 → `6971d684`

## 进行中

Linux ZeroTier 在自建控制器上不可见的问题**已暂停、尚未解决**。完整事实、已尝试修复与未决问题见上文「当前状态」。SFA / SFI 仍用 `v1.15.0-alpha.17`。不要移动已有 tag，不要在未要求时重编 SFA / SFI 或再打 Linux 版。

## 不要做

不要 squash / rebase 已合并的历史。不要改官方 SFA / SFI 包名。不要删除或缩短正式 GitHub Release 资产的保留期。不要使用用户的 Mac 或 CloudAgent 来编 iOS，也不要在用户的 Mac 上跑排查命令，除非 Xiang Xiang 明确要求。不要把未校验的旧 artifact 挂到新正式 Release。不要擅自重跑官方完整 Build / Linux 发行包 / Docker / Windows / macOS 矩阵。不要移动已有 tag（包括 `v1.15.0-alpha.16` / `.16.1` / `.17` / `.17.1` / `.17.2`）。未经要求不要重编 SFA / SFI。不要在同一主机同时跑官方 ZeroTier One 与 sing-box ZeroTier。不要回显 `identity_secret` 或 authtoken。
