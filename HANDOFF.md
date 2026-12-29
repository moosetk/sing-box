# sing-box ZeroTier Endpoint 交接

更新于 2026-12-29（Asia/Shanghai）。

全局规则以 [moosetk/agent-guide](https://github.com/moosetk/agent-guide) 为准；本仓库短抄与红线见 AGENTS.md。换手前先读本文件。

## 长期规则：自托管 runner `moosetk-xcode-27` 不使用 sudo（2026-12-29 起）

主人决定：凡是跑在自托管 runner `moosetk-xcode-27` 上的任务，一律不使用 `sudo`。以后新增或修改这些任务、以及上游同步后恢复 fork workflow 时，都要去掉该 runner 上的 `sudo`，或按 `runner.environment` 只在 GitHub 托管 runner 上启用。Linux 和 GitHub 托管 runner 上的 `sudo` 保持原样。不要为此开启免密 sudo，也不要改 sudoers、ghalet 或 Mac 的系统设置。

2026-12-29 核查结果：

- `test.yml`：`Test (unix)` 已只在非 macOS 或 `github-hosted` 上加 `-exec sudo`，自托管 macOS 不加。
- `sfi-zerotier-deb.yml`：`sudo xcode-select` 已在 [PR #46](https://github.com/moosetk/sing-box/pull/46) 去掉。
- `build.yml`：跑在 `moosetk-xcode-27` 上的 `build_darwin`、`build_apple_library`、`build_apple`、`build_apple_app_store` 没有 `sudo`；剩余的 `sudo` 只在 ubuntu job 中，保持不变。
- 本仓库 `Makefile`、`.github` 下的脚本，以及 Apple 客户端的 `Makefile` / `Jailbreak/package.sh` 也没有 `sudo`。

## SFI 在自托管 runner 上构建失败：dpkg-deb 目录权限（2026-12-29，v1.15.0-beta.7 Release 仍未发）

[PR #46](https://github.com/moosetk/sing-box/pull/46) 的 16 项 Lint/Test 检查全部通过，以 merge commit `876fa1e591d7b9589305cf6e448b98453604c7e3` 合入 `testing`。该提交相对标签 `v1.15.0-beta.7`（`5e3b8db01`）只差 `sfi-zerotier-deb.yml`、`HANDOFF.md` 和 `patches/`。

在 `876fa1e59` 上以 `version=1.15.0-beta.7` 触发 SFI [52461560498](https://github.com/moosetk/sing-box/actions/runs/52461560498)：

- 实际使用 runner 已选的 Xcode 27.3（Build 27C47）、Apple Swift 6.4.4。
- Libbox 以 `VERSION=1.15.0-beta.7` 构建成功；`Jailbreak/package.sh` 取到的版本为 `1.15.0-beta.7`。
- `Resolve Swift packages` 第 1 次即成功，但耗时约 50 分钟（`moosetk-xcode-27` 上没有 Swift 包缓存）。SFI 与 `sfajb-roothelper` 的 `xcodebuild build` 均成功，签名步骤也已完成。
- 最后 `dpkg-deb --build` 失败：`control directory has bad permissions 700 (must be >=0755 and <=0775)`。runner 进程的 umask 看起来是 `077`（同一 job 生成的 `dist/Libbox` 目录是 `drwx------`、文件是 `-rw-------`），`Jailbreak/package.sh` 的 `mkdir -p .../DEBIAN` 因此得到 `700`，脚本没有单独 `chmod` 这个目录。
- 另外，`actions/setup-go` 恢复缓存在这台 runner 上失败（`gtar` 退出码 2），花了约 10 分钟并产生大量日志。

没有生成 SFI deb，所以未做字符串校验，也没有创建 GitHub Release `v1.15.0-beta.7`。标签保持指向 `5e3b8db01`，未发布 `v1.14.12`。SFA [52441624074](https://github.com/moosetk/sing-box/actions/runs/52441624074) 与 Linux [52441636047](https://github.com/moosetk/sing-box/actions/runs/52441636047) 的产物只保留 1 天，下次发版时若已过期，在 `v1.15.0-beta.7` 标签上重跑。

待定修复：让 SFI job 全程使用常规 umask `022`，并在 checkout 之后把两个工作目录里已有文件的权限恢复成常规的可读权限（只改 `DEBIAN` 一个目录不够，deb 里的其他目录和文件也会带着 `700` / `600` 被装到设备上）。

## SFI 构建去掉 sudo xcode-select（2026-12-29）

主人决定继续用自托管 runner `moosetk-xcode-27` 构建 SFI，并跳过 `sudo xcode-select -s /Applications/Xcode_26.3.app/Contents/Developer`。`sfi-zerotier-deb.yml` 改为直接使用 runner 当前已选好的 Xcode，保留 `xcodebuild -version` 与 `swift --version` 以便从日志确认版本。未改 runner 的 sudo 权限、sudoers、ghalet 或系统设置，其他 workflow 的 runner 不变。

另给 `sfi-zerotier-deb.yml` 增加可选输入 `version`：填写时通过 `make lib_apple VERSION=...` 固定 Libbox 版本；留空仍按 `git describe` 取版本。这样从标签之后的修复提交构建时，Libbox 不会带上提交哈希后缀。改动已并入 `patches/0004`。

`v1.15.0-beta.7` 标签保持指向 `5e3b8db01`。SFI 改从合入本修复后的 `testing` 提交构建；SFA 与 Linux 复用该标签上已成功的 52441624074 和 52441636047。

## 上游同步 1914b7044 / 标签 v1.15.0-beta.7（2026-12-29，同步完成、当时正式 Release 未发）

上游 `SagerNet/sing-box` `testing` tip 现为 `1914b7044e237153661c19205a4f9f9fc525354d`（2026-12-28 21:46 +08，"Remove Tailscale authentication notifications"），并已发布预发布 `v1.15.0-beta.7`（tag 指向同一提交）以及稳定版 `v1.14.12`（tag 指向 `68c269c0f816ab3740a29f8531ba544e56694506`）。上游**再次重写了历史**：上次同步基线 `364ff31cc` 已不是新 tip 的祖先，merge-base 回退到 `8d3e7ff8e`（ahead 162 个提交）；直接 `git merge --no-ff upstream/testing` 产生 54 个冲突文件，不可行。按 `patches/README.md` 备用办法在干净的 `upstream/testing`（`1914b7044`）上重放 `patches/`。

本批上游相对旧 `364ff31cc` 历史的内容差异共 104 个文件：去掉 wrong-ttl TLS spoof 与 clientcert/PKCS#11、Hysteria2 端口映射、NetBird / Tailscale 认证提示调整、依赖伪版本更新等。未触及 fork 的 ZeroTier 依赖面。

重放与适配：

- `patches/` 0001–0006 在 `1914b7044` 上**全部干净应用**（`git apply --3way`），fork 代码无需适配；`third_party/zerotier-go`、`patches/`、`AGENTS.md`、`HANDOFF.md` 从原 `testing`（`e68c4309b`）恢复。
- 重放结果相对原 `testing` 的非 `third_party` 差异恰好就是上述 104 个上游文件；`third_party/zerotier-go` 树与原 `testing` 一致。
- `patches/` 已按 `1914b7044` 重生。
- 重放分支 `sync/reapply-upstream-1914b70`（`5e4ff9b76`）；合并分支 `sync/merge-upstream-1914b70`（merge commit `46bcfa3c0`，parents：原 fork tip `e68c4309b` + 重放 tip；树与重放结果一致）→ [PR #44](https://github.com/moosetk/sing-box/pull/44) → `testing`（merge commit `5e3b8db01`）。

PR #44 CI：Lint 10/10 通过；Test 6/6 通过（含自托管 `moosetk-xcode-27` 的 ~1.26 / ~1.27）。**未动用** darwin/windows Lint 豁免，也**未动用** sudo Test 豁免。

fork 面核验：`with_zerotier` 仅在 `experimental/libbox/ffi.json` 的 `build.tags`（未写入 `release/DEFAULT_BUILD_TAGS_*`）；`TypeZeroTier` / `registerZeroTierEndpoint` 保留；`go.mod` 保留 zerotier-go require 与 `replace => ./third_party/zerotier-go`，lz4 4.1.27；SFA / SFI / 窄 Linux workflow 保留且 `workflow_dispatch`-only、`retention-days: 1`；官方 Build / Docker / Update packages 保持 `workflow_dispatch`-only；Apple job 仍用 `moosetk-xcode-27`。

客户端（发版需要，已合入）：

- Android `moosetk/sing-box-for-android`：上游 `dev` `39bf57001c`（1.15.0-beta.7，VERSION_CODE 767）重写了历史。在干净上游 tip 上重放 ABI 限制后以 merge commit 合入 `feature/zerotier-sfa-abi`（[PR #11](https://github.com/moosetk/sing-box-for-android/pull/11) → `cee0cb838d`）。`applicationId` 仍为 `io.nekohasekai.sfa`，只出 armeabi-v7a / arm64-v8a。
- Apple `moosetk/sing-box-for-apple`：上游 `dev` `c128fa800c`（1.15.0-beta.7）重写了历史。重放 rootless `iphoneos-arm64` deb 与 iOS 15 toolbar 改动后以 merge commit 合入 `feature/zerotier-sfi-arm64-deb`（[PR #11](https://github.com/moosetk/sing-box-for-apple/pull/11) → `6ee35df8be`）。包名仍为 `io.nekohasekai.sfajb`。

发版状态：

- 已打 annotated tag `v1.15.0-beta.7`，指向 `testing` tip `5e3b8db01`。未移动任何旧 tag。本仓库尚无 GitHub Release `v1.15.0-beta.7`。
- SFA [52441624074](https://github.com/moosetk/sing-box/actions/runs/52441624074) 成功。`SFA-1.15.0-beta.7-arm64-v8a.apk`（36,950,532 字节，SHA-256 `92b00c31791d4252d905c92838669f6b5fc02260d57a45c7c892cf26c377f2a8`）、`SFA-1.15.0-beta.7-armeabi-v7a.apk`（37,159,214 字节，SHA-256 `988c2472d26a549d2640c7c66e22a5946b780d065efc4dd1a2258348bd0f75c4`）。两个 APK 的 `libbox.so` 都含 `assigned addresses:` / `route table:`。
- Linux [52441636047](https://github.com/moosetk/sing-box/actions/runs/52441636047) 成功。amd64 SHA-256 `b564025f36f2243addf4e9770e4e738891357d1dbcd304f957461ee27bd4f156`，arm64 SHA-256 `6e4be357366bd23354d2d6ef22a34bf0d1dc56f601b6bcca338bcf54b004a610`；两端二进制都含上述两个字符串。
- SFI [52441630194](https://github.com/moosetk/sing-box/actions/runs/52441630194) 失败于 `Install packaging tools`：`sudo xcode-select -s /Applications/Xcode_26.3.app/Contents/Developer` 报 `sudo: a password is required`。与 2026-12-28 交接记录一致。未改 sudoers，未给 runner 开免密 sudo。
- 正式资产必须含已校验的 SFI deb。因此**没有**创建 GitHub Release，也**没有**把上述 1 天 Actions artifact 挂到 Release。SFI 修好后才能发完整包（构建提交的后续决定见上文 SFI 各节）。不要为这次失败移动 `v1.15.0-beta.7`。
- `v1.14.12`：上游 1.14 稳定分支版本，不在 `testing` 线上。本仓库默认分支是 `testing`，从未发布过任何 v1.14.x；`HANDOFF.md` / `AGENTS.md` / 发版 workflow 只覆盖 testing / 1.15 线。不把 `v1.14.12` 打到 `testing`，也不新建 1.14 发版线。

## 自托管 macOS 上 Test 不再用 `-exec sudo`（2026-12-28）

改到 `moosetk-xcode-27` 后，`test.yml` 的 `Test (unix)` 在 Mac Studio 上全部失败：`go test -exec sudo` 要以 root 跑每个测试二进制，而 ghalet 以主人的管理员账号运行、没有免密 sudo（`sudo: a password is required`）。主人选择不放开 sudo，只在自托管 macOS 上去掉 `-exec sudo`；Linux 与托管 macOS 照旧用 sudo，Windows 不变。代价是 `common/tlsspoof` 的 8 个需要 root 的原始套接字集成测试在 Mac 上会 skip（Linux 上仍以 sudo 跑）。

改动只有 `test.yml` 中 `Test (unix)` 的 `run` 一行（按 `runner.os` / `runner.environment` 选择是否加 `-exec sudo`），已并入 `patches/0004`。上游同步重放时保留这一行。不要为此给 runner 账号开免密 sudo，也不要改本机 sudoers / ghalet。`sfi-zerotier-deb.yml` 里的 `sudo xcode-select -s .../Xcode_26.3.app` 未改，当时在自托管 Mac 上仍会因同样原因失败；2026-12-29 已由 PR #46 去掉。

## 上游同步 364ff31cc（2026-12-28，只同步不发版）

上游 `SagerNet/sing-box` `testing` tip 现为 `364ff31cce`（2026-12-28 10:31 +08，"Add wrong-ttl TLS spoof method"）。上游**再次重写了历史**：上次同步基线 `744473e946` 已不是新 tip 的祖先，merge-base 回退到 `404d5d746`（ahead 173 个提交）；直接 `git merge --no-ff upstream/testing` 产生 150 个冲突文件，不可行。按 `patches/README.md` 备用办法在干净的 `upstream/testing`（`364ff31cc`）上重放 `patches/`。

本批上游新增（相对旧 `744473e946` 历史按提交标题对比）：TCP 拥塞控制选项（endpoints）、有损链路上 endpoint TCP 吞吐修复、HTTP/3 / QUIC BBR 修复、quic-go 数据报接收队列修复、DNS 规则 PTR 地址匹配与尾点域名匹配、wrong-ttl TLS spoof、URLTest 调度修复、Windows TUN 若干修复与随包附带 `wintun.dll`、proto 生成不再写入客户端子模块；依赖伪版本更新（sing / sing-tun / sing-quic / sing-tailscale / sing-netbird / sing-ffi `v0.1.0-beta.9` 等）。均未触及 fork 的 ZeroTier 依赖面。

重放与适配：

- `patches/` 0001–0006 在 `364ff31cc` 上**全部干净应用**（`git apply --3way`），fork 代码无需适配；`third_party/zerotier-go`、`patches/`、`AGENTS.md`、`HANDOFF.md` 从原 `testing`（`4075c6636`）恢复。
- 核对：原 `testing` 相对旧上游 `744473e946` 的 fork 差异文件集合与补丁覆盖面完全一致；其中上游未改动的文件重放后与原 `testing` 逐字节一致；上游改过的 `build.yml`、`experimental/libbox/ffi.json`、`go.mod` / `go.sum`、`test/go.mod` / `test/go.sum` 仅保留 fork 差异（`workflow_dispatch`-only、`retention-days: 1`、`moosetk-xcode-27`、去掉自动 dispatch `update-packages.yml`；`with_zerotier`；zerotier-go require + replace、lz4 4.1.27）。
- `patches/` 已按 `364ff31cc` 重生。
- 重放分支 `sync/reapply-upstream-364ff31cc`；合并分支 `sync/merge-upstream-364ff31cc`（merge commit，parents：原 fork tip `4075c6636` + 重放 tip；树与重放结果一致）→ PR → `testing`（merge commit 合入）。

本地验证（Go 1.27.5 darwin/arm64，临时目录工具链，GOTOOLCHAIN=local）：

- `DEFAULT_BUILD_TAGS_OTHERS,with_zerotier` 构建通过，Tags 含 `with_zerotier`，二进制含 `assigned addresses:` 与 `route table:`；默认标签构建通过且不含 `with_zerotier`；`GOOS=linux GOARCH=arm64` 的 `DEFAULT_BUILD_TAGS,with_purego,with_zerotier` 交叉构建通过。
- `go vet -tags with_zerotier ./protocol/zerotier/...` 与 `go test -tags with_zerotier ./protocol/zerotier/...` 通过；`gofmt -l` 无输出；`release/DEFAULT_BUILD_TAGS_*` 不含 `with_zerotier`。
- `test/` 模块 `go mod tidy -diff` 干净；主模块 tidy 提示补一行 `golang.org/x/net v0.0.0-20190620200207…/go.mod` 的 go.sum，干净上游 `364ff31cc` 同样如此（上游自身状态），未额外改动。

**本次不发版、不打 tag、不移动既有 tag**：上游 `testing` 线最新预发布仍为 `v1.15.0-beta.6`，本仓库已有同名 tag；上游 `v1.14.11` 属 1.14 稳定分支、不在 testing 线上，按惯例不发。

## Apple CI runner 标签改为 moosetk-xcode-27（2026-12-27）

GitHub 把 `xcode-27`、`macos-latest`、`macos-15`、`macos-26` 当作托管 macOS runner 标签。使用这些名字的 job 会进入 GitHub 托管队列，不会分给 Mac Studio 上的 ghalet。主人决定自定义标签使用 `moosetk-xcode-27`；本机 ghalet 的 scale set 已改成同名。

本仓库 Apple / macOS / iOS 编译和测试 job 已改为 `moosetk-xcode-27`：

- `.github/workflows/test.yml`：matrix `os` 中的 `macos-latest`
- `.github/workflows/sfi-zerotier-deb.yml`：`macos-15`
- `.github/workflows/build.yml`：`build_darwin` 的 `macos-latest`，以及 Apple library / release / App Store job 表达式里的 `xcode-27`

Linux、Windows、ubuntu job 未改。签名、发布、版本逻辑与 `retention-days: 1` 未改。下次上游同步若重放 `patches/`，须保留这些自定义标签：`0004` 现包含 `test.yml` 的 runner 差异，以及 `build.yml` / `sfi-zerotier-deb.yml` 上的 `moosetk-xcode-27`。

## 上游同步 744473e946（2026-12-25，只同步不发版）

上游 `SagerNet/sing-box` `testing` tip 现为 `744473e946`（2026-12-24 19:45 +08，"Add NetBird endpoint and DNS support"）。上游再次重写了 `testing` 历史（原 `v1.15.0-beta.6` 标签提交 `ad93cbc1c4` 不再是 `744473e946` 的祖先；其父提交 `cee6cf1bf2` 为重写后的 beta.6 基线，删掉了 `.github/workflows/linux.yml`），因此按 `patches/README.md` 备用办法在干净的 `upstream/testing`（`744473e946`）上重放 `patches/`。

重放与适配：

- `0001`、`0005`、`0006` 干净应用；`0002` 在 `include/registry.go`、`0003` 在 `experimental/libbox/ffi.json` 与上游新增的 NetBird 冲突，均通过同时保留 NetBird（`registerNetBirdEndpoint` / `with_netbird`）与 ZeroTier（`registerZeroTierEndpoint` / `with_zerotier`）解决。
- `0004` 因上游移除了 `.github/workflows/linux.yml` 而跳过该文件，其余工作流改动（`build.yml` / `docker.yml` / `update-packages.yml` 保持 `workflow_dispatch`-only，以及 `sfa-zerotier.yml` / `sfi-zerotier-deb.yml`）全部保留；`patches/0004` 已相应移除 `linux.yml`。
- `third_party/zerotier-go` 与 `patches/README.md` 从原 `testing`（`94d692edb5`）恢复，`patches/0001`–`0006` 已基于 `744473e946` 重新生成并验证可在干净 `upstream/testing` 上无冲突重放。
- 合并分支 `sync/merge-upstream-744473e946`（merge commit，parents：原 fork tip `94d692edb5` + 重放 tip；树与重放结果一致）→ PR → `testing`（merge commit 合入）。

box 验证（Go 1.27.3 linux/amd64）：

- 默认标签、`DEFAULT_BUILD_TAGS_OTHERS`、`DEFAULT_BUILD_TAGS_OTHERS,with_zerotier` 构建均通过；带 ZeroTier 的二进制 Tags 含 `with_zerotier`，含 `assigned addresses:` 与 `route table:`；`release/DEFAULT_BUILD_TAGS_*` 不含 `with_zerotier`。
- `go vet -tags with_zerotier ./protocol/zerotier/...` 与 `go test -tags with_zerotier ./protocol/zerotier/...` 通过；主模块与 `test/` 模块 `go mod tidy` 均无 diff，zerotier-go `replace => ./third_party/zerotier-go` 保留。

**本次不发版、不打 tag、不移动既有 tag**：上游 `testing` 线最新预发布仍为 `v1.15.0-beta.6`（`ad93cbc1c4`），本仓库已在 `94d692edb5` 打有 `v1.15.0-beta.6` 标签（SFI macOS runner 重试由主会话跟进中），无新的上游正式/预发布版本待发。

## 上游同步 ad93cbc1c4 / v1.15.0-beta.6（2026-12-24，同步并发版）

上游 `SagerNet/sing-box` 于 2026-12-24 18:39（北京时间）发布预发布 `v1.15.0-beta.6`，lightweight tag 指向 `ad93cbc1c4088f025dcc57842f66e76cb8c29085`（"Enable ARM64 cryptographic extensions in Apple library builds without patching Go"）。Xiang Xiang 于 2026-12-24 回复「现在同步发版」。

- 目标是上游 `v1.15.0-beta.6` 标签提交 `ad93cbc1c4`，**不是**上游 `testing` 最新 tip：上游 `testing` 之后又加入了 `744473e94` "Add NetBird endpoint and DNS support"，且 `testing` 线上与 beta.6 对应的提交是 `cee6cf1bf`（与 `ad93cbc1c4` 相比删掉了 `.github/workflows/linux.yml` 与 Makefile 中 3 行）。本次不引入 NetBird 及 beta.6 之后的提交。
- 上游**再次重写了历史**：上次同步基线 `e4bce0704` 不是 `ad93cbc1c4` 的祖先（merge-base 为 `ba7ac658b`）。`ad93cbc1c4` 相对 `e4bce0704` 的内容差异共 16 个文件：iOS ARM64 加密扩展 overlay（`experimental/libbox/ffi.json` 新增 overlay、`experimental/libbox/overlay/cpu_arm64_ios.go`，删除 `.github/go_ios_cpu_features.patch` 与 `.github/patch_go_for_ios.sh`）、`build.yml` pacman 打包调整、ssmapi / clashapi / api 修复、主模块 `sing-tailscale` 与 `sing-ffi v0.1.0-beta.6` 依赖更新、clients 子模块指针。直接 merge 产生 7 个冲突文件，因此按 `patches/README.md` 备用办法在干净的 `ad93cbc1c4` 上重放 `patches/`。

重放与适配：

- `patches/` 0001–0006 在 `ad93cbc1c4` 上全部干净应用；`third_party/zerotier-go` 与 `patches/` 从原 `testing`（`8bac177f8`）恢复。fork 代码无需适配。
- 重放结果相对原 `testing` 的差异恰好就是上述 16 个上游文件，fork 面完整保留。
- 重放分支 `sync/reapply-upstream-ad93cbc1c4`；合并分支 `sync/merge-upstream-ad93cbc1c4`（merge commit，parents：原 fork tip `8bac177f8` + 重放 tip；树与重放结果一致）→ PR → `testing`（merge commit 合入）。

box 验证（Go 1.27.3 linux/amd64，GOTOOLCHAIN=local）：

- 默认标签、`DEFAULT_BUILD_TAGS_OTHERS`、`DEFAULT_BUILD_TAGS_OTHERS,with_zerotier` 构建均通过；带 ZeroTier 的二进制 Tags 含 `with_zerotier`，含 `assigned addresses: ` 与 `route table: `。
- `go vet -tags with_zerotier ./protocol/zerotier/...` 通过；`go test -tags with_zerotier ./protocol/zerotier/...` 通过。
- `go test -exec sudo -tags DEFAULT_BUILD_TAGS_OTHERS,with_zerotier ./...`：仅 `common/process` 的 `TestDumpSocketDiagUDP` / `TestLinuxSearcherFindProcessInfo` 失败，与以往本机环境问题一致。
- 主模块 `go mod tidy -diff` 干净，zerotier-go `replace => ./third_party/zerotier-go` 保留；`test/` 模块 tidy 提示 `sing-tailscale` 版本差异，干净的上游 `ad93cbc1c4` 同样如此（上游 beta.6 自身状态）。
- fork 面核验：`with_zerotier` 保留在 `experimental/libbox/ffi.json`（`with_sstp` 等上游标签保留）；docs 仅 `docs/schema.json` 与 en / zh-Hans 两篇 `zerotier.mdx`（含 `identity_secret`）；`AGENTS.md` 保留；SFA / SFI / 窄 Linux workflow 保留且 `workflow_dispatch`-only、`retention-days: 1`；官方 Build / Linux / Docker 与 Update packages 均为 `workflow_dispatch`-only，`build.yml` 不自动 dispatch `update-packages.yml`。

客户端：上游 Android / Apple 客户端 `dev` 均已重写历史，tip 分别为 `72d9c4f495`（1.15.0-beta.6，VERSION_CODE 765）与 `774f9a5e28`（1.15.0-beta.6）。按 beta.5 的做法在干净上游 tip 上重放 fork 差异并以 merge commit 合入：`moosetk/sing-box-for-android` `feature/zerotier-sfa-abi`（保留 `io.nekohasekai.sfa`，仅 armeabi-v7a / arm64-v8a）、`moosetk/sing-box-for-apple` `feature/zerotier-sfi-arm64-deb`（保留 `io.nekohasekai.sfajb`，仅 iphoneos-arm64 deb）。

## 上游同步 e4bce0704（2026-12-24，只同步不发版）

上游 `SagerNet/sing-box` `testing` tip 现为 `e4bce070463a079d02a44967ab5bdf53a01b222b`（2026-12-24 00:40 +08，"Publish releases to package repositories"）。上次同步基线 `ec013e24c`（v1.15.0-beta.5）**仍是新 tip 的祖先**，没有历史重写，因此直接 `git merge --no-ff upstream/testing`，合并干净、无冲突，无需重放 `patches/`。

本批上游 3 个新提交：

- `0b4227e0e` Fix Tailscale control connection failing after certificate issuance：`protocol/tailscale/endpoint.go` 控制连接改用 `environment.TLSConfig.Clone()`。
- `567ec14a0` Fix Tailscale peer connectivity, exit node LAN exposure and re-authentication：主模块与 `test/` 模块的 `sing-tailscale` 伪版本 `20261223011113-90dd15ba6454` → `20261223125541-8ef88e000d82`（go.mod / go.sum / test/go.mod / test/go.sum）。fork 的 zerotier-go require、`replace => ./third_party/zerotier-go` 与 lz4 4.1.27 不受影响。
- `e4bce0704` Publish releases to package repositories：新增 `.github/workflows/update-packages.yml`（上游触发为 `release: published` + `workflow_dispatch`，用 `PACKAGES_DEPLOY_KEY` / GPG secrets 推送到 `SagerNet/sing-box-packages`）；`build.yml` release job 增加 `actions: write` 权限并在 `ghr` 之后自动 `gh workflow run update-packages.yml`，DEB/RPM 打包加 `--name "$NAME"` 与 Detect track 步骤；`.fpm_systemd` 增加 conflicts/replaces。

fork 处理（遵循「官方发布自动化保持 workflow_dispatch-only」）：

- `update-packages.yml`：移除 `release: published` 触发，fork 仅保留 `workflow_dispatch`，fork 发 Release 不会触发，也不会推送上游包仓库。
- `build.yml`：移除 release job 中自动 dispatch `update-packages.yml` 的一行；`on:` 仍只有 `workflow_dispatch`。其余上游打包改动原样保留。
- 该 fork 差异已纳入 `patches/0004`（新增 `.github/workflows/update-packages.yml`），`patches/README.md` 已同步说明。

本次在 box 上验证（Go 1.27.3 linux/amd64，GOTOOLCHAIN=local）：

- 默认标签 `go build ./cmd/sing-box`、`DEFAULT_BUILD_TAGS_OTHERS` 构建、`DEFAULT_BUILD_TAGS_OTHERS,with_zerotier` 构建均通过；带 ZeroTier 的二进制 Tags 含 `with_zerotier`，含 `assigned addresses: ` / `route table: `；默认标签二进制不含 `with_zerotier`。
- `go vet` / `go vet -tags with_zerotier` / 带默认标签 + `with_zerotier` 的 vet：仅上游文件 `daemon/managed_service.go`、`experimental/libbox/debug.go` 的 unsafe.Pointer 提示（上游原有，干净 upstream 同样）。`test/` 模块 `go vet ./...` 通过。
- `go test -exec sudo -tags DEFAULT_BUILD_TAGS_OTHERS[,with_zerotier] -ldflags ... ./...`：仅 `common/process` 的 `TestDumpSocketDiagUDP` / `TestLinuxSearcherFindProcessInfo` 失败（process not found），干净 `upstream/testing`（e4bce0704）同样失败，属本机环境问题；`protocol/zerotier` 通过。首次运行时 `common/tlsspoof` 集成测试因本机缺少 `tcpdump` 失败，安装 tcpdump 后通过。不带 sudo 时 `common/netns` `TestUnshareNamespace` 与 `common/process` 失败，upstream 同样。
- golangci-lint v2.16.0 按 `.golangci.yml` 在 CI 的 10 个 GOOS/GOARCH 组合上均 0 issues。另加 `--build-tags with_zerotier` 时 `protocol/zerotier` 有 4 个原有提示（gci 3、interface{}→any 1），与上次一致。
- 两个模块 `go mod tidy -diff` 干净；`gofmt -l` 无输出。
- fork 面核验：`with_zerotier` 仅在 `experimental/libbox/ffi.json` `build.tags`；`TypeZeroTier` / `registerZeroTierEndpoint` 保留；`AGENTS.md` 保留；docs 仅两篇 ZeroTier 文档页（en + zh-Hans）；SFA / SFI / 窄 Linux workflow 保留且 `workflow_dispatch`-only、`retention-days: 1`；官方 Build / Linux / Docker 与新的 Update packages 均为 `workflow_dispatch`-only。
- 本次按任务要求不走 PR：在本地以 merge commit（parents：原 fork tip `0c6ebbe9a` + 同步分支 tip）合入 `testing` 并直接推送 `origin testing`。已存在的 PR #38（`sync/merge-upstream-e4bce0704`）未做任何操作。

补充（2026-12-24，PR #38 一侧 worker）：另一 worker 在 Mac 工作区对同一上游 tip 独立做了相同同步并开了 [PR #38](https://github.com/moosetk/sing-box/pull/38)（分支 `sync/merge-upstream-e4bce0704`，tip `80db73280`）：同样的 `e4bce0704` merge commit + 同样的 `update-packages.yml` / `build.yml` fork 处理；两条链 fork 处理后的树**逐字节一致**（box 侧 `8470ffc6b` 与 Mac 侧 `80db73280`）。Mac 侧本地验证（Go 1.27.5 darwin/arm64，GOTOOLCHAIN=local）：默认与 `DEFAULT_BUILD_TAGS_OTHERS,with_zerotier` 构建通过、二进制含 `assigned addresses:` / `route table:`、`go vet` / `go test -tags with_zerotier ./protocol/zerotier/...` 通过、两模块 `go mod tidy -diff` 干净。PR #38 CI：Lint 10/10 通过；Test ubuntu ~1.26 / ~1.27、windows ~1.26 / ~1.27 通过；Test macos ~1.27 重跑后通过，~1.26 先后 3 次排队共约 45 分钟后均**零步骤被取消**（15 分钟 runner 获取超时，未执行任何步骤，GitHub hosted macOS arm64 容量问题）——与既往同步相同的既有情况，非本次引入，不计为失败。PR #38 随后以 merge commit 合入上述 `testing` tip（`f9003894d`），最终 merge commit `8c431fcc9`（parents：`f9003894d` + `80db73280`；树与 `31ccf478a` 逐字节一致，即本节记录的 box 验证树）。`sync/merge-upstream-e4bce0704` 分支保留未删。

**本次不发版、不打 tag、不移动既有 tag**：上游 testing 线最新预发布仍为 `v1.15.0-beta.5`（ec013e24c），本仓库已于 2026-12-23 发同名 Release；上游 `v1.14.11` 属 1.14 稳定分支、不在 testing 线上。

## 上游同步 ec013e24c（2026-12-23，只同步不发版）

上游 `SagerNet/sing-box` `testing` tip 现为 `ec013e24c229f04e61fe99d8e93d50af51798e98`（2026-12-23 10:56 +08，"Unify VPN endpoint and DERP server options with common option formats"），相对 merge-base `9ec0aff3` ahead 181 个提交。上游**再次重写了历史**：上次同步基线 `3a4e9abdc` 已不是新 tip 的祖先（`79ebc671` 是祖先；新 tip = `79ebc671` + `d5b6984aa` "Fix Tailcat ignoring dial fields for DERP connections" + `ec013e24c` 本身），直接 merge 不可行。按 `patches/README.md` 备用办法在干净的 `upstream/testing`（`ec013e24c`）上重放 `patches/`。

本批上游关键变化（影响 fork 面）：

- **"Unify VPN endpoint and DERP server options with common option formats"**：`option/ikev2|masque|sstp|tailcat|tailscale` 选项统一为公共格式（`DERPServerOptions` 等），只涉及 MASQUE / Tailcat / IKEv2 / SSTP / Tailscale，**不影响** fork 的 `protocol/zerotier` 依赖面。
- **"Fix Tailcat ignoring dial fields for DERP connections"**：Tailcat 修复。
- sing-tun / sing-quic / sing-tailscale 等依赖伪版本更新（sing-tun `v0.9.7-0.20261222125858`、sing-quic `v0.7.2-0.20261223024356` 等）；`docs/schema.json` 随选项统一重新生成。

重放与适配：

- `patches/` 0001–0006 在 `ec013e24c` 上**全部干净应用**（含 0003 的 go.mod / test/go.mod，本次无需手工）；fork 代码无需任何适配（上游新提交未触碰 `option.DialerOptions`、`common/dialer`、sing-tun 接口等 fork 依赖面）。
- `third_party/zerotier-go` 从原 `testing` 恢复；`patches/` 目录从原 `testing` 恢复后按新 tip 重生。
- 重放分支：`sync/reapply-upstream-ec013e24c`；合并分支 `sync/merge-upstream-ec013e24c`（merge commit，parents：原 fork tip `f61c2864` + 重放 tip；树与重放结果一致）→ PR → `testing`（merge commit 合入）。

本地验证（Go 1.27.5 darwin/arm64，GOTOOLCHAIN=local，临时目录工具链，不改系统）：

- 默认标签 `go build ./cmd/sing-box` 通过；`go build -tags "$(cat release/DEFAULT_BUILD_TAGS_OTHERS),with_zerotier" -ldflags "$(cat release/LDFLAGS)" ./cmd/sing-box` 通过；`sing-box version` Tags 含 `with_zerotier`；二进制含 `assigned addresses: ` 与 `route table: `。
- `go vet -tags with_zerotier ./protocol/zerotier/...` 通过；`go test -tags with_zerotier ./protocol/zerotier/...` 全通过。
- 主模块与 `test/` 模块 `go mod tidy` 干净（无 diff），zerotier-go `replace => ./third_party/zerotier-go` 与 lz4 4.1.27 保留。
- `patches/` 已按 `ec013e24c` 重生，并在临时 worktree 验证：6 个补丁全部干净应用（+ 恢复 `third_party/zerotier-go`）后树与重放结果逐字节一致。
- **补回 AGENTS.md**：上次同步（3a4e9abdc，PR #36）重放时 AGENTS.md 被 .gitignore 挡住未 force-add，导致 testing 丢失该文件；当时的恢复提交 2016ea5e8（分支 fix/restore-agents）未合入 testing。本次从 2016ea5e8 原样补回 AGENTS.md（111 行，未改动），并重生 patches/0005（现重新包含 AGENTS.md）。
- fork 面核验：`with_zerotier` 仅在 `experimental/libbox/ffi.json` `build.tags`（未写入 `release/DEFAULT_BUILD_TAGS_*`）；`TypeZeroTier` / `registerZeroTierEndpoint` 保留；docs 仅两篇 ZeroTier 文档页；SFA / SFI / 窄 Linux workflow 保留且 `retention-days: 1`、`workflow_dispatch`-only；官方 Build / Linux / Docker 保持 `workflow_dispatch`-only。

本次在 box 上复核（Go 1.27.3 linux/amd64，GOTOOLCHAIN=local，并从 2016ea5e8 补回 AGENTS.md 后）：

- 默认标签构建、`DEFAULT_BUILD_TAGS_OTHERS` 构建、`DEFAULT_BUILD_TAGS_OTHERS,with_zerotier` 构建均通过；带 ZeroTier 的二进制 Tags 含 `with_zerotier`，含 `assigned addresses: ` / `route table: `；默认标签二进制不含 `with_zerotier`。
- `go vet` / `go vet -tags with_zerotier`：仅上游文件 `daemon/managed_service.go`、`experimental/libbox/debug.go` 的 unsafe.Pointer 提示（上游原有）。
- `go test -exec sudo -tags DEFAULT_BUILD_TAGS_OTHERS[,with_zerotier] -ldflags ... ./...`：仅 `common/process` 的 `TestDumpSocketDiagUDP` / `TestLinuxSearcherFindProcessInfo` 失败（process not found），在干净的 `upstream/testing` 上同样失败，属本机环境问题；`protocol/zerotier` 测试通过。不带 ldflags 时 libbox/boxdd/zerotier 测试链接失败（`service/oomkiller` 的 linkname 需要 `-checklinkname=0`），带 CI 的 ldflags 后正常。
- golangci-lint v2.16.0 按 `.golangci.yml` 在 CI 的 10 个 GOOS/GOARCH 组合上均 0 issues。另加 `--build-tags with_zerotier` 时 `protocol/zerotier` 有 4 个原有格式/modernize 提示（gci 3、interface{}→any 1），`origin/testing` 同样存在；CI Lint 不带该 tag。
- 两个模块 `go mod tidy -diff` 干净；`gofmt -l` 无输出。
- 本次按任务要求不走 PR：在本地把重放结果以 merge commit（parents：原 fork tip `f61c2864a` + 重放 tip）合入 `testing` 并直接推送 `origin testing`。已存在的 PR #37（`sync/merge-upstream-ec013e24c`，不含 AGENTS.md）未做任何操作。

**本次不发版、不打 tag、不移动既有 tag**：

- 上游最新预发布 `v1.15.0-beta.4` 本仓库已有同名 tag/Release；testing 线没有新的未同步版本。
- 上游另有稳定版 `v1.14.10`（2026-12-18），属 1.14 稳定分支、不在 testing 线上；以往同步均未为 1.14.x 稳定版发版，本文件也未要求跟随 1.14.x → 不打 tag、不发版，仅记录。

## 上游同步 3a4e9abdc（2026-12-22，只同步不发版）

上游 `SagerNet/sing-box` `testing` tip 现为 `3a4e9abdcceb7b5093ffe4499a24ecd66f24aa96f`（2026-12-21，"Support WireGuard peer and Tailscale exit node selection in outbound references"），相对上次同步基线 ahead 166 个提交。上游**再次重写了历史**：上次同步基线 `cabe4b2386`（v1.15.0-beta.4）已不是新 tip 的祖先，merge-base 回退到 `f6a4c4785`；直接 merge 产生 91 个冲突文件，不可行。按 `patches/README.md` 备用办法在干净的 `upstream/testing`（`3a4e9abdc`）上重放 `patches/`。

本批上游关键变化（影响 fork 面）：

- **"Migrate WireGuard and Tailscale to sing-wireguard and sing-tailscale"**：WireGuard / Tailscale 协议引擎迁出 sing-box 本仓库，`go.mod` 新增 `sing-wireguard` / `sing-tailscale`，`transport/wireguard` 等删除。fork 的 `protocol/zerotier` 不依赖这些包，无直接影响。
- **"Support parameterized outbound references"**：`option.DialerOptions.Detour` 由 `string` 改为 `option.OutboundReference`（tag + 可选参数对象）。
- sing-tun / sing 依赖更新（sing-tun `v0.9.7-0.20261221070108` 等），`tun.MemoryTun.WritePackets` 移除（改为 `WriteBuffers([]*buf.Buffer)`），`common/dialer` 的 `UDPListener` 接口移除（`DefaultDialer.UDPListenerControl()` 方法保留，改为单返回值 `control.Func`）。

重放与适配：

- `patches/` 0001、0002、0004、0005、0006 全部干净应用；0003 的 go.mod / test/go.mod 上下文与上游依赖迁移冲突，手工完成（`with_zerotier` 加回 `experimental/libbox/ffi.json` `build.tags`；zerotier-go require + `replace => ./third_party/zerotier-go`；lz4 4.1.27），两个模块 `go mod tidy` 干净且 replace 保留。
- fork 代码适配（含在 0001 重生后的补丁里）：
  - `protocol/zerotier/bridge.go`：`memoryTun.WritePackets([][]byte{packet})` → `memoryTun.WriteBuffers([]*buf.Buffer{buf.As(packet)})`（`buf.As` 为非 managed buffer，WriteBuffers 的 release 语义安全）。
  - `protocol/zerotier/transport.go`：`dialer.UDPListener` 类型断言改为本地 `udpListenerControlProvider` 接口（`UDPListenerControl() control.Func`），Upstream() 链遍历不变。
  - `protocol/zerotier/endpoint.go`：`detour: options.Detour` → `options.Detour.Tag`（`OutboundReference` 只取 tag；参数化引用暂不参与 ZeroTier SharedUDP 判断，行为与旧版一致）。
- `third_party/zerotier-go` 从原 `testing` 恢复；`patches/` 目录本身也在 fork 树内（上游无此目录）。
- 重放分支：`sync/reapply-upstream-3a4e9abdc`；合并分支 `sync/merge-upstream-3a4e9abdc`（merge commit，parents：原 fork tip `536c66548` + 重放 tip；树与重放结果一致）→ PR → `testing`（merge commit 合入）。

本地验证（Go 1.27.5，临时目录工具链，不改系统）：

- `go build -tags "$(cat release/DEFAULT_BUILD_TAGS_OTHERS),with_zerotier" -ldflags "$(cat release/LDFLAGS)" ./cmd/sing-box` 通过；`sing-box version` Tags 含 `with_zerotier`；二进制含 `assigned addresses: ` 与 `route table: `。
- 默认标签 `go build ./cmd/sing-box` 通过；`go vet -tags with_zerotier ./protocol/zerotier/...` 通过。
- `go test -tags with_zerotier ./protocol/zerotier/...` 全通过。
- 主模块与 `test/` 模块 `go mod tidy -diff` 无差异。
- fork 面核验：`with_zerotier` 仅在 `experimental/libbox/ffi.json`（未写入 `release/DEFAULT_BUILD_TAGS_*`）；`TypeZeroTier` / `registerZeroTierEndpoint` 保留；docs 仅两篇 ZeroTier 文档页；SFA / SFI / 窄 Linux workflow 保留且 `retention-days: 1`、`workflow_dispatch`-only。

**本次不发版、不打 tag、不移动既有 tag**：上游最新预发布 `v1.15.0-beta.4` 本仓库已有同名 tag/Release。

## 上游同步 cabe4b2386 / v1.15.0-beta.4（2026-12-20，同步并发版）

上游 `SagerNet/sing-box` 于 2026-12-19 23:55（北京时间）发布预发布版 `v1.15.0-beta.4`，tag 与 `testing` tip 均指向 `cabe4b2386ce26fac20e9309bc1e59d45e84170d`（"Support route-only domain resolution"）。上游未重写历史（`360da27441` 为 `cabe4b2386` 的祖先，新增 7 个提交：HTTP/2、HTTP/3 连接轮换、Naive 接收窗口、WireGuard/Tailscale 协议识别、resolve 规则 `route_only`、Windows 客户端 NativeAOT 符号发布）；直接 `git merge --no-ff upstream/testing` 干净合并，无冲突。

- 同步分支：`sync/merge-upstream-cabe4b2386` → PR → `testing`（merge commit 合入）。
- fork 面核验：`with_zerotier` 仅在 `experimental/libbox/ffi.json` 的 `build.tags`（与上游 `with_sstp` 并存，未写入 `release/DEFAULT_BUILD_TAGS_*`）；`TypeZeroTier`（`constant/proxy.go`）与 `registerZeroTierEndpoint`（`include/registry.go`）保留；`protocol/zerotier/bridge.go:246` 保持 `UpdateOptions`；`go.mod` 保留 zerotier-go require 与 `replace => ./third_party/zerotier-go`、lz4 4.1.27；`third_party/zerotier-go` 树一致；`docs/` 仅保留 `docs/schema.json` 与中英文两篇 `zerotier.mdx`（均含 `identity_secret`）；SFA / SFI / 窄 Linux amd64/arm64 workflow 保持 `workflow_dispatch`-only 且 `retention-days: 1`；官方 Build / Linux / Docker 保持 `workflow_dispatch`-only。
- 本地构建与单测：`go build -tags "$(cat release/DEFAULT_BUILD_TAGS_OTHERS),with_zerotier" -ldflags "$(cat release/LDFLAGS)" ./cmd/sing-box` 通过（验证包含 `assigned addresses:` 与 `route table:`）；`go test -tags with_zerotier ./protocol/zerotier/...` 全通过；`go mod tidy -diff`（含 `test/`）无差异。
- `patches/` 0001–0006 已按 `cabe4b2386` 重生并在临时 worktree 验证可干净重放到上游 tip。
- 发版计划：合入 `testing` 并同步客户端仓库（`moosetk/sing-box-for-android` / `moosetk/sing-box-for-apple`）至上游 `1.15.0-beta.4` 后，在合并后的 `testing` tip 上打 annotated tag `v1.15.0-beta.4`，触发新鲜的 SFA / SFI / Linux amd64 & arm64 构建并发布预发布版 `v1.15.0-beta.4`。不移动任何既有 tag。

## 上游同步 360da27441 / v1.15.0-beta.3（2026-12-19，同步并发版）

上游 `SagerNet/sing-box` 于 2026-12-19 12:42（北京时间）发布预发布版 `v1.15.0-beta.3`，tag 与 `testing` tip 均指向 `360da27441c6ce16619b2aeb743be3e26b521e55`（"Fix missing UDP stream destinations and dropped empty datagrams"）。上游未重写历史（`0f8a77f3c` 为 `360da27441` 的祖先，新增 5 个提交：DNS、UDP、SSTP/OpenConnect 超时修复及 App Store 自动发版脚本）；直接 `git merge --no-ff upstream/testing` 干净合并，无冲突。

- 同步分支：`sync/merge-upstream-360da27441` → PR → `testing`（merge commit 合入）。
- fork 面核验：`with_zerotier` 仅在 `experimental/libbox/ffi.json` 的 `build.tags`（与上游 `with_sstp` 并存，未写入 `release/DEFAULT_BUILD_TAGS_*`）；`TypeZeroTier`（`constant/proxy.go`）与 `registerZeroTierEndpoint`（`include/registry.go`）保留；`protocol/zerotier/bridge.go:246` 保持 `UpdateOptions`；`go.mod` 保留 zerotier-go require 与 `replace => ./third_party/zerotier-go`、lz4 4.1.27；`third_party/zerotier-go` 树一致；`docs/` 仅保留 `docs/schema.json` 与中英文两篇 `zerotier.mdx`（均含 `identity_secret`）；SFA / SFI / 窄 Linux amd64/arm64 workflow 保持 `workflow_dispatch`-only 且 `retention-days: 1`；官方 Build / Linux / Docker 保持 `workflow_dispatch`-only。
- 本地构建与单测：`go build -tags "$(cat release/DEFAULT_BUILD_TAGS_OTHERS),with_zerotier" -ldflags "$(cat release/LDFLAGS)" ./cmd/sing-box` 通过（验证包含 `assigned addresses:` 与 `route table:`）；`go test -v -tags with_zerotier ./protocol/zerotier/...` 全通过。
- `patches/` 0001–0006 已按 `360da27441` 重生并在临时 worktree 验证可干净重放到上游 tip。
- 发版计划：合入 `testing` 并同步客户端仓库（`moosetk/sing-box-for-android` / `moosetk/sing-box-for-apple`）至上游 `1.15.0-beta.3` 后，在合并后的 `testing` tip 上打 annotated tag `v1.15.0-beta.3`，触发新鲜的 SFA / SFI / Linux amd64 & arm64 构建并发布预发布版 `v1.15.0-beta.3`。不移动任何既有 tag。

## 上游同步 0f8a77f3c / v1.15.0-beta.2（2026-12-18，同步并发版）

上游 `SagerNet/sing-box` 于 2026-12-18 16:42（北京时间）发布预发布版 `v1.15.0-beta.2`，tag 与 `testing` tip 均指向 `0f8a77f3c850c222e5297dddfe83885eb15cc354`（"Fix TCP dispatch loops in the Go TUN stack"）。上游再次重写了历史；按 `patches/README.md` 重放方案在干净的 `upstream/testing`（`0f8a77f3c`）上重放 `patches/` 0001–0006，6 个补丁全部干净应用、无冲突。

- 重放分支：`sync/reapply-upstream-0f8a77f3c`；合并分支 `sync/merge-upstream-0f8a77f3c`（merge commit，parents：`1d311efed5` ← 原 fork tip + 重放 tip；树与重放结果一致）→ PR → `testing`（merge commit 合入）。
- fork 面核验：`with_zerotier` 仅在 `experimental/libbox/ffi.json` 的 `build.tags`（与上游 `with_sstp` 并存，未写入 `release/DEFAULT_BUILD_TAGS_*`）；`TypeZeroTier`（`constant/proxy.go`）与 `registerZeroTierEndpoint`（`include/registry.go`）保留；`protocol/zerotier/bridge.go:246` 保持 `UpdateOptions`；`go.mod` 保留 zerotier-go require 与 `replace => ./third_party/zerotier-go`、lz4 4.1.27；`third_party/zerotier-go` 树一致；`docs/` 仅保留 `docs/schema.json` 与中英文两篇 `zerotier.mdx`（均含 `identity_secret`）；SFA / SFI / 窄 Linux amd64/arm64 workflow 保持 `workflow_dispatch`-only 且 `retention-days: 1`；官方 Build / Linux / Docker 保持 `workflow_dispatch`-only。
- 本地构建与单测：`go build -tags "$(cat release/DEFAULT_BUILD_TAGS_OTHERS),with_zerotier" -ldflags "$(cat release/LDFLAGS)" ./cmd/sing-box` 通过（验证包含 `assigned addresses:` 与 `route table:`）；`go test -v -tags with_zerotier ./protocol/zerotier/...` 全通过。
- `patches/` 0001–0006 已按 `0f8a77f3c` 重生并在临时 worktree 验证干净重放。
- 发版计划：合入 `testing` 并同步客户端仓库（`moosetk/sing-box-for-android` / `moosetk/sing-box-for-apple`）至上游 `1.15.0-beta.2` 后，在合并后的 `testing` tip 上打 annotated tag `v1.15.0-beta.2`，触发新鲜的 SFA / SFI / Linux amd64 & arm64 构建并发布预发布版 `v1.15.0-beta.2`。不移动任何既有 tag。

## 上游同步 4047513ce（2026-12-18，只同步不发版）

上游 `SagerNet/sing-box` `testing` tip 现为 `4047513ce96be7e0e8ea33a05480e0d733d8944f`（2026-12-17 19:03 北京时间 force push，"Fix TCP dispatch loops in the Go TUN stack"）。此前的 Lint 修复提交 `d64b515ac`（`daemon/started_service.go` 两处 `common.Ptr(LogLevel(...))` → `new(LogLevel(...))`）已被上游后续 force push 改写出历史，但修复内容保留在 `4047513ce` 中。上游**再次重写了历史**：上次同步基线 `1718cc952` 已不是新 tip 的祖先，merge-base 回退到 `dd137b2c1`。上游 tip 自身 CI：Lint 10/10、Test 6/6、Build 通过。

- 直接 `git merge` 产生 296 个冲突文件，不可行；按 `patches/README.md` 备用办法在干净的 `upstream/testing`（`4047513ce`）上重放 `patches/`。
- **上游把文档移出 `testing`**（"Move documentation to sing-box.sagernet.org"），`docs/` 下只剩 `docs/schema.json`，因此旧 0002 中 endpoint index / build-from-source 的文档改动无法应用。Xiang Xiang 2026-12-18 决定：**只保留两篇 ZeroTier 文档页**（`docs/content/docs/configuration/endpoint/zerotier.mdx` 与 `docs/content/translations/configuration/endpoint/zerotier.zh-Hans.mdx`），其余接受上游的文档删除。0002 的代码部分（`constant/proxy.go`、`include/registry.go`）单独应用。
- 0003 在 `experimental/libbox/ffi.json` 冲突（上游新增 `with_sstp`），解决为同时保留 `with_sstp` 与 `with_zerotier`。
- **fork 代码适配**：上游 sing-tun 把 `tun.UpdateRouteOptions` 改名为 `UpdateOptions`，经 Xiang Xiang 确认，`protocol/zerotier/bridge.go:246` 改为 `current.UpdateOptions(tunOptions)`。
- 0005（AGENTS.md / HANDOFF.md）与 `third_party/zerotier-go` 按惯例从原 `testing` 恢复。
- 重放分支：`sync/reapply-upstream-4047513ce`；合并分支 `sync/merge-upstream-4047513ce`（merge commit，parents：`fc39e3ee9` ← 原 fork tip + 重放 tip；树与重放结果一致）→ [PR #32](https://github.com/moosetk/sing-box/pull/32) → `testing`（merge commit `1d311efed5`）。
- fork 面核验：`with_zerotier` 仅在 `experimental/libbox/ffi.json` 的 `build.tags`（未写入 `release/DEFAULT_BUILD_TAGS_*`）；`TypeZeroTier`（`constant/proxy.go`）与 `registerZeroTierEndpoint`（`include/registry.go`）保留；`go.mod` 保留 zerotier-go require 与 `replace => ./third_party/zerotier-go`，lz4 4.1.27；`third_party/zerotier-go` 树与原 `testing` 一致；SFA / SFI / 窄 Linux amd64/arm64 workflow 保留；官方 Build / Linux / Docker 保持 `workflow_dispatch`-only 且 `retention-days: 1`；`AGENTS.md` 不变。
- `patches/` 0001–0006 已按 `4047513ce` 重生（0001 含 `UpdateOptions` 适配；0002 只含注册与两篇 ZeroTier 文档页），`patches/README.md` 已同步更新；在临时 worktree 验证可干净重放到 `4047513ce` 并得到相同的树。
- **本次不发版、不打 tag、不移动既有 tag**：上游最新 release 仍为 `v1.15.0-beta.1`（prerelease，2026-12-12），本仓库已有同名 tag/Release。PR #31 未回退。

## 上游同步 a5eca4d79（2026-12-16，只同步不发版）

上游 `SagerNet/sing-box` `testing` tip 现为 `a5eca4d79`（2026-12-15，"Fix libbox stream sessions deadlocking…"）。上游**再次重写了历史**：上次同步基线 `d1abdf6e6` 已不是新 tip 的祖先（fetch 显示 forced update），merge-base 回退到 `c549feb93`；`c549feb93..upstream/testing` 共 134 个提交，fork 侧独有历史 635 个提交。

- 分叉过深，直接 `git merge` 不可行；按 `patches/README.md` 备用办法在干净的 `upstream/testing`（`a5eca4d79`）上重放 `patches/` 0001–0004、0006（全部干净应用，无冲突），0005（AGENTS.md / HANDOFF.md）按惯例从原 `testing` 恢复，并从原 `testing` 恢复 `third_party/zerotier-go` 树。
- 重放分支：`sync/reapply-upstream-a5eca4d79`（tip `9cea1d89e`）；合并分支 `sync/merge-upstream-a5eca4d79`（merge commit `d7dbc2d54`，parents：`4e2f6a686` ← 原 fork tip + 重放 tip；树与重放结果一致，`c9c48332c`）→ [PR #29](https://github.com/moosetk/sing-box/pull/29) → `testing`，merge commit `0c49c5154`（parents：`4e2f6a686` ← 原 fork tip + PR head `d7dbc2d54`）。`a5eca4d79` 已是 `testing` 祖先。两个 sync 分支保留未删。
- **本次不发版、不打 tag、不移动既有 tag**：上游最新 release 仍为 `v1.15.0-beta.1`（prerelease，2026-12-12），本仓库已有同名 tag/Release（2026-12-14，见下节）。
- fork 面核验：`with_zerotier` 仅在 `experimental/libbox/ffi.json` 的 `build.tags`（未写入 `release/DEFAULT_BUILD_TAGS_*`）；`TypeZeroTier`（`constant/proxy.go`）与 `registerZeroTierEndpoint`（`include/registry.go`）与上游新增的 IKEv2 / MASQUE / Tailcat 注册并存；`go.mod` 保留 `github.com/metacubex/zerotier-go` require 与 `replace => ./third_party/zerotier-go`，lz4 保持 4.1.27（上游为 4.1.26）；`test/go.mod` 保留公共 zerotier-go indirect require（test 模块无 replace）；`third_party/zerotier-go` 树在位；官方 Build / Linux / Docker 保持 `workflow_dispatch`-only（fork 补丁移除 build.yml 的 push 触发、docker/linux.yml 的 release 触发，并给 upload-artifact 步骤加 `retention-days: 1`）；官方包名不变（`io.nekohasekai.sfa` / `io.nekohasekai.sfajb`）。
- `patches/` 0001–0006 已按 `a5eca4d79` 重生，并在临时 worktree 验证：6 个补丁全部通过 `git apply --check`，在干净上游上应用（+ `git add -f AGENTS.md`，恢复 `third_party/zerotier-go`）后树与重放结果逐字节一致（`c9c48332c`）。
- 验证方式：本机无 Go 工具链（无 go），本地 `go build` / `go test` 以 PR CI 替代。上游 tip `a5eca4d79` 自身 CI 基线：Lint（run 49514299700）失败于 `daemon/started_service.go:438:17` / `:486:30` 两处 `modernize`（`call of Ptr(x) can be simplified to new(x)`）；Test（run 49514299465）ubuntu 两个 job 均只失败于 `TestHTTPOutboundHTTP3NoFallback`（quic: transport closed，~10s），`TestMASQUEPacketTooBig` 通过，macOS / Windows 通过。
- PR #29 CI 结果与判定：
  - **Lint 10/10 失败** —— 与上游自身 Lint run 49514299700 完全相同（同文件同两行 modernize），且 `daemon/started_service.go` 在重放树中与上游逐字节一致 → 上游既有问题，豁免。
  - **Test ubuntu ~1.26 / ~1.27 失败** —— 均只失败于 `TestHTTPOutboundHTTP3NoFallback`（~10.2s / ~10.3s，attempt 1 与 rerun attempt 2 相同），与上游基线一致 → 豁免。`TestMASQUEPacketTooBig` 本次全部通过。
  - **Test macOS ~1.26** —— attempt 1 / 2 均因 GitHub hosted macOS arm64 runner 容量不足被取消（"not acquired by Runner"，未获得 runner、无步骤执行，属基础设施问题），attempt 3 rerun 通过（macOS 上 "Test HTTP transports" 步骤本就跳过，与上游一致）。**Test macOS ~1.27、Windows ~1.26 / ~1.27 通过。**
  - 按上述判定以 merge commit 合入（`gh pr merge --merge --match-head-commit d7dbc2d54`）。回填 PR 为纯文档改动（HANDOFF.md），其 CI 若复现同样失败按本条豁免。

### 上游本次同步的关键变化（影响 fork 面）

- **新协议端点类型**：IKEv2（client/server + DNS transport）、MASQUE、Tailcat —— `constant/proxy.go` 新增 `TypeIKEv2Client/Server`、`TypeMASQUEClient/Server`、`TypeTailcat`；`include/registry.go` 新增 `registerIKEv2Endpoints`、`masque.RegisterEndpoint`、`registerTailcat*`、`registerIKEv2DNSTransport`。
- **`experimental/libbox/ffi.json` 大幅重写**：tag 列表新增 `with_ikev2`、`badlinkname`、`tfogo_checklinkname0`、`with_tailscale` 及 `ts_omit_*` 系列；fork 的 `with_zerotier` 已并入该列表。
- **依赖更新**：go 1.26.0 → 1.26.11；新增 `sing-ikev2`；`sing-anytls` 位置移动；quic-go `0.66.0-sing-box-mod`；`sing` / `sing-tun` / `sing-vmess` 等伪版本更新；`sing-ffi`（indirect）`v0.1.0-beta.4` → `v0.1.0-beta.5`；lz4 上游仍为 4.1.26（fork 由 0003 保持 4.1.27）。
- **CI / 仓库结构**：`.gitmodules` +3（Windows 客户端 submodule 等）；`build.yml` 上游仍保留 push 触发（stable/testing/unstable），由 fork 补丁移除；`linux.yml` / `docker.yml` 上游已注释 push 触发，fork 补丁另移除 `release: published` 触发；`stale.yml` 被上游删除。
- **文档**：新增大量端点文档页（en + 约 50 种翻译）与 build-from-source 更新；fork 的 ZeroTier 文档行（endpoint index、build-from-source 表）保留。
- 其余为上游内部修复（libbox stream session 死锁修复等），fork 面无需改动。

## 已发版 v1.15.0-beta.1（2026-12-14）：上游标签 f2f39e66 + gomobile 客户端

Xiang Xiang 决定从上游标签 f2f39e661e5cdc0afa08e5b5a35a2b8a0b736798 发版，客户端用 gomobile。

- 发版分支 / tag：`release/v1.15.0-beta.1-gomobile` tip `e22588595`（父 `2d36fcca8` → `f2f39e66`）
- Release：https://github.com/moosetk/sing-box/releases/tag/v1.15.0-beta.1
- Android：`7c780734`（`4593912` + 只出 armeabi-v7a/arm64-v8a）
- Apple：`a1541373`（`00bfe02` + rootless iphoneos-arm64 + iOS 15 toolbar）
- 构建：SFA [49197570719](https://github.com/moosetk/sing-box/actions/runs/49197570719)、Linux [49197599048](https://github.com/moosetk/sing-box/actions/runs/49197599048)、SFI [49199671337](https://github.com/moosetk/sing-box/actions/runs/49199671337)
- `testing` 仍为 `cf597c676`（sing-ffi 迁移保留，未为此发版改动）
- 客户端 feature 分支未动：Android `d0f740c02`、Apple `41469ee69`

完整资产：SFA armeabi-v7a/arm64-v8a、SFI iphoneos-arm64 deb、linux-amd64/arm64、SHA256SUMS。


---

# sing-box ZeroTier Endpoint 交接

更新于 2026-12-14 10:05（Asia/Shanghai）。

全局规则以 [`moosetk/agent-guide`](https://github.com/moosetk/agent-guide) 为准；本仓库短抄与红线见 `AGENTS.md`。换手前先读本文件。

## 客户端 sing-ffi 迁移完成；v1.15.0-beta.1 仍未发版（2026-12-14，发版提交有歧义，暂停待 Xiang Xiang 决定）

Xiang Xiang 2026-12-14 08:33 指示「迁移 发版」。两个客户端分支已迁移到 sing-ffi，SFA / SFI / Linux 三个构建均已通过并完成字符串校验；但**没有发版、没有打 tag**：发版提交的选择存在歧义，按 testing 发版会发布与上游 v1.15.0-beta.1 不同的代码。

### 客户端迁移（merge commit）

- Android `moosetk/sing-box-for-android`：分支 `sync/sing-ffi-beta1`（`4bcc86042`，parents `afd3f3658` + 上游 `dev` `3ef43281`）→ [PR #5](https://github.com/moosetk/sing-box-for-android/pull/5) → `feature/zerotier-sfa-abi` tip `d0f740c02`。结果树 = 上游 `dev` `3ef4328` + fork 独有的「只出 armeabi-v7a / arm64-v8a、不出 universal」改动。`VERSION_NAME=1.15.0-beta.1`、`VERSION_CODE=758`、`GO_VERSION=go1.27.5`。冲突文件 `PlatformInterfaceWrapper.kt`、`RootServer.kt`、`version.properties` 取上游版本（fork 分支在这些文件上只是落后于上游，没有 fork 独有逻辑）。
- Apple `moosetk/sing-box-for-apple`：分支 `sync/sing-ffi-beta1`（`6d3dc96db`，parents `e2b0f29c7` + 上游 `dev` `c3f46c6bd`）→ [PR #5](https://github.com/moosetk/sing-box-for-apple/pull/5) → `feature/zerotier-sfi-arm64-deb` tip `41469ee69`。结果树 = 上游 `dev` `c3f46c6` + fork 独有改动（`Jailbreak/package.sh` 只打 rootless `iphoneos-arm64` deb；`SFI/MainView.swift` 保持 iOS 15 工具栏内容无条件显示）。`MARKETING_VERSION = "1.15.0-beta.1"`。

### 构建与校验

- SFA [49186337637](https://github.com/moosetk/sing-box/actions/runs/49186337637)（testing `44ac1fc85`）：成功。`SFA-1.15.0-beta.1-arm64-v8a.apk`（38,315,397 字节，SHA-256 `188cafc3d1bb67c0ccd1b2ec34fff8e58bbd8f38a8d6895a941b5a231d054a4a`）、`SFA-1.15.0-beta.1-armeabi-v7a.apk`（38,570,439 字节，SHA-256 `a41ddcb1749dd3eb6228711e379ac6e76ad92ed49754f8d67500ee38ea133d07`）。两个 APK 的 `libbox.so` 都含 `assigned addresses:` / `route table:`；v2 签名通过，签名证书 SHA-256 `549b7914…0d6f` 与 alpha.18 相同；包名 `io.nekohasekai.sfa`，versionCode 758。
- Linux [49186344565](https://github.com/moosetk/sing-box/actions/runs/49186344565)（testing `44ac1fc85`）：成功。amd64 SHA-256 `2bf0c100c4ab73e780ad000525ddb60f753528180d7a6c5f27316fc95cfaaa18`，arm64 SHA-256 `01fdbaabcfd910d044a3c5b9f99d9845c8bbc5d7a28cbb25fd130fd7b14a06b5`；两端二进制都含两个字符串；`sing-box version` 为 1.15.0-beta.1，Tags 含 `with_zerotier`。
- SFI [49186340906](https://github.com/moosetk/sing-box/actions/runs/49186340906)（testing `44ac1fc85`）：两次都失败，Xcode 26.3 在解析 Swift 包时崩溃（`IDESPMWorkspaceDelegate` 中的 `NSInvalidArgumentException`，exit 134）。
- 修复：[PR #24](https://github.com/moosetk/sing-box/pull/24) 先解析 Swift 包，并且只在出现该崩溃特征时重试 → merge commit `869d2982e`（parents `44ac1fc85` + `88e31229b`），树与 `88e31229b` 一致，只改了 workflow。
- SFI [49189047076](https://github.com/moosetk/sing-box/actions/runs/49189047076)（分支 `ci/sfi-resolve-packages-retry` `88e31229b`）：第 1 次因 macos-15 runner 容量不足未被分配；第 2 次成功，解析包第 1 次崩溃、第 2 次成功。`SFI-1.15.0-beta.1-iphoneos-arm64.deb`（29,502,356 字节，SHA-256 `5f5d93e1b6bf18a4add214a1ae3d4906e6b771a7535c7c3cde60dc0cf197c372`），包 `io.nekohasekai.sfajb`，架构 `iphoneos-arm64`，`Library.framework/Library` 含两个字符串。
- 以上产物都只是 Actions artifact（保留 1 天），**没有**挂到任何 Release。

### 为什么没有发版

- 上游 tag `v1.15.0-beta.1` = `f2f39e661`，不在上游 `testing` 的历史里（12-13 上游重写了历史）。重写后对应的「Bump version」是 `4a8cf752e`，但它与 tag 在非 docs 文件上相差 53 个文件，其中包括删除 CCM/OCM（tag 的 `DEFAULT_BUILD_TAGS` 含 `with_ccm,with_ocm`，重写后的历史不含）。
- 上游 `testing` tip `debff34a` 在 `4a8cf752e` 之后还有 25 个提交，其中包括 12-13 的 libbox sing-ffi 迁移。tag 本身用 gomobile（`cmd/internal/build_libbox`），没有 sing-ffi。
- 上游客户端的 beta.1 版本提交（android `4593912`、apple `00bfe02`，12-12）早于客户端 sing-ffi 迁移（12-13），所以上游 beta.1 的客户端是 gomobile 版。
- 因此有两种做法，发布的代码不同：(a) 在 fork `testing`（上游 `debff34a` + fork 补丁）上发版，核心和客户端都是 sing-ffi，并包含 beta.1 之后的上游改动；(b) 以 tag `f2f39e66` 为基础重放 fork 补丁，客户端用上游 beta.1 时的 gomobile 版本，更接近上游实际发布的代码，但这与「迁移到 sing-ffi」的方向相反。需要 Xiang Xiang 决定选哪种。
- 既有 tag 未移动。完整官方客户端包仍为 `v1.15.0-alpha.18`。

## 上游同步 debff34a；v1.15.0-beta.1 发版受阻（2026-12-14，只同步不发版）

上游 `SagerNet/sing-box` `testing` tip 现为 `debff34a`（2026-12-13）；上游已发 tag **v1.15.0-beta.1**（`f2f39e661`，2026-12-12；该 tag 不是 `testing` tip 的祖先，`testing` 其后还有新提交）。本仓库原 `testing` tip `50868b33` 与上游分叉过深，直接 `git merge --no-ff upstream/testing` 产生 109 个冲突（merge-base 回退到 `45705f2f`），已 abort；按 `patches/README.md` 备用办法在干净的 `upstream/testing` 上重放 `patches/` 0001–0006。

- 重放分支：`sync/reapply-upstream-debff34a`（tip `72e304d82`）；merge 分支 `sync/merge-upstream-debff34a`（`a93ae7ced` + NDK 对齐 `1aae62fb0`）。
- **PR #22 已合并**：`testing` tip 为 merge commit `ffbbc5bea`（parents：`50868b33` ← 原 fork tip，`1aae62fb0` ← PR head）；树与重放结果一致（等于上游 `debff34a` + fork 独有改动）。两个 sync 分支保留未删。
- CI：Lint 10/10 通过；Test 4/6 通过（macOS、Windows 双 Go 版本）。2 个 ubuntu Test 失败均为上游既有 flaky 测试 `TestMASQUEPacketTooBig`（~77.5s EOF），**上游 tip `debff34a` 自身 CI 以相同方式失败**，重跑一次仍同样失败，与 fork 改动（ZeroTier 代码带 build stub）无关。
- **本次不发版、不打 tag、不移动既有 tag。**

### 上游本次同步的关键变化（影响 fork 面）

- **文档迁移到 Fumadocs**：`docs/content/**`（`.mdx`），`mkdocs.yml` 与旧 `docs/*.md` 布局删除。ZeroTier 文档已移植到 `docs/content/docs/configuration/endpoint/zerotier.mdx` + `docs/content/translations/configuration/endpoint/zerotier.zh-Hans.mdx`，示例 JSON 内联进文档；endpoint index 表与 build-from-source（en + zh-Hans）已加 ZeroTier / `with_zerotier` 行。
- **`docs/schema.json` 不再手工 patch**：schema 由 `sing-box schema` 从代码 registry（`include.Context` + `option.Options` 反射）生成，`option/zerotier.go` 自动被包含。旧 patch 中的 schema.json / mkdocs.yml / docs/examples 部分已丢弃。
- **libbox 构建标签位置变更**：`cmd/internal/build_libbox/main.go` 已删除，标签移到 `experimental/libbox/ffi.json` 的 `build.tags`；fork 的 `with_zerotier` 加在那里（仍未写入 `release/DEFAULT_BUILD_TAGS_*`）。
- **客户端 libbox 机制改为 sing-ffi**：`Makefile` 的 `lib_android` / `lib_apple` 目标经 `go tool sing-ffi build experimental/libbox/ffi.json` 构建；Android 产出 per-ABI aar，由 `cmd/internal/merge_aar` 合并为 `libbox.aar` / `libbox-legacy.aar`；Apple 产出本地 Swift package（`Frameworks/Libbox`，客户端用 `XCLocalSwiftPackageReference` 引用）。
- **上游客户端改为 git submodules**（`clients/android` / `clients/apple` / `clients/desktop`）；fork workflow 仍检出 moosetk 客户端 fork 到 sibling 目录。
- 上游 CI Go 版本 1.27.5；NDK r28（28.0.13004108）；Kotlin 2.4.10。

### fork 面已做的适配

- `constant/proxy.go`（`TypeZeroTier` + display name）、`include/registry.go`（`registerZeroTierEndpoint`）、`protocol/zerotier/*`、`option/zerotier.go`、`include/zerotier*.go`：原样重放。
- `go.mod` / `go.sum`：zerotier-go require + `replace => ./third_party/zerotier-go`；`pierrec/lz4/v4` 4.1.26→4.1.27（zerotier-go 要求）；`test/go.mod` / `test/go.sum` 同步（test 模块无 replace，走公共模块）。`third_party/zerotier-go` 树从 `origin/testing` 恢复。
- `sfa-zerotier.yml`：改为 sing-ffi 流程（Go 1.27.5 + GOTOOLCHAIN=local、sdkmanager 装 NDK r28、Kotlin 2.4.10（KOTLIN_HOME）、per-arch `make lib_android`、`merge_aar` → 客户端 `app/libs/`、AAR 与 APK 双重字符串校验、官方签名 secrets、`retention-days: 1`）。
- `sfi-zerotier-deb.yml`：改为 `.github/patch_go_for_ios.sh` + `make lib_apple TARGET=ios/arm64`，Swift package 拷到客户端 `Frameworks/Libbox`；deb 打包与字符串校验保留。**注意：客户端分支尚未迁移，此 workflow 目前会失败（见下）。**
- `linux-zerotier-binaries.yml`：Go 1.27.5，其余不变。
- `build.yml` 冲突解决：同时保留上游 `if-no-files-found: error` 与 fork `retention-days: 1`；官方 Build / Linux / Docker 保持 `workflow_dispatch`-only。
- `patches/` 0001–0006 已按 `debff34a` 重生（0002 改为 Fumadocs 路径；0003 改为 `ffi.json` + 模块；`third_party/` 树不进 patch，恢复方式见 `patches/README.md`）。

### 本地验证（go1.27.5 darwin/arm64，GOTOOLCHAIN=local）

- `go build -tags with_zerotier,<DEFAULT_BUILD_TAGS_OTHERS> ./cmd/sing-box`：成功。
- `go test ./protocol/zerotier/ -tags with_zerotier`：通过。
- 二进制含 `assigned addresses:` 与 `route table:`。

### 发版受阻原因（v1.15.0-beta.1 未发）

上游 2026-12-13 把**两个客户端仓库都迁移到 sing-ffi bindings**：android `8cfd7f83`（+1714/−1519，"Use sing-ffi bindings for libbox"）+ `086a1d33`（+323/−306，FFI 值类型与异步本地 DNS）；apple `1f2ed339`（+920/−1354）。fork 客户端分支 `feature/zerotier-sfa-abi` / `feature/zerotier-sfi-arm64-deb` 仍是 12-08 的旧 gomobile 风格 API，**无法对着新 aar / Swift package 编译**。因此 SFA / SFI 资产构建与字符串校验无法完成，完整官方包发版条件不满足。客户端 sing-ffi 迁移不在本次同步范围内。

**下一步（若 Xiang Xiang 要完整包）**：把两个 fork 客户端分支迁移到 sing-ffi（fork 自有改动很小：android 约 9 个文件——build.gradle.kts、3 个 aidl、PlatformInterfaceWrapper.kt、RootClient.kt、RootServer.kt、settings.gradle.kts、version.properties；apple 主要是 Jailbreak deb 打包脚本与版本号），然后在上游同名版本 tag 上重跑 `sfa-zerotier.yml` / `sfi-zerotier-deb.yml` / `linux-zerotier-binaries.yml`，校验字符串后再发版。**Linux-only 发版**不受客户端迁移影响（`linux-zerotier-binaries.yml` 只依赖本仓库），但仅在用户明确要求时执行。

### 既有状态不变

- 完整官方客户端包仍为 `v1.15.0-alpha.18`；ASB Linux leaf 控制器可见性问题（17.3 待实机验证）仍是历史未决项，见下文。
- 不要移动 `v1.15.0-alpha.16` / `.16.1` / `.17` / `.17.1` / `.17.2` / `.17.3` / `.18`。

## 上游 history rewrite 补丁重放同步（2026-12-11，只同步不发版）

上游 `SagerNet/sing-box` `testing` 于 2026-12-11 重写历史，tip 现为 `d23e153a3`（含「Disable loopback address in App Store builds」等；上游 GitHub Release / tag 仍为 **v1.15.0-alpha.18**）。本仓库原 `testing` tip `397a35aba` 与上游已分叉，直接 merge 会冲突。

按 `patches/README.md` 备用办法：在干净的 `upstream/testing`（`d23e153a3`）上重放 `patches/`，并恢复 `third_party/zerotier-go` 与 test 模块对 `zerotier-go` 的依赖，再以 **merge commit** 合入 `testing`（保留双亲，不 squash / rebase / force-push）。

- 重放分支：`sync/reapply-upstream-d23e153a` @ `744e4a7f8`
- `testing` tip：merge `f4ea1efec`（parents：`397a35aba` ← 原 fork tip，`744e4a7f8` ← 重放 tip）；树与重放 tip 一致，等于上游 `d23e153a3` + fork 独有改动
- **本次不发版、不打 tag、不移动既有 tag**（本仓库已有 `v1.15.0-alpha.18` → `de75c5023`）
- 本地已验证：`go build -tags with_zerotier ./cmd/sing-box` 成功；`go test ./protocol/zerotier/ -tags with_zerotier` 通过；二进制含 `assigned addresses:` / `route table:`；`with_zerotier` 仅在 libbox shared tags，未写入 `DEFAULT_BUILD_TAGS_*`
- `patches/` 已按新的上游 tip 重生
- 上游 App Store 构建若设置 `tun.loopback_address` 会报错；GitHub / Linux 构建不受影响
- 未开同步 PR（本地 merge commit 后直接快进推送 `testing`）；侧枝保留于 `sync/reapply-upstream-d23e153a`

### 发版规则（2026-12-11 起）

Xiang Xiang 明确：

1. **只有上游发版时，moosetk/sing-box 才发版。**
2. **版本号与上游完全相同**，不再追加 `.1` / `.2` 后缀。
3. 上游尚未发版、或同名 tag 已存在于本仓库时：只同步 `testing`，不打 tag、不发 Release。

## 正式发版 v1.15.0-alpha.18（2026-12-08 工作日上游同步）

已将上游 `SagerNet/sing-box` `testing` tip `bbfdc9d5c`（changelog **1.15.0-alpha.18**，84 个新提交）以 merge commit 合入本仓库 `testing`（[PR #19](https://github.com/moosetk/sing-box/pull/19) → merge `de75c5023`），并发布完整官方预发布 **[v1.15.0-alpha.18](https://github.com/moosetk/sing-box/releases/tag/v1.15.0-alpha.18)**：

- 签名 SFA `armeabi-v7a` / `arm64-v8a`（`io.nekohasekai.sfa`）
- SFI rootless `iphoneos-arm64` deb（`io.nekohasekai.sfajb`）
- `sing-box-1.15.0-alpha.18-linux-amd64.tar.gz` / `linux-arm64`（DEFAULT_BUILD_TAGS + `with_purego` + `with_zerotier`）
- `SHA256SUMS`
- 发布前已确认 SFA `libbox.so`、SFI `Library.framework/Library`、两端 Linux 二进制含 `assigned addresses:` / `route table:`
- 客户端：`sing-box-for-android` `VERSION_NAME=1.15.0-alpha.18` / `VERSION_CODE=756`（[PR #4](https://github.com/moosetk/sing-box-for-android/pull/4)）；`sing-box-for-apple` `MARKETING_VERSION=1.15.0-alpha.18`（[PR #4](https://github.com/moosetk/sing-box-for-apple/pull/4)）
- `patches/` 已按 alpha.18 tip 重生。未移动既有 tag。

**说明：** 本发版是工作日上游同步的完整官方包；下方「17.3 / ASB 控制器可见性」诊断与待实机验证内容仍保留作历史。本发版未继续深挖该问题。

## 当前状态（2026-12-07 已发版 `v1.15.0-alpha.17.3`，待 ASB 实机验证）

已在 `third_party/zerotier-go` 修复 Linux `v1.15.0-alpha.17.2` 仍无法从控制器拿到配置的根因（PR #17 → `3082c7be`），并发布 Linux-only 预发布 **`v1.15.0-alpha.17.3`**（仅 Linux amd64/arm64，SFA/SFI 仍用 `v1.15.0-alpha.17`）：

- **根因：** PR #13（`v1.15.0-alpha.17.2`）只扇出了 `VerbWhois`，但 `sendNetworkConfigRequestPacketLocked` 仍通过 `bondedPathsLocked` → `bestPeerPathLocked` → `bestRootPeerPathLocked` 只向延迟最低的**单个**根（ASB 上为 `778cde7190` / `103.195.103.66:9993`）发送 `VerbNetworkConfigRequest`。控制器 `dea1cf6acb` 到 `778cde7190` 不通，导致入网请求全部丢失。
- **修复内容（PR #17 → `3082c7be`）：**
  - `third_party/zerotier-go/node.go`：新增 `usableRootPathsLocked`，并在 `contactNetworkSpecialistsLocked` 无直连路径时向所有存活根发送中继 `HELLO`。
  - `third_party/zerotier-go/bonding.go`：`bondedPathsLocked` 在无直连路径且发送 `VerbNetworkConfigRequest` 时返回 `usableRootPathsLocked`（经 `trySendPacketWithFlowLocked` 自动多路径克隆发送与 `pending` 追踪）。
  - `third_party/zerotier-go/node_test.go`：新增 `TestNetworkConfigRequestFansOutToUsableRootsWithoutDirectPath`（注：CI `linux-zerotier-binaries.yml` 只跑构建与字符串校验，未单独跑 `go test`）。
  - `third_party/zerotier-go/FORK.md`：补充第 3 条 fork delta 说明。
- **待办：** 在 ASB 升级到 `v1.15.0-alpha.17.3` 并验证能否从自建控制器 `dea1cf6acb` / 官方控制器收到 `assigned addresses:` 与 `route table:`。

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
- 有上游更新且合并 / 补丁重放干净 → merge commit 合入 `testing`。同步时须保留 `third_party/zerotier-go` 与 `go.mod` 的 replace。
- **只有上游发版时才发版**；版本号与上游相同，**不加** `.1` / `.2` 后缀。上游未发版或同名 tag 已存在 → 只同步，不打 tag、不发 Release。
- 冲突无法干净解决，或 Lint/Test 无法修复 → 停止并报告，不合并、不发版。
- 不要移动 `v1.15.0-alpha.16` / `v1.15.0-alpha.16.1` / `v1.15.0-alpha.17` / `v1.15.0-alpha.17.1` / `v1.15.0-alpha.17.2` / `v1.15.0-alpha.17.3` / `v1.15.0-alpha.18`。
- 正式资产：SFA armeabi-v7a + arm64-v8a、SFI iphoneos-arm64 deb、`sing-box-$VERSION-linux-amd64.tar.gz`、`sing-box-$VERSION-linux-arm64.tar.gz`、`SHA256SUMS`。Linux 通过 `linux-zerotier-binaries.yml`（`DEFAULT_BUILD_TAGS` + `with_purego` + `with_zerotier`，不改 `DEFAULT_BUILD_TAGS_*`）。
- 若用户只要 Linux 包，只跑 `linux-zerotier-binaries.yml`，不要跑 `sfa-zerotier.yml` / `sfi-zerotier-deb.yml`，也不要改客户端版本号。

## 正式预发布

### v1.15.0-alpha.18（当前完整官方包；工作日上游同步）

- Tag：`v1.15.0-alpha.18`（annotated，指向 `de75c5023`；合入 PR #19）
- 预发布：https://github.com/moosetk/sing-box/releases/tag/v1.15.0-alpha.18
- 标题：`v1.15.0-alpha.18 (moosetk fork, ZeroTier)`
- 完整：SFA armeabi-v7a / arm64-v8a + SFI iphoneos-arm64 deb + Linux amd64/arm64 + `SHA256SUMS`
- 构建 tip：`de75c5023`；上游 tip：`bbfdc9d5c`
- Workflows：SFA [`47979380373`](https://github.com/moosetk/sing-box/actions/runs/47979380373)、SFI [`47979384041`](https://github.com/moosetk/sing-box/actions/runs/47979384041)、Linux [`47979387159`](https://github.com/moosetk/sing-box/actions/runs/47979387159)
- **未**移动 `v1.15.0-alpha.16` / `.16.1` / `.17` / `.17.1` / `.17.2` / `.17.3`

| 资产 | 大小（字节） | SHA-256 |
| --- | ---: | --- |
| `SFA-1.15.0-alpha.18-arm64-v8a.apk` | 36,987,743 | `0dcf822ab727530521b1093639da2b5ffe95d4e9b8f9b4d3cdf58db87c045081` |
| `SFA-1.15.0-alpha.18-armeabi-v7a.apk` | 37,086,749 | `cb73bbbf107301271090e13f6f2549aadaa5c820c28ebeb976938bafd94897c6` |
| `SFI-1.15.0-alpha.18-iphoneos-arm64.deb` | 28,592,644 | `44f873cee73963e613f30f6c4ba5348192b7a5beba72d9defb29de303dfdf6e4` |
| `sing-box-1.15.0-alpha.18-linux-amd64.tar.gz` | 31,831,794 | `3311f9ff6be6bcc37411c16f69a410b7278a59592280e350b093b6b47086cce2` |
| `sing-box-1.15.0-alpha.18-linux-arm64.tar.gz` | 29,146,318 | `1b9bc06b23f33beb36bf6d3d3d19697269aa246f1b5028094faf083c6a64ebfb` |

### v1.15.0-alpha.17.3（上一版 Linux-only；保留）


- Tag：`v1.15.0-alpha.17.3`（annotated，指向 `3082c7be`；合入 PR #17）
- 预发布：https://github.com/moosetk/sing-box/releases/tag/v1.15.0-alpha.17.3
- 标题：`v1.15.0-alpha.17.3 (Linux-only NetworkConfigRequest fan-out)`
- **仅** Linux amd64/arm64 + `SHA256SUMS`。**未**重编 SFA / SFI；客户端请继续用 `v1.15.0-alpha.17`。
- Linux：Actions run [`47785273535`](https://github.com/moosetk/sing-box/actions/runs/47785273535)（已通过 `assigned addresses:` 与 `route table:` 校验）
- **未**移动 `v1.15.0-alpha.16` / `v1.15.0-alpha.16.1` / `v1.15.0-alpha.17` / `v1.15.0-alpha.17.1` / `v1.15.0-alpha.17.2`。

| 资产 | 大小（字节） | SHA-256 |
| --- | ---: | --- |
| `sing-box-1.15.0-alpha.17.3-linux-amd64.tar.gz` | 31,821,248 | `62612d1e4bb4738e74599ee5f9ee655c5d420ff648236f282d785e756a628526` |
| `sing-box-1.15.0-alpha.17.3-linux-arm64.tar.gz` | 29,145,464 | `abfe7bfc5fb7ea5d8994c6fea7d2cf1771a0d6272d3caa374a2437c5881e8dde` |
| `SHA256SUMS` | 224 | （见 Release 附件） |

### v1.15.0-alpha.17.2（上一版 Linux；保留）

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

原生 `type: "zerotier"` Endpoint 已按设计落地。`with_zerotier` 仅在 libbox shared tags（现为 `experimental/libbox/ffi.json` 的 `build.tags`）与窄 Linux workflow 中启用，不写进 `release/DEFAULT_BUILD_TAGS_*`。上游模块仍声明为 `github.com/metacubex/zerotier-go`（原 pin `13fa6f45da5f3a3753e93bebd6b32583f1b3f59d`），源码经 `replace` 使用 `third_party/zerotier-go`（更新后的 Earth `default_planet.bin` + WHOIS 全根扇出；见 `third_party/zerotier-go/FORK.md`）。示例见 `docs/content/docs/configuration/endpoint/zerotier.mdx`（示例 JSON 已内联）。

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
- 暂停记录：PR #15 → `42d73225`
- `VerbNetworkConfigRequest` 与中继 specialist `HELLO` 多根扇出：PR #17 → `3082c7be`（Linux-only 发版 `v1.15.0-alpha.17.3`）

## 进行中

`testing` 已含上游 `d1abdf6e6` + 重放的 fork 补丁（2026-12-15 同步，见顶部章节）。**v1.15.0-beta.1 已按上游标签 `f2f39e66` + gomobile 客户端发版**（2026-12-14，见下节）；sing-ffi 客户端分支迁移已完成但尚未用于发版。完整官方客户端包现为 `v1.15.0-beta.1`（gomobile）；`v1.15.0-alpha.17.3` 的 ASB 实机验证仍是历史待办。不要移动已有 tag（含 `v1.15.0-beta.1`），不要在未要求时重编 SFA / SFI。

## 不要做

不要 squash / rebase 已合并的历史。不要改官方 SFA / SFI 包名。不要删除或缩短正式 GitHub Release 资产的保留期。不要使用用户的 Mac 或 CloudAgent 来编 iOS，也不要在用户的 Mac 上跑排查命令，除非 Xiang Xiang 明确要求。不要把未校验的旧 artifact 挂到新正式 Release。不要擅自重跑官方完整 Build / Linux 发行包 / Docker / Windows / macOS 矩阵。不要移动已有 tag（包括 `v1.15.0-alpha.16` / `.16.1` / `.17` / `.17.1` / `.17.2`）。未经要求不要重编 SFA / SFI。不要在同一主机同时跑官方 ZeroTier One 与 sing-box ZeroTier。不要回显 `identity_secret` 或 authtoken。
