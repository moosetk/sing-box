# sing-box ZeroTier Endpoint 交接

更新于 2026-12-05 03:47（Asia/Shanghai）。

## 仓库与 PR

- 核心 fork：https://github.com/moosetk/sing-box（默认分支 `testing`）
- 客户端 fork：https://github.com/moosetk/sing-box-for-android（`dev`，功能分支 `feature/zerotier-sfa-abi`）、https://github.com/moosetk/sing-box-for-apple（`dev`，功能分支 `feature/zerotier-sfi-arm64-deb`）
- 开放中的 PR：https://github.com/moosetk/sing-box/pull/1（`feature/zerotier-endpoint` → `testing`）。**在用户明确要求之前不要合并。** 客户端也各有一个未合并 PR（android #1、apple #1）。
- 核心 tip：`f6acf3cb77ac3c683bb16946a681d6348e3ccfb8`。Apple 客户端 tip：`75e0be93380800ebc6a85866ff98cd6360170879`（SFI 工具栏改为始终输出 ToolbarItem，以保持 iOS 15；丢掉会变成 optional ToolbarContent 的 iOS 26 `ToolbarSpacer`）。Git 作者为 `Moose <26472247+moosetk@users.noreply.github.com>`。
- 本仓库已有 `AGENTS.md`（上游 `.gitignore` 忽略该文件名，因此用 `git add -f` 纳入）和 `HANDOFF.md`。

## 已完成的实现

原生 `type: "zerotier"` Endpoint 已按设计落地，不是空 stub：

- 生命周期：`network_id` 必填；从 `identity_secret` 或 `state_directory` 加载/生成并持久化身份；`Start` 后创建 node、`Orbit` 配置的 Moon、`Join` 网络；网络就绪后用 Info 日志分别打印已分配地址、路由表和 MTU；`Close` 取消 loop/runtime context 并 `Wait` 工作协程。
- 流量：userspace 下 `DialContext` / `ListenPacket` 走 `*tun.Go` + `MemoryTun`，路由规则可把 ZeroTier 前缀（如 `10.144.0.0/16`）指向该 Endpoint；入站连接/报文通过 `NewConnectionEx` / `NewPacketConnectionEx` 交给 sing-box router。`system_interface` 已实现为 L3 TUN（入站由内核接收，默认不进 sing-box）。
- `with_zerotier` 仅加入 libbox shared tags，未写入 `release/DEFAULT_BUILD_TAGS_*`。
- zerotier-go 钉在 `13fa6f45da5f3a3753e93bebd6b32583f1b3f59d`（模块版本 `v0.0.0-20260813124750-13fa6f45da5f`）。因其要求，`pierrec/lz4/v4` 升到 `4.1.27`（上游有 retraction，已在 PR 中说明）。

## 构建与测试

- `go test -tags with_zerotier ./protocol/zerotier/` 已通过。
- `go build -tags "with_zerotier,<DEFAULT_BUILD_TAGS_OTHERS>" -ldflags "-checklinkname=0" ./cmd/sing-box` 已成功（未使用 cronet）。
- 示例与命令说明：`docs/examples/zerotier.md`、`docs/examples/zerotier-socks.json`、`docs/examples/zerotier-tun.json`。字段文档见 `docs/configuration/endpoint/zerotier.md` 与 `zerotier.zh.md`。

## 客户端制品

SFA 与 SFI 调试包都已成功，本地工作构建目录里有副本。**不要重编 SFA。** Artifact 保留 1 天。未打官方 tag / 未创建 GitHub Release。

### SFA（已签名，仅两个 ABI）

- 构建：https://github.com/moosetk/sing-box/actions/runs/47367060341
- 包名仍是官方 `io.nekohasekai.sfa`。APK 带 APK Signature Block（v2/v3），使用仓库里的 `ANDROID_KEYSTORE_*` secret。
- 文件：`SFA-1.15.0-alpha.16-arm64-v8a.apk`（36,956,795 字节，SHA-256 `d806029766a93b733495a3a119776621aac712e75dcb7e66a997bb443d1294a8`）、`SFA-1.15.0-alpha.16-armeabi-v7a.apk`（37,059,657 字节，SHA-256 `bfd9d05972f6e8547adbe32e5f1e6a938e265866e05251aa7f98316bb1a827aa`）。
- GitHub 制品约于 2026-12-05 23:51 Asia/Shanghai 过期（2026-12-05T15:51:45Z）。

### SFI（rootless `iphoneos-arm64` deb）

- 构建：https://github.com/moosetk/sing-box/actions/runs/47406162511 （在 `75e0be93` 工具栏修复之后成功）。Xcode 26.3 仍用于满足 libghostty-spm 的 Swift 6.2，部署目标与 `Depends` 保持 iOS 15。
- 包名仍是官方 `io.nekohasekai.sfajb`，显示名 `sing-box JB`，版本 `1.15.0~alpha.16`，`Architecture: iphoneos-arm64`，`Depends: firmware (>= 15.0)`。安装前缀为 rootless `/var/jb`（应用在 `/var/jb/Applications/sing-box.app`）。没有 `iphoneos-arm64e`，也没有 IPA。这是越狱 / Procursus 风格的 ldid 签名 deb，不是 App Store / IPA。
- 文件：`SFI-1.15.0-alpha.16-iphoneos-arm64.deb`（28,604,032 字节，SHA-256 `ae2ad0a4de40f6320537fd4b6f4f1bd5fd0c32f2dbb6e4f866ab3f6f3825f378`）。
- GitHub 制品约于 2026-12-06 03:45 Asia/Shanghai 过期（2026-12-05T19:45:45Z）。

## 按设计推迟或未做的部分

- ZeroTier DNS transport、on-demand、混合 system+userspace 栈、多 network、bonding、remote-trace、官方 TAP。
- `system_interface` 下，入站不经过 sing-box router。
- 未把 `with_zerotier` 加入官方默认标签集。
- 未打官方 tag / 未创建 GitHub Release，PR 未合并。

## 进行中

无。SFA 与 SFI 调试包已交付到本地构建目录。等待用户决定是否合并 PR 或正式发版。

## 不要做

不要合并 PR，不要打官方 tag，不要创建 Release，不要重编已成功的 SFA，不要使用用户的 Mac 或 CloudAgent 来编 iOS。不要改官方 SFA / SFI 包名。
