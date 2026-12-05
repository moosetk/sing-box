# sing-box ZeroTier Endpoint 交接

更新于 2026-12-05 08:54（Asia/Shanghai）。

## 仓库与 PR

- 核心 fork：https://github.com/moosetk/sing-box（默认分支 `testing`，现已包含 ZeroTier Endpoint）
- 客户端 fork：https://github.com/moosetk/sing-box-for-android（`dev`）、https://github.com/moosetk/sing-box-for-apple（`dev`）
- 三个 PR 均已用 **merge commit** 合并（未 squash / rebase）：
  - https://github.com/moosetk/sing-box/pull/1 → `testing`，merge commit [`28b1e3dd0f436307d2ad60c3a8b7ae01c0a46957`](https://github.com/moosetk/sing-box/commit/28b1e3dd0f436307d2ad60c3a8b7ae01c0a46957)（2026-12-05 07:18 Asia/Shanghai）。合并时 Lint 与 Test ubuntu/windows 已通过；Test macos-latest ~1.26 / ~1.27 是未抢到 hosted runner 的 15 分钟取消（空 runner、无步骤），不是真实测试失败。
  - https://github.com/moosetk/sing-box-for-android/pull/1 → `dev`，merge commit [`42b4b5025c89010730eaa0dd1dabcfed411bb28c`](https://github.com/moosetk/sing-box-for-android/commit/42b4b5025c89010730eaa0dd1dabcfed411bb28c)
  - https://github.com/moosetk/sing-box-for-apple/pull/1 → `dev`，merge commit [`2ef0fbfde04b0ea8384b8ce73e25b5de91f19f35`](https://github.com/moosetk/sing-box-for-apple/commit/2ef0fbfde04b0ea8384b8ce73e25b5de91f19f35)（含 iOS 15 工具栏修复 `75e0be9338`）

## 正式预发布

- Tag：`v1.15.0-alpha.16`（annotated，指向 merge commit `28b1e3dd`）
- 预发布（pre-release，非 SagerNet 官方版）：https://github.com/moosetk/sing-box/releases/tag/v1.15.0-alpha.16
- 标题：`v1.15.0-alpha.16 (moosetk fork, ZeroTier Endpoint)`
- 只附已构建的 SFA / SFI 包（未重编，未编 Linux / Windows / macOS 桌面 / SFM / tvOS / IPA / arm64e）。GitHub Release 资产需保留。

| 资产 | 大小（字节） | SHA-256 |
| --- | ---: | --- |
| `SFA-1.15.0-alpha.16-arm64-v8a.apk` | 36,956,795 | `d806029766a93b733495a3a119776621aac712e75dcb7e66a997bb443d1294a8` |
| `SFA-1.15.0-alpha.16-armeabi-v7a.apk` | 37,059,657 | `bfd9d05972f6e8547adbe32e5f1e6a938e265866e05251aa7f98316bb1a827aa` |
| `SFI-1.15.0-alpha.16-iphoneos-arm64.deb` | 28,604,032 | `ae2ad0a4de40f6320537fd4b6f4f1bd5fd0c32f2dbb6e4f866ab3f6f3825f378` |
| `SHA256SUMS` | 307 | `375e47256feb0bfd74677490e1e7f9763eae5eee4ac6e7c2110e527e9ee1e9e5` |

包名仍是官方 `io.nekohasekai.sfa` 与 `io.nekohasekai.sfajb`。SFA 为已签名 APK（v2/v3）。SFI 为 rootless `/var/jb`、`iphoneos-arm64`、`Depends: firmware (>= 15.0)` 的越狱 deb。

## 已完成的实现

原生 `type: "zerotier"` Endpoint 已按设计落地。细节见此前交接：身份持久化、Moon、Join、Info 日志、`DialContext` / `ListenPacket` / 入站路由、`system_interface` 为 L3 TUN。`with_zerotier` 仅在 libbox shared tags 中启用。zerotier-go 钉在 `13fa6f45da5f3a3753e93bebd6b32583f1b3f59d`。示例见 `docs/examples/zerotier.md`。

## 按设计推迟或未做的部分

- ZeroTier DNS transport、on-demand、混合 system+userspace 栈、多 network、bonding、remote-trace、官方 TAP。
- `system_interface` 下，入站不经过 sing-box router。
- 未把 `with_zerotier` 加入官方默认标签集。

## 文档：把 identity_secret 写入配置

已补充生成密钥、修改配置与持久化的具体步骤，见：

- `docs/configuration/endpoint/zerotier.zh.md`（中文完整步骤）
- `docs/configuration/endpoint/zerotier.md`
- `docs/examples/zerotier.md` 与 `docs/examples/zerotier.zh.md`

建议把完整的一行 `identity_secret` 写进配置（尤其是 SFA / SFI）。这些文档改动已由 https://github.com/moosetk/sing-box/pull/2 用 merge commit [`7098f24ccecbe0f8929c32d6d88c1275f8e05add`](https://github.com/moosetk/sing-box/commit/7098f24ccecbe0f8929c32d6d88c1275f8e05add) 合入 `testing`。该次只合并文档，没有打 tag，也没有发新版。已发布的 `v1.15.0-alpha.16` 不要重打同一 tag。

## 示例：identity_secret 占位符

`docs/examples/zerotier-tun.json` 与 `docs/examples/zerotier-socks.json` 已补上 `"identity_secret"` 占位字段。该改动由 https://github.com/moosetk/sing-box/pull/4 用 merge commit [`db84b7e3891fb699690efc1984d912cf15b9e416`](https://github.com/moosetk/sing-box/commit/db84b7e3891fb699690efc1984d912cf15b9e416) 合入 `testing`。该次只合并，没有打 tag，也没有发新版。

## CI：中间制品只保留一天

`sfa-zerotier.yml`、`sfi-zerotier-deb.yml` 和 `docker.yml` 里的 `actions/upload-artifact` 本来就有 `retention-days: 1`。上游 `build.yml` 与 `linux.yml` 的中间制品上传步骤原先没有该字段，会落到 GitHub 默认的 90 天。已由 https://github.com/moosetk/sing-box/pull/3 用 merge commit [`fd89c8b8fd4676989fc5b1e4e02516ff88d83be7`](https://github.com/moosetk/sing-box/commit/fd89c8b8fd4676989fc5b1e4e02516ff88d83be7) 合入 `testing`（含 `build.yml` 里名为 “Upload release artifact” 的 CI 制品，它只是用来组装包的 Actions artifact，不是 GitHub Release 资产）。不要改仓库级日志保留期（正式发版日志应继续保留），也不要动 `v1.15.0-alpha.16` 的 GitHub Release 资产。

此 fork 只发 SFA（`armeabi-v7a`、`arm64-v8a`）和 SFI（`iphoneos-arm64` 越狱 deb）。官方 `Build` 工作流此前会在每次推送到 `testing` / `stable` / `unstable` 时自动跑全量矩阵，堆出用不到的 Linux / Windows / macOS 二进制、各 ABI libbox、桌面客户端等中间制品。`Build Linux Packages` 与 `Publish Docker Images` 会在发版时自动跑。已改为仅保留 `workflow_dispatch`（需要时仍可手动触发全量矩阵），PR 开向 `testing`，**先不要合并**。

文档 PR #2 合并后触发的官方 Build run `47456138292` 留下的 16 个 90 天制品（`binary-*` / `libbox-*`）已删除。SFA / SFI 的 1 天制品与 `v1.15.0-alpha.16` 的 GitHub Release 资产未动。

## 进行中

关闭官方 `Build` / Linux 包 / Docker 镜像的自动触发（未合并）。已发布的 `v1.15.0-alpha.16` 不要重打同一 tag。

## 不要做

不要 squash / rebase 已合并的历史。不要改官方 SFA / SFI 包名。不要删除或缩短正式 GitHub Release 资产的保留期。不要使用用户的 Mac 或 CloudAgent 来编 iOS。
