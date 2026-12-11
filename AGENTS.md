# sing-box（moosetk fork，ZeroTier Endpoint）

全局规则以 [`moosetk/agent-guide`](https://github.com/moosetk/agent-guide) 为准。打开本仓库不会自动读取总指南，项目 agent 还应去读那个仓库。下面短抄其中会在本仓库用到的红线；完整条文以总指南为准。

多个编码 agent 会轮流改同一仓库。先读本文件和 `HANDOFF.md`，再看 `git status`、diff 和最近提交，接着做；不要重头描述项目，也不要重做已经完成的工作。换手之前更新 `HANDOFF.md`。

不要再单独写一份与本文件重复的 `GEMINI.md` 或 `CLAUDE.md`。若某工具必须有自己的入口文件，只放一行指向本文件，例如 `@./AGENTS.md`。

## 总指南红线（短抄）

### 包名与 Bundle ID

新应用的软件包名（Android `applicationId` / package，以及 iOS、Mac 的 Bundle ID）都应以 `com.moose.` 开头。不要自行改已有应用的包名，除非用户明确要求。

本 fork 构建的是上游 SFA / SFI 客户端，继续使用官方标识：Android `io.nekohasekai.sfa`，越狱 SFI deb `io.nekohasekai.sfajb`。不要改这些官方包名或 Bundle ID，除非 Xiang Xiang 明确要求。若以后做全新应用，再使用 `com.moose.*`。

### 测试制品保留期

测试/调试构建制品（如 GitHub Actions 的 test/debug artifacts）只保留 **1 天**。本仓库用于调试的 SFA / SFI workflow 已设置 `retention-days: 1`。正式 GitHub Release 的发布包和日志要保留：不要改它们的保留策略，也不要删正式 Release 资产。

### Android 正式签名

正式签名只用以下 GitHub Actions secret 名称：

- `ANDROID_KEYSTORE_BASE64`
- `ANDROID_KEYSTORE_PASSWORD`
- `ANDROID_KEY_ALIAS`
- `ANDROID_KEY_PASSWORD`

不要改成 `SIGNING_` 前缀。不要把密钥或密码写进仓库或文档。本仓库的 SFA workflow（`.github/workflows/sfa-zerotier.yml`）把上述 secret 映射到官方 SFA 的 `app/release.keystore` 与 `local.properties`（`KEYSTORE_PASS` / `ALIAS_NAME` / `ALIAS_PASS`）。

### 密钥不进仓库

秘密不要硬编码进项目代码或文档。

### 文档与路径

`README.md`、`AGENTS.md`、`HANDOFF.md` 等仓库文档禁止写入本机绝对路径（如 `/Users/<用户名>/...`），统一使用仓库相对路径或 `~/`。

总指南里的「网页项目 / modern-web-guidance」和 Android 体积优化细则主要针对全新应用；不要为了本 fork 去改官方 SFA 的 minify / 图标依赖，除非用户明确要求。

## 项目是什么

这是 [SagerNet/sing-box](https://github.com/SagerNet/sing-box) 的 fork，增加原生 ZeroTier Endpoint（`type: "zerotier"`），协议引擎为 [github.com/metacubex/zerotier-go](https://github.com/metacubex/zerotier-go)，通过构建标签 `with_zerotier` 启用。该引擎为 MPL-2.0，sing-box 为 GPL-3.0；不要因为许可证分歧而停下手头实现，但文档和 PR 中应如实记录。

不要把 `with_zerotier` 默默写进 `release/DEFAULT_BUILD_TAGS_*`，除非要把官方默认标签集也打开该功能。SFA / SFI / libbox 构建通过 `cmd/internal/build_libbox` 的 shared tags 启用 `with_zerotier`。Linux 窄构建与 vendored 引擎见 `patches/README.md`：`go.mod` 用 `replace` 指向 `third_party/zerotier-go`，`go mod tidy` 时不要丢掉该 replace。

架构约束（不要改掉这些边界）：

- L2（含 ARP / NDP）留在 zerotier-go `iplink` 中处理。
- L3 走 sing-tun 的 `*tun.Go` + `tun.MemoryTun`（`Ethernet=false`），不要改成 raw gVisor Ethernet `LinkEndpoint`。
- `system_interface` 是 L3 TUN，走同一条 iplink 路径（类似 Tailscale），不是官方 ZeroTier One TAP。

## 构建范围

默认只编译：

- **SFA**：仅 `armeabi-v7a` 和 `arm64-v8a`，使用上述 `ANDROID_KEYSTORE_*` secret 签名。不要构建 x86 / x86_64，也不要再做一个带其它 ABI 的 universal / fat 包。
- **SFI**：仅 rootless、`Architecture: iphoneos-arm64` 的越狱 / Procursus 风格 `.deb`。不要构建 `iphoneos-arm64e`，也不要产出 IPA 或其它 Apple 客户端（不要 SFM、tvOS、模拟器）。
- **Linux CLI（窄构建）**：仅 `sing-box-$VERSION-linux-amd64.tar.gz` 与 `sing-box-$VERSION-linux-arm64.tar.gz`（与官方 unsuffixed purego 归档同名）。通过 `.github/workflows/linux-zerotier-binaries.yml` 在 `release/DEFAULT_BUILD_TAGS` + `with_purego` 之上额外加 `with_zerotier`。不要改 `release/DEFAULT_BUILD_TAGS_*`，不要编 glibc/musl 变体、deb/rpm/apk、Windows、macOS 桌面、SFM、tvOS、IPA 或 arm64e。

其它平台或官方完整发布矩阵，除非用户明确要求，否则不要编译。

相关客户端 fork：

- https://github.com/moosetk/sing-box-for-android（分支 `feature/zerotier-sfa-abi`）
- https://github.com/moosetk/sing-box-for-apple（分支 `feature/zerotier-sfi-arm64-deb`）

CI 在本仓库的 workflow 里检出上述分支并构建 libbox。workflow 只应使用 `workflow_dispatch`（或用户明确要求的触发方式），避免在修复其它作业时误触发昂贵的 macOS 作业。

## 发版与合并

**不要擅自打官方 tag，也不要创建 GitHub Release**，除非用户明确要求（或按下方「工作日上游同步」在无冲突时自动发版）。

合并指向本仓库的应用 / 同步 PR 时使用 merge commit，不要 squash 或 rebase。未经用户明确要求，不要合并 PR。

默认分支是上游的 `testing`。功能做在 `feature/zerotier-endpoint`，PR 合入 `testing`。Git 作者与提交者使用 `Moose <26472247+moosetk@users.noreply.github.com>`。

## 工作日上游同步与正式发版

Grok Bot 例行任务 **「sing-box 上游同步与正式发版」** 在工作日约 11:00（Asia/Shanghai）检查上游。流程细节与补丁重放见 `patches/README.md`。摘要：

1. 若 `SagerNet/sing-box` 的 `testing` 有新提交：合并进本仓库 `testing`（merge commit），必要时重放 `patches/` 中的 ZeroTier / fork CI / 文档补丁。同步与发版是两件事：可以只同步、不发版。
2. **只有上游正式发版时，本 fork 才发版。** 版本号必须与上游完全相同（例如上游 `v1.15.0-alpha.19` → 本仓库也发 `v1.15.0-alpha.19`），**不要**再追加 `.1` / `.2` 这类数字后缀。若上游尚未发版、或同名 tag 已在本仓库存在：只同步进 `testing`，**不要**打 tag、不要创建/覆盖 Release，也**不要移动**已有 tag（包括 `v1.15.0-alpha.16` / `.16.1` / `.17` / `.17.1` / `.17.2` / `.17.3` / `.18`）。
3. **无冲突**（或冲突仅限 fork 面且可干净保留 ZeroTier / `with_zerotier` / `third_party/zerotier-go` replace / 手动官方 workflow）：先合入 `testing`；仅当本条与第 2 条同时满足时，再按上游同名版本打正式预发布。
4. **有无法干净解决的冲突**，或 Lint/Test 无法修复：停止，不合并、不发版，并报告冲突文件。
5. 正式资产仅：已签名 SFA（armeabi-v7a / arm64-v8a）、SFI iphoneos-arm64 deb、上述两个 Linux tar.gz，以及 `SHA256SUMS`。在发版 tip 上重跑 `sfa-zerotier.yml`、`sfi-zerotier-deb.yml`、`linux-zerotier-binaries.yml`；发布前确认 `assigned addresses:` 与 `route table:`。
6. 发版时默认按完整官方包（SFA + SFI + Linux）。若用户**只要** Linux 包，只跑 `linux-zerotier-binaries.yml`，不要跑 SFA / SFI workflow，也不要改客户端仓库版本号。当前完整客户端包：`v1.15.0-alpha.18`。

## 正式发版校验

正式 GitHub Release 必须在包含目标修复的 tip 上 **重新跑** `sfa-zerotier.yml` / `sfi-zerotier-deb.yml`，不要直接把更早的 Actions artifact 挂到新 tag。发布前确认：

- SFA APK 内 `lib/*/libbox.so` 的 `strings` 含有 `assigned addresses:` 与 `route table:`（`with_zerotier` 日志格式化修复）。
- SFI `iphoneos-arm64` deb 内 `Library.framework/Library` 同样含有上述字符串。
- workflow 里已有同名校验步骤；若校验失败，不要发版。

不要移动或覆盖已发布的 tag（例如 `v1.15.0-alpha.16` / `.16.1` / `.17` / `.17.1` / `.17.2` / `.17.3` / `.18`）。fork 修复若上游尚未发新版本：只合入 `testing`，等上游发版后再用与上游相同的版本号发版。

## 不要做

- 未经用户明确要求，不要打官方 tag、不要创建 GitHub Release、不要合并 PR。
- 不要把未校验 libbox 的旧 Actions artifact 挂到正式 Release；不要移动已发布的 tag。
- 不要改官方 SFA / SFI 的包名或 Bundle ID。
- 不要把 `with_zerotier` 默默加入官方默认构建标签。
- 不要把 L2/ARP/NDP 从 iplink 挪走，也不要把 userspace 栈改成 raw Ethernet TAP。
- 不要编译官方完整客户端矩阵（SFM、tvOS、Windows、完整 Linux 发行包矩阵等），除非用户明确要求。窄 Linux amd64/arm64（带 `with_zerotier`）除外，见上文。
- 不要把密钥、密码、`identity_secret`、ZeroTier authtoken 或本机用户绝对路径写进仓库文档或回复。
- 未经明确要求，不要在用户的 Mac 上跑命令，也不要用 Cursor CloudAgent；仓库工作在 bot 的 cloud box 上用 `gh` 完成。
- 不要在同一台机器上同时跑官方 ZeroTier One 与 sing-box ZeroTier（端口/路径会冲突）。
- 当前完整官方客户端包为 `v1.15.0-alpha.18`（含 SFA / SFI / Linux）。Linux-only 修复版（如曾发的 `.17.1`–`.17.3`）仍保留；除非用户只要 Linux 修复，否则工作日同步应编完整包。
