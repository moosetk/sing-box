# sing-box ZeroTier Endpoint 交接

更新于 2026-12-05 12:30（Asia/Shanghai）。

## 仓库与 PR

- 核心 fork：https://github.com/moosetk/sing-box（默认分支 `testing`，现已包含 ZeroTier Endpoint）
- 客户端 fork：https://github.com/moosetk/sing-box-for-android（`dev`）、https://github.com/moosetk/sing-box-for-apple（`dev`）
- 三个功能 PR 均已用 **merge commit** 合并（未 squash / rebase）：
  - https://github.com/moosetk/sing-box/pull/1 → `testing`，merge commit [`28b1e3dd`](https://github.com/moosetk/sing-box/commit/28b1e3dd0f436307d2ad60c3a8b7ae01c0a46957)
  - https://github.com/moosetk/sing-box-for-android/pull/1 → `dev`，merge commit [`42b4b502`](https://github.com/moosetk/sing-box-for-android/commit/42b4b5025c89010730eaa0dd1dabcfed411bb28c)
  - https://github.com/moosetk/sing-box-for-apple/pull/1 → `dev`，merge commit [`2ef0fbf`](https://github.com/moosetk/sing-box-for-apple/commit/2ef0fbfde04b0ea8384b8ce73e25b5de91f19f35)

## 正式预发布

### v1.15.0-alpha.16.1（进行中 / 即将发布）

- 目的：修复 Google TV / SFA 上 ZeroTier `applyNetworkConfig` 打日志时 `format.ToString` 对 `[]netip.Prefix` / `[]NetworkRoute` 的 `panic("unknown value")`。
- 源码修复早已在 [`493cb6f9`](https://github.com/moosetk/sing-box/commit/493cb6f930f2b66a65b862f1cece54ed98df811b)（`formatAssignedAddresses` / `formatRouteTable`），且是 `v1.15.0-alpha.16` tag 的祖先。
- **根因**：`v1.15.0-alpha.16` 挂载的是更早的 SFA Actions 制品（成功 run 在 `4c0c4200`，早于 `493cb6f9`），没有在含修复的 tip 上重编；发布的 APK 内 `libbox.so` 缺少 `assigned addresses:` / `route table:` 字符串。同次发布的 SFI deb 反而是在 `f6acf3cb`（已含修复）上编的，所以 SFI 本身已有该日志修复。
- 对策：打新 tag `v1.15.0-alpha.16.1`（**不**移动 `v1.15.0-alpha.16`）；在含修复的 tip 上重跑 SFA / SFI；workflow 增加 libbox / Library 字符串校验；客户端版本 bump 到 `1.15.0-alpha.16.1`。
- 客户端版本 bump：
  - Android `feature/zerotier-sfa-abi`：`VERSION_NAME=1.15.0-alpha.16.1`，`VERSION_CODE=754`
  - Apple `feature/zerotier-sfi-arm64-deb`：`MARKETING_VERSION=1.15.0-alpha.16.1`

### v1.15.0-alpha.16（保留，勿重打 tag）

- Tag：`v1.15.0-alpha.16`（annotated，指向 merge commit `28b1e3dd`）
- 预发布：https://github.com/moosetk/sing-box/releases/tag/v1.15.0-alpha.16
- SFA 制品缺 ZeroTier 日志格式化修复（见上）；SFI 制品含修复。Release 资产继续保留。

| 资产 | 大小（字节） | SHA-256 |
| --- | ---: | --- |
| `SFA-1.15.0-alpha.16-arm64-v8a.apk` | 36,956,795 | `d806029766a93b733495a3a119776621aac712e75dcb7e66a997bb443d1294a8` |
| `SFA-1.15.0-alpha.16-armeabi-v7a.apk` | 37,059,657 | `bfd9d05972f6e8547adbe32e5f1e6a938e265866e05251aa7f98316bb1a827aa` |
| `SFI-1.15.0-alpha.16-iphoneos-arm64.deb` | 28,604,032 | `ae2ad0a4de40f6320537fd4b6f4f1bd5fd0c32f2dbb6e4f866ab3f6f3825f378` |
| `SHA256SUMS` | 307 | `375e47256feb0bfd74677490e1e7f9763eae5eee4ac6e7c2110e527e9ee1e9e5` |

包名仍是官方 `io.nekohasekai.sfa` 与 `io.nekohasekai.sfajb`。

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

## 进行中

发布 `v1.15.0-alpha.16.1`：workflow 校验 + 客户端版本 bump + 干净重编 SFA/SFI + 预发布。不要移动 `v1.15.0-alpha.16`。

## 不要做

不要 squash / rebase 已合并的历史。不要改官方 SFA / SFI 包名。不要删除或缩短正式 GitHub Release 资产的保留期。不要使用用户的 Mac 或 CloudAgent 来编 iOS。不要把未校验的旧 artifact 挂到新正式 Release。
