# sing-box ZeroTier Endpoint 交接

更新于 2026-12-06 13:30（Asia/Shanghai）。

## 仓库与 PR

- 核心 fork：https://github.com/moosetk/sing-box（默认分支 `testing`，含 ZeroTier Endpoint）
- 客户端 fork：https://github.com/moosetk/sing-box-for-android（`dev` / `feature/zerotier-sfa-abi`）、https://github.com/moosetk/sing-box-for-apple（`dev` / `feature/zerotier-sfi-arm64-deb`）
- 应用 / 同步 PR 一律用 **merge commit** 合并（禁止 squash / rebase）。
- 上游：`SagerNet/sing-box` `testing`。fork 独有 delta 固化在 `patches/`（见 `patches/README.md`）。

## 工作日自动同步与发版

- Grok Bot 例行任务名称：**「sing-box 上游同步与正式发版」**（工作日约 11:00 Asia/Shanghai）。
- 有上游更新且合并 / 补丁重放干净 → merge commit 合入 `testing` → 打正式预发布。
- 冲突无法干净解决，或 Lint/Test 无法修复 → 停止并报告，不合并、不发版。
- 版本跟随上游；若 tag 已存在则追加数字后缀。不要移动 `v1.15.0-alpha.16` / `v1.15.0-alpha.16.1` 等已有 tag。
- 正式资产：SFA armeabi-v7a + arm64-v8a、SFI iphoneos-arm64 deb、`sing-box-$VERSION-linux-amd64.tar.gz`、`sing-box-$VERSION-linux-arm64.tar.gz`、`SHA256SUMS`。Linux 通过 `linux-zerotier-binaries.yml`（`DEFAULT_BUILD_TAGS` + `with_purego` + `with_zerotier`，不改 `DEFAULT_BUILD_TAGS_*`）。

## 正式预发布

### 进行中：对齐上游 1.15.0-alpha.17

- 上游 tip：`fcb5e9cd`（Bump version → 1.15.0-alpha.17）
- 计划 tag：`v1.15.0-alpha.17`（fork 尚无此 tag；不要动 `v1.15.0-alpha.16` / `v1.15.0-alpha.16.1`）
- 客户端显示版本需先升到 `1.15.0-alpha.17`（Android `VERSION_NAME` / `VERSION_CODE`，Apple `MARKETING_VERSION`），再用 merge commit 合入对应分支，然后在 sing-box tip 上重跑 SFA / SFI / Linux-ZT。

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

原生 `type: "zerotier"` Endpoint 已按设计落地。`with_zerotier` 仅在 libbox shared tags 与窄 Linux workflow 中启用，不写进 `release/DEFAULT_BUILD_TAGS_*`。zerotier-go 钉在 `13fa6f45da5f3a3753e93bebd6b32583f1b3f59d`。示例见 `docs/examples/zerotier.md`。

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
- `patches/`、窄 Linux amd64/arm64 workflow、工作日同步说明：见本轮同步 PR

## 进行中

上游同步到 `fcb5e9cd`（1.15.0-alpha.17）并准备正式预发布 `v1.15.0-alpha.17`（含 Linux amd64/arm64）。

## 不要做

不要 squash / rebase 已合并的历史。不要改官方 SFA / SFI 包名。不要删除或缩短正式 GitHub Release 资产的保留期。不要使用用户的 Mac 或 CloudAgent 来编 iOS。不要把未校验的旧 artifact 挂到新正式 Release。不要擅自重跑官方完整 Build / Linux 发行包 / Docker / Windows / macOS 矩阵。不要移动已有 tag。
