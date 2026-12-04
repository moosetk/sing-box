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

若为空，将从 `state_directory` 加载身份；若不存在，则在首次启动时生成并写入该目录。

配置了该字段后，发生身份冲突时不会轮转身份。

#### state_directory

用于保存 ZeroTier 身份与节点状态的目录。

默认值为 `zerotier`（相对于 sing-box 工作目录解析，也可使用绝对路径或环境变量，例如 `$HOME/.sing-box/zerotier`）。

该目录会以 `0700` 权限创建。多个 ZeroTier 端点不可共用同一目录。

#### moons

要加入的 ZeroTier Moon（Orbit）。每项需要：

- `world`：Moon 的 world ID
- `seed`：Moon 的 seed 地址

#### planet

私有 planet 文件路径。默认使用库内置的 Earth planet。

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

物理主 UDP 监听端口。`0` 表示由引擎自动选择。

#### secondary_port

物理次 UDP 端口。`0` 表示由引擎自行管理。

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

## 示例与测试说明

仓库中的可复制配置与命令行步骤：

- [`docs/examples/zerotier.md`](../../examples/zerotier.md)
- [`docs/examples/zerotier-socks.json`](../../examples/zerotier-socks.json)
- [`docs/examples/zerotier-tun.json`](../../examples/zerotier-tun.json)

使用 `-tags with_zerotier` 编译，把示例里的 `network_id` 和 `10.144.0.0/16` 换成你的 ZeroTier 网络，运行 `sing-box run -c ...`，若控制器需要授权，先批准日志中的身份，然后：

```sh
curl --socks5 127.0.0.1:1080 http://10.144.0.2/
```

或使用 tun 示例（通常需要 root）：

```sh
ping 10.144.0.2
```
