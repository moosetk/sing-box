# sing-box ZeroTier Endpoint 交接

更新于 2026-12-05 00:17（Asia/Shanghai）。

## 仓库与 PR

- 核心 fork：https://github.com/moosetk/sing-box（默认分支 `testing`）
- 客户端 fork：https://github.com/moosetk/sing-box-for-android（`dev`，功能分支 `feature/zerotier-sfa-abi`）、https://github.com/moosetk/sing-box-for-apple（`dev`，功能分支 `feature/zerotier-sfi-arm64-deb`）
- 开放中的 PR：https://github.com/moosetk/sing-box/pull/1（`feature/zerotier-endpoint` → `testing`）。**在用户明确要求之前不要合并。** 客户端也各有一个未合并 PR（android #1、apple #1）。
- 本交接写入时，功能分支在推送前的 tip 是 `aa838bc89f0125f817dbad287ed6b456b82c9e27`。随后还会追加：ZeroTier 日志/测试/示例，以及本仓库的 `AGENTS.md` / `HANDOFF.md`。Git 作者为 `Moose <26472247+moosetk@users.noreply.github.com>`。

相关客户端 fork 这次没有改代码，也没有新增 `AGENTS.md` / `HANDOFF.md`。

## 已完成的实现

原生 `type: "zerotier"` Endpoint 已按设计落地，不是空 stub：

- 生命周期：`network_id` 必填；从 `identity_secret` 或 `state_directory` 加载/生成并持久化身份；`Start` 后创建 node、`Orbit` 配置的 Moon、`Join` 网络；网络就绪后用 Info 日志分别打印已分配地址、路由表和 MTU；`Close` 取消 loop/runtime context 并 `Wait` 工作协程。
- 流量：userspace 下 `DialContext` / `ListenPacket` 走 `*tun.Go` + `MemoryTun`，路由规则可把 ZeroTier 前缀（如 `10.144.0.0/16`）指向该 Endpoint；入站连接/报文通过 `NewConnectionEx` / `NewPacketConnectionEx` 交给 sing-box router。`system_interface` 已实现为 L3 TUN（入站由内核接收，默认不进 sing-box）。
- `with_zerotier` 仅加入 libbox shared tags，未写入 `release/DEFAULT_BUILD_TAGS_*`。
- zerotier-go 钉在 `13fa6f45da5f3a3753e93bebd6b32583f1b3f59d`（模块版本 `v0.0.0-20260813124750-13fa6f45da5f`）。因其要求，`pierrec/lz4/v4` 升到 `4.1.27`（上游有 retraction，已在 PR 中说明）。

## 构建与测试（本轮）

- `go test -tags with_zerotier ./protocol/zerotier/` 已通过（配置 JSON 解析、NewEndpoint 校验、地址/路由格式化、`accept_routes` 下发、stateFS 路径穿越、frame payload 拷贝、iplink L2/L3 分流、Close 不泄漏 frame/config 循环）。
- `go build -tags "with_zerotier,<DEFAULT_BUILD_TAGS_OTHERS>" -ldflags "-checklinkname=0" ./cmd/sing-box` 已成功（未使用 cronet）。
- 示例与命令说明：`docs/examples/zerotier.md`、`docs/examples/zerotier-socks.json`、`docs/examples/zerotier-tun.json`。字段文档见 `docs/configuration/endpoint/zerotier.md` 与 `zerotier.zh.md`。

## 客户端制品

- 已签名 SFA `1.15.0-alpha.16`（仅 `armeabi-v7a` 与 `arm64-v8a`）构建成功：https://github.com/moosetk/sing-box/actions/runs/47367060341 （制品约于 2026-12-05 23:51 Asia/Shanghai 过期；GitHub 时间为 2026-12-05T15:51:45Z）。包名仍是官方 `io.nekohasekai.sfa`。APK 带 APK Signature Block（v2/v3）。**除非代码改动确实需要，否则不要重编 SFA。**
- SFI `iphoneos-arm64` rootless deb 尚未拿到。先前一次在 xcode-select 默认 Xcode 16.4 上失败（`libghostty-spm` 需要 Swift tools 6.2）；workflow 已改为选用 Xcode 26.3。最近一次 `workflow_dispatch`（https://github.com/moosetk/sing-box/actions/runs/47373344101 ，head `aa838bc8`）在 2026-12-05 00:17（Asia/Shanghai）仍在排队等待 macOS runner。若约 15 分钟仍未抢到 runner 而被取消，只对 SFI 做 `workflow_dispatch` 退避重试，不要重跑 SFA，也不要启动 Windows 作业。已经开始编译的作业不要取消。
- SFA / SFI workflow 目前都是 `workflow_dispatch` only，artifact `retention-days: 1`。
- 官方 PR Test 矩阵的 ubuntu / windows 已通过；macos-latest 作业曾因抢不到 hosted runner 被取消。不要让 Test 矩阵挡住交付 SFA / SFI。

## 按设计推迟或未做的部分

- ZeroTier DNS transport、on-demand、混合 system+userspace 栈、多 network、bonding、remote-trace、官方 TAP。
- `system_interface` 下，入站不经过 sing-box router。
- 未把 `with_zerotier` 加入官方默认标签集。
- 未打官方 tag / 未创建 GitHub Release。

## 进行中

1. 继续盯 SFI 作业 47373344101；仅在「未抢到 macOS runner 被取消」时退避重试。成功后把 `iphoneos-arm64` deb 下载到本地构建目录，核对大小与 SHA-256。
2. 保持本文件与最新 CI / 提交一致。

## 不要做

不要合并 PR，不要打官方 tag，不要创建 Release，不要重编已成功的 SFA，不要使用用户的 Mac 或 CloudAgent 来编 iOS。
