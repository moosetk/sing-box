# sing-box ZeroTier Endpoint 交接

更新于 2026-12-05 13:09（Asia/Shanghai）。

## 仓库与 PR

- 核心 fork：https://github.com/moosetk/sing-box（默认分支 `testing`，现已包含 ZeroTier Endpoint）
- 客户端 fork：https://github.com/moosetk/sing-box-for-android（`dev`）、https://github.com/moosetk/sing-box-for-apple（`dev`）
- 功能与发版相关 PR 均用 **merge commit** 合并（未 squash / rebase）：
  - https://github.com/moosetk/sing-box/pull/1 → `testing`，[`28b1e3dd`](https://github.com/moosetk/sing-box/commit/28b1e3dd0f436307d2ad60c3a8b7ae01c0a46957)
  - https://github.com/moosetk/sing-box-for-android/pull/1 → `dev`，[`42b4b502`](https://github.com/moosetk/sing-box-for-android/commit/42b4b5025c89010730eaa0dd1dabcfed411bb28c)
  - https://github.com/moosetk/sing-box-for-apple/pull/1 → `dev`，[`2ef0fbf`](https://github.com/moosetk/sing-box-for-apple/commit/2ef0fbfde04b0ea8384b8ce73e25b5de91f19f35)
  - https://github.com/moosetk/sing-box/pull/6 → 发版前 libbox 字符串校验，[`4c34262c`](https://github.com/moosetk/sing-box/commit/4c34262c3448473686dd9bd74f993e77bd168101)
  - https://github.com/moosetk/sing-box/pull/7 → 避免 macOS `strings|grep -q` SIGPIPE 误判，[`a6356a73`](https://github.com/moosetk/sing-box/commit/a6356a7332565295266f43f2fce76bf5cf42da35)
  - https://github.com/moosetk/sing-box-for-android/pull/2 → `VERSION_NAME=1.15.0-alpha.16.1` / `VERSION_CODE=754`
  - https://github.com/moosetk/sing-box-for-apple/pull/2 → `MARKETING_VERSION=1.15.0-alpha.16.1`

## 正式预发布

### v1.15.0-alpha.16.1（当前）

- Tag：`v1.15.0-alpha.16.1`（annotated，指向 `a6356a73`）
- 预发布：https://github.com/moosetk/sing-box/releases/tag/v1.15.0-alpha.16.1
- 标题：`v1.15.0-alpha.16.1 (moosetk fork, ZeroTier log panic fix)`
- 只附 SFA / SFI（未编 Linux / Windows / macOS 桌面 / SFM / tvOS / IPA / arm64e）。**未**移动 `v1.15.0-alpha.16`。
- 构建：
  - SFA：Actions run [`47478056327`](https://github.com/moosetk/sing-box/actions/runs/47478056327) @ `4c34262c`（含校验）
  - SFI：Actions run [`47480299002`](https://github.com/moosetk/sing-box/actions/runs/47480299002) @ `a6356a73`（含校验）
- 发布前本地核验：两枚 SFA APK 的 `lib/*/libbox.so` 与 SFI deb 的 `Library.framework/Library` 均含 `assigned addresses:`、`route table:`、`network MTU:`。

| 资产 | 大小（字节） | SHA-256 |
| --- | ---: | --- |
| `SFA-1.15.0-alpha.16.1-arm64-v8a.apk` | 36,959,927 | `cdb50951ec743e59d538a6ea382a66c67dcfae227b06808aeaa4e5d6912030d7` |
| `SFA-1.15.0-alpha.16.1-armeabi-v7a.apk` | 37,060,501 | `294bbe5e4a637645ede5fce79039a7771507de8e9be62501050ec9780e90b61c` |
| `SFI-1.15.0-alpha.16.1-iphoneos-arm64.deb` | 28,596,396 | `3e6fb9f92b363e3502e24ce3a9c29671bcbb3f48fa152fdf8adc41405c682246` |
| `SHA256SUMS` | 313 | （见 Release 附件） |

### v1.15.0-alpha.16（保留，勿重打 tag）

- Tag：`v1.15.0-alpha.16`（annotated，指向 `28b1e3dd`）
- 预发布：https://github.com/moosetk/sing-box/releases/tag/v1.15.0-alpha.16
- **根因说明**：该次挂载了更早的 SFA Actions 制品（成功 run 在 `4c0c4200`，早于日志修复 `493cb6f9`），故发布的 SFA `libbox.so` 缺少格式化日志字符串，Google TV 上会因 `format.ToString` panic 崩溃。同次 SFI 反而是在含修复的 tip 上编的。资产继续保留；请改用 `v1.15.0-alpha.16.1`。

包名仍是官方 `io.nekohasekai.sfa` 与 `io.nekohasekai.sfajb`。SFA 为已签名 APK（v2/v3）。SFI 为 rootless `/var/jb`、`iphoneos-arm64`、`Depends: firmware (>= 15.0)` 的越狱 deb。

## 已完成的实现

原生 `type: "zerotier"` Endpoint 已按设计落地。细节见此前交接：身份持久化、Moon、Join、Info 日志、`DialContext` / `ListenPacket` / 入站路由、`system_interface` 为 L3 TUN。`with_zerotier` 仅在 libbox shared tags 中启用。zerotier-go 钉在 `13fa6f45da5f3a3753e93bebd6b32583f1b3f59d`。示例见 `docs/examples/zerotier.md`。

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

## 进行中

无。`v1.15.0-alpha.16.1` 已发布。不要移动 `v1.15.0-alpha.16`。

## 不要做

不要 squash / rebase 已合并的历史。不要改官方 SFA / SFI 包名。不要删除或缩短正式 GitHub Release 资产的保留期。不要使用用户的 Mac 或 CloudAgent 来编 iOS。不要把未校验的旧 artifact 挂到新正式 Release。不要擅自重跑官方完整 Build / Linux / Docker / Windows / macOS 矩阵。
