---
icon: material/new-box
---

!!! warning

    ZeroTier endpoint support is included in this fork and requires rebuilding sing-box with `-tags with_zerotier`.
    The protocol engine is [zerotier-go](https://github.com/MetaCubeX/zerotier-go) (MPL-2.0), used from a GPL-3.0 sing-box tree.

### Structure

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

  ... // Dial Fields
}
```

### Fields

#### network_id

Required. The 16-digit hexadecimal ZeroTier network ID.

#### identity_secret

The full secret identity, in the same format as official ZeroTier `identity.secret`.

If empty, an identity is loaded from `state_directory` or generated on first start and persisted there.

A configured identity is not rotated after an identity collision.

#### state_directory

The directory where the ZeroTier identity and node state are stored.

`zerotier` is used by default (resolved under the sing-box working directory, or an absolute / environment-expanded path such as `$HOME/.sing-box/zerotier`).

The directory is created with permission `0700`. Multiple ZeroTier endpoints must not share the same directory.

#### moons

ZeroTier moons (orbits) to join. Each item requires:

- `world`: moon world ID
- `seed`: moon seed address

#### planet

Path to a private planet file. The built-in Earth planet is used by default.

#### system_interface

Create a system L3 TUN interface so the operating system and other processes can use the ZeroTier addresses and routes.

This is not the TAP interface used by official ZeroTier One. Layer-2 ARP/NDP stays inside the userspace engine; the system device is a layer-3 TUN.

When enabled, inbound connections are received by the kernel and are not routed through sing-box by default.

#### system_interface_name

Custom TUN interface name. By default, `zerotier` (or `utun` on macOS) will be used.

#### system_interface_mtu

Override the system TUN MTU. By default, the effective virtual-network MTU is used.

#### accept_routes

Accept extra managed routes from the network controller, including default routes.

When disabled (default), only on-link reachability of assigned prefixes is used, so members in the same assigned subnet can still communicate.

#### mtu

Upper bound for the virtual-network MTU.

By default, the controller MTU is used (or `2800` if unset), clamped to `1280-10000`.

#### physical_mtu

Physical UDP payload MTU. Defaults to `1432`. Allowed range: `510-10324`.

#### listen_port

Primary physical UDP listen port. `0` lets the engine choose a port.

#### secondary_port

Secondary physical UDP port. `0` lets the engine manage it.

#### tcp_fallback_mode

TCP relay fallback mode: `auto` (default), `force`, or `disable`.

#### tcp_fallback_relay

TCP fallback relay address. The engine default public relay is used when empty.

#### udp_timeout

UDP NAT expiration time for the userspace stack.

`5m` will be used by default.

#### low_bandwidth

Enable the engine's low-bandwidth mode.

#### encrypted_hello

Enable encrypted ZeroTier hello messages.

Dial fields such as `detour` and `bind_interface` apply only to physical ZeroTier traffic (planet/peer UDP and TCP fallback), not to virtual-network `DialContext`.

## Example and test instructions

See the copy-paste configs and CLI steps in the repository:

- [`docs/examples/zerotier.md`](../../examples/zerotier.md)
- [`docs/examples/zerotier-socks.json`](../../examples/zerotier-socks.json)
- [`docs/examples/zerotier-tun.json`](../../examples/zerotier-tun.json)

Build with `-tags with_zerotier`, replace the sample `network_id` and `10.144.0.0/16` with your ZeroTier network, start `sing-box run -c ...`, authorize the printed identity if the controller requires it, then:

```sh
curl --socks5 127.0.0.1:1080 http://10.144.0.2/
```

Or, with the tun example (typically requires root):

```sh
ping 10.144.0.2
```
