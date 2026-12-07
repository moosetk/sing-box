---
icon: material/new-box
---

!!! warning

    ZeroTier 端点支持包含在本 fork 中，需要使用 `-tags with_zerotier` 重新编译 sing-box。
    协议引擎为 [zerotier-go](https://github.com/MetaCubeX/zerotier-go)（MPL-2.0），在 GPL-3.0 的 sing-box 源码树中使用。

### 结构

```json
{
  "type": "zerotier",
  "tag": "zt-ep",
  "network_id": "0123456789abcdef",
  "identity_secret": "",
  "state_directory": "",
  "moons": [
    {
      "world": "",
      "seed": ""
    }
  ],
  "planet": "",
  "system_interface": false,
  "system_interface_name": "",
  "system_interface_mtu": 0,
  "accept_routes": false,
  "mtu": 0,
  "physical_mtu": 0,
  "listen_port": 0,
  "secondary_port": 0,
  "tcp_fallback_mode": "auto",
  "tcp_fallback_relay": "",
  "udp_timeout": "5m",
  "low_bandwidth": false,
  "encrypted_hello": false,

  ... // 拨号字段
}
```

### 字段

#### network_id

必填。16 位十六进制 ZeroTier 网络 ID。

#### identity_secret

完整的秘密身份，格式与官方 ZeroTier 的 `identity.secret` 相同。

**建议**把该值写进配置，让身份随配置一起保存（尤其是在 SFA / SFI 上）。生成密钥、修改配置与持久化步骤见 [把 `identity_secret` 写入配置（推荐）](#把-identity_secret-写入配置推荐)。

若为空，将从 `state_directory` 加载身份；若不存在，则在首次启动时生成并写入该目录。

配置了该字段后，发生身份冲突时不会轮转身份。

#### state_directory

用于保存 ZeroTier 身份与节点状态的目录（包括 `identity.secret`、`identity.public` 及其它节点状态）。

默认值为 `zerotier`（相对于 sing-box 工作目录解析，也可使用绝对路径或环境变量，例如 `$HOME/.sing-box/zerotier`）。

该目录会以 `0700` 权限创建。多个 ZeroTier 端点不可共用同一目录。
#### moons

要加入的 ZeroTier Moon（Orbit）。每项需要：

- `world`：Moon 的 world ID
- `seed`：Moon 的 seed / root 的 ZeroTier 地址

**自建控制器 / Moon：** 没有单独的 `controller` URL 字段。控制器身份由
`network_id` 推导（`network_id >> 24`）。`Join` 通过 planet/moon 根节点做
WHOIS，再向该控制器要配置。默认只用 Earth planet、又不配 `moons`/`planet` 时，
节点只联系公共 ZeroTier 根——适合 ZeroTier Central；你自己 Moon 上的私有控制器
（例如跑在 XX-Studio 上的）看不到这个成员。请像官方 ZeroTier One 一样配置 `moons`
（和/或私有 `planet`）。只开放入站 UDP `9993` 不会让节点出现在私有控制器上。

#### planet

私有 planet 文件路径。默认使用库内置的 Earth planet。

若部署完全替换公共根，使用自定义 planet；若只是在 Earth 之外再 orbit 一个
Moon，优先用 `moons`。

本 fork 内置了较新的官方 Earth `default_planet.bin`（根
`cafe80ed74`、`778cde7190`、`cafefd6717`、`cafe04eba9`），并把 WHOIS 扇出到所有
当前可达的根。这对「只能连上部分 Earth 根」的自建控制器很重要：若 leaf 的首选根
是控制器根本联系不到的那一个（例如 leaf 只 online 在 `778cde7190` /
`103.195.103.66`，而控制器 `listpeers` 里只有 `cafe*`），即使日志有
`is online via …` 和 `waiting for controller configuration`，成员也不会出现在
控制器上。

#### system_interface

创建系统 L3 TUN 接口，让操作系统和其他进程可以直接使用 ZeroTier 地址与路由。

这不是官方 ZeroTier One 的 TAP 接口。二层 ARP/NDP 仍在用户态引擎内处理，系统设备是三层 TUN。

启用后，入站连接默认由内核接收，不再进入 sing-box 路由。

#### system_interface_name

自定义 TUN 接口名。默认使用 `zerotier`（macOS 上为 `utun`）。

#### system_interface_mtu

覆盖系统 TUN 的 MTU。默认使用虚拟网的有效 MTU。

#### accept_routes

接受控制器下发的额外管理路由（包括默认路由）。

默认关闭：仅使用已分配前缀上的直连可达性，同一分配子网内的成员仍可通信。

#### mtu

虚拟网 MTU 上限。

默认使用控制器 MTU（若未下发则为 `2800`），并钳位到 `1280-10000`。

#### physical_mtu

物理 UDP 载荷 MTU。默认为 `1432`，范围为 `510-10324`。

#### listen_port

物理主 UDP 监听端口。`0` 表示由引擎选择临时端口。

默认**不是**官方 ZeroTier One 的 `9993`，除非你在这里显式设置。
出站仍会访问根服务器/对等节点的 **UDP 9993**（以及其它对等端口）；
TCP 回退（默认 `auto`）还可能连接公共中继的 **TCP 443**。
只在主机防火墙上放行入站 `9993`，对默认临时监听端口没有作用。

#### secondary_port

物理次 UDP 端口。`0` 表示由引擎管理（可轮换）。
与 `listen_port` 相同：只有需要稳定入站 UDP 端口做防火墙 / NAT 规则时才显式设置。

#### tcp_fallback_mode

TCP 中继回退模式：`auto`（默认）、`force` 或 `disable`。

#### tcp_fallback_relay

TCP 回退中继地址。为空时使用引擎默认的公共中继。

#### udp_timeout

用户态协议栈的 UDP NAT 过期时间。

默认值为 `5m`。

#### low_bandwidth

启用引擎的低带宽模式。

#### encrypted_hello

启用加密的 ZeroTier hello 报文。

`detour`、`bind_interface` 等拨号字段只影响 ZeroTier 的物理流量（planet/peer 的 UDP 与 TCP 回退），不影响虚拟网上的 `DialContext`。

## 把 `identity_secret` 写入配置（推荐）

建议把完整的一行秘密身份写进 ZeroTier 端点的 `identity_secret`，让身份随配置一起保存（CLI 的 `-c` 文件，或 SFA / SFI 的配置 JSON）。这样以后每次启动都会使用同一身份，也更适合在 SFA / SFI 上做持久化。

### 密钥格式

`identity_secret` 必须是官方 ZeroTier 的一行、冒号分隔的秘密形式：

`address:0:<public_hex>:<private_hex>`

共 4 段。只有 3 段的是公钥形式（`address:0:<public_hex>`）。如果只粘贴公钥形式，sing-box 会拒绝，因为缺少私钥。

把该值当作秘密：不要分享，也不要提交到公开仓库。

sing-box **没有** 生成身份的子命令，请用下面两种实际可用的方法之一。

### 方法一：用官方 ZeroTier One 的 `zerotier-idtool`

若已安装官方 ZeroTier One / `zerotier-idtool`：

```sh
zerotier-idtool generate identity.secret identity.public
```

然后把 `identity.secret` 的一整行内容粘贴到配置里的 `identity_secret`。

### 方法二：先让 sing-box 生成，再拷进配置

把 `identity_secret` 留空（或不写该字段），启动一次 sing-box。它会从 `state_directory` 加载身份；若不存在，则在首次启动时生成并写入该目录。默认目录名是工作目录下的 `zerotier`，秘密文件为 `state_directory/identity.secret`（同时会写入 `identity.public` 及其它节点状态，目录权限为 `0700`）。

把该文件的一整行拷进配置的 `identity_secret`，然后重新启动。

### 如何修改配置

在配置 JSON 的 zerotier 端点上增加或替换 `identity_secret` 字段。下面的值只是占位符，不是真实密钥：

```json
{
  "type": "zerotier",
  "tag": "zt-ep",
  "network_id": "0123456789abcdef",
  "identity_secret": "<在此粘贴 identity.secret 的整行内容>"
}
```

写入配置后，之后每次启动都会使用同一身份。日志中会出现 `using ZeroTier identity …`，其中的地址就是密钥第一段 `address`。若网络需要授权，请在 ZeroTier Central（或你的控制器）中批准该地址。

### 持久化说明

- 即使配置了 `identity_secret`，`state_directory` 仍会保存 `identity.secret`、`identity.public` 及其它节点状态（目录以 `0700` 创建）。多个 ZeroTier 端点不可共用同一 `state_directory`。
- 配置了 `identity_secret` 后，发生身份冲突时不会自动轮转该身份。
- SFA 的默认工作目录是 `getExternalFilesDir(null)`，通常为 `/storage/emulated/0/Android/data/io.nekohasekai.sfa/files/`，因此默认身份文件是 `.../files/zerotier/identity.secret`。
- SFI 的工作目录是 App Group 下的 `Library/Caches/Working/`，因此默认身份文件在 `.../Library/Caches/Working/zerotier/`。iOS 可能清理 Caches，所以更推荐把 `identity_secret` 写进配置，以保持同一身份。

## 示例与测试说明

仓库中的可复制配置与命令行步骤：

- [`docs/examples/zerotier.md`](../../examples/zerotier.md)
- [`docs/examples/zerotier.zh.md`](../../examples/zerotier.zh.md)
- [`docs/examples/zerotier-socks.json`](../../examples/zerotier-socks.json)
- [`docs/examples/zerotier-tun.json`](../../examples/zerotier-tun.json)

使用 `-tags with_zerotier` 编译，把示例里的 `network_id` 和 `10.144.0.0/16` 换成你的 ZeroTier 网络，并按上文把 `identity_secret` 写进配置，运行 `sing-box run -c ...`，若控制器需要授权，先批准日志中的身份，然后：

```sh
curl --socks5 127.0.0.1:1080 http://10.144.0.2/
```

或使用 tun 示例（通常需要 root）：

```sh
ping 10.144.0.2
```
