# ZeroTier 端点示例

本 fork 需要使用 `-tags with_zerotier` 编译的 sing-box。把示例里的
`0123456789abcdef` 和 `10.144.0.0/16` 换成你的 ZeroTier 网络 ID 和已分配的
IPv4 网段（可在 ZeroTier Central 中查看）。

## 编译

在仓库根目录，使用官方默认标签并加上 `with_zerotier`
（不要把 `with_zerotier` 写进 `release/DEFAULT_BUILD_TAGS_*`，除非你打算让
官方默认构建也打开该功能）：

```sh
go build -tags "with_zerotier,$(tr '\n' ',' < release/DEFAULT_BUILD_TAGS_OTHERS | sed 's/,$//')" \
  -ldflags "-checklinkname=0" -o sing-box ./cmd/sing-box
```

## SOCKS 入站（经该端点转发 TCP/UDP）

1. 复制 [zerotier-socks.json](zerotier-socks.json)，修改 `network_id` 和 `ip_cidr`。
2. 生成 ZeroTier 身份，并把完整的一行秘密身份写进端点的 `identity_secret`（推荐，让身份随配置保存）。步骤见 [把 `identity_secret` 写入配置（推荐）](../configuration/endpoint/zerotier.zh.md#把-identity_secret-写入配置推荐)。示例 JSON 使用的是占位符，请把 `<paste the one-line contents of identity.secret here>` 替换成你自己的 `identity.secret` 整行内容。
3. 运行：

```sh
./sing-box run -c docs/examples/zerotier-socks.json
```

4. 在日志中查找 `using ZeroTier identity …`。若网络需要授权，在 ZeroTier Central（或你的控制器）中批准该身份地址。等待 Info 日志列出已分配地址和路由表。默认 `listen_port`/`secondary_port` 为 `0`（临时 UDP 端口），**不是**官方 ZeroTier One 的 `9993`。出站仍会访问根服务器/对等节点的 UDP 9993（以及 TCP 回退用的 TCP 443）。只开放主机入站 `9993` 对不上默认监听端口。
5. 在同一 ZeroTier 网络中的另一台设备上运行可访问的 HTTP 服务（例如 `10.144.0.2:80`），然后在本机测试：

```sh
curl --socks5 127.0.0.1:1080 http://10.144.0.2/
```

匹配 `10.144.0.0/16` 的流量会经 `zt-ep` 端点送出，其它目的地走 `direct`。

入站：若同一 ZeroTier 网络中的其它成员连接到本节点的虚拟 IP，用户态协议栈会把连接交给 sing-box 做入站路由。若只有 SOCKS 入站，这些连接默认不会被转发，除非你再添加匹配的入站/路由规则（例如 `direct` 入站或 tun）。第一次连通性测试建议用上面的 SOCKS 出站路径，或下面的 tun 示例。

## TUN 入站（含 ping）

[zerotier-tun.json](zerotier-tun.json) 增加 tun 入站，让操作系统把流量（包括 ICMP ping）送进 sing-box，再按 ZeroTier 网段分流到 `zt-ep`。这通常需要 root 或相应权限，并且会修改系统路由（`auto_route`）。与 SOCKS 示例一样，请把 `identity_secret` 占位符换成你的 `identity.secret` 整行内容，并修改 `network_id` 和 `ip_cidr`。

```sh
sudo ./sing-box run -c docs/examples/zerotier-tun.json
ping 10.144.0.2
```

也可以在端点上设置 `"system_interface": true`，由 ZeroTier 创建系统 L3 TUN。该模式下，入站连接由内核（而不是 sing-box）接收。

## 把身份写进配置以实现持久化

建议把 `identity_secret` 写进配置（尤其是在 SFA / SFI 上）。sing-box **没有** 生成身份的子命令。可以用：

```sh
zerotier-idtool generate identity.secret identity.public
```

然后把 `identity.secret` 的一整行粘贴到 `identity_secret`；或者先把 `identity_secret` 留空启动一次，再把 `state_directory/identity.secret`（默认是工作目录下的 `zerotier/identity.secret`）拷进配置并重新启动。

秘密形式为 `address:0:<public_hex>:<private_hex>`（4 段）。公钥形式只有 3 段，会被拒绝。把该值当作秘密：不要分享，也不要提交到公开仓库。写入配置后，之后每次启动都会使用同一身份。若网络需要授权，请在 ZeroTier Central 中批准第一段地址（日志中也会出现 `using ZeroTier identity …`）。

`state_directory` 仍会保存 `identity.secret`、`identity.public` 及其它节点状态（目录权限 `0700`）。多个端点不可共用同一 `state_directory`。配置了 `identity_secret` 后，发生身份冲突时不会自动轮转该身份。

SFA 的默认工作目录是 `getExternalFilesDir(null)`，通常为 `/storage/emulated/0/Android/data/io.nekohasekai.sfa/files/`，因此默认身份文件是 `.../files/zerotier/identity.secret`。SFI 的工作目录是 App Group 下的 `Library/Caches/Working/`，因此默认文件在 `.../Library/Caches/Working/zerotier/`。iOS 可能清理 Caches，所以更推荐把 `identity_secret` 写进配置，以保持同一身份。

英文版见 [zerotier.md](zerotier.md)。
