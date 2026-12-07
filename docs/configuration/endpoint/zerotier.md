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

**Recommended:** put this value in the profile so the identity persists with the config (especially on SFA and SFI). See [Generate and persist `identity_secret`](#generate-and-persist-identity_secret) for how to generate the key, edit the config, and how persistence works.

If empty, an identity is loaded from `state_directory` or generated on first start and persisted there.

A configured identity is not rotated after an identity collision.

#### state_directory

The directory where the ZeroTier identity and node state are stored (`identity.secret`, `identity.public`, and other node state).

`zerotier` is used by default (resolved under the sing-box working directory, or an absolute / environment-expanded path such as `$HOME/.sing-box/zerotier`).

The directory is created with permission `0700`. Multiple ZeroTier endpoints must not share the same directory.
#### moons

ZeroTier moons (orbits) to join. Each item requires:

- `world`: moon world ID
- `seed`: moon seed address (ZeroTier address of a moon root / seed)

**Self-hosted controllers / Moons:** there is no separate `controller` URL field.
The network controller identity is derived from `network_id` (`network_id >> 24`).
`Join` contacts that controller over VL1 via planet/moon roots (WHOIS). With the
default Earth planet and **no** `moons` / `planet`, the node only talks to public
ZeroTier roots — fine for ZeroTier Central, but a private controller on your own
Moon (for example on XX-Studio) will never see the member. Configure `moons`
(and/or a private `planet` file) the same way official ZeroTier One does on that
host. Opening inbound UDP `9993` alone does not register the node on a private
controller.

#### planet

Path to a private planet file. The built-in Earth planet is used by default.

Use a custom planet when your deployment replaces public roots entirely. Prefer
`moons` when you only need to orbit an extra Moon alongside Earth.

This fork vendors a current official Earth `default_planet.bin` (roots
`cafe80ed74`, `778cde7190`, `cafefd6717`, `cafe04eba9`) and fans WHOIS out to
every live root. That matters for self-hosted controllers that can reach only a
subset of Earth roots: if the leaf’s preferred root is one the controller never
contacts (for example `778cde7190` / `103.195.103.66` while the controller only
sees the `cafe*` planets), the member never appears on the controller even though
the leaf log shows `is online via …` and `waiting for controller configuration`.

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

Primary physical UDP listen port. `0` lets the engine choose an ephemeral port.

This is **not** official ZeroTier One’s default `9993` unless you set it here.
Outbound traffic still contacts roots/peers on **UDP 9993** (and other peer ports);
TCP fallback (default `auto`) may also dial the public relay on **TCP 443**.
Opening only host inbound `9993` does nothing for the default ephemeral listen ports.

#### secondary_port

Secondary physical UDP port. `0` lets the engine manage it (including rotation).
Same notes as `listen_port`: set an explicit value only when you need a stable
inbound UDP port for firewall / NAT rules.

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

## Generate and persist `identity_secret`

Put the full one-line secret identity into the endpoint's `identity_secret` so the identity lives in the profile. This is the recommended way to keep the same identity on later starts, especially on SFA and SFI.

### Format

`identity_secret` must be the official ZeroTier colon-delimited secret form:

`address:0:<public_hex>:<private_hex>`

That is four fields. The public form has three fields (`address:0:<public_hex>`). If you paste the public form, sing-box rejects it because the private key is missing.

Treat the value as a secret: do not share it, and do not commit it to a public repository.

sing-box has **no** subcommand to generate an identity. Use one of the two methods below.

### Method 1: official ZeroTier One `zerotier-idtool`

If official ZeroTier One / `zerotier-idtool` is installed:

```sh
zerotier-idtool generate identity.secret identity.public
```

Then paste the one-line contents of `identity.secret` into `identity_secret`.

### Method 2: let sing-box generate it once, then copy it into the config

Leave `identity_secret` empty (or omit the field) and start sing-box once. It loads an identity from `state_directory`, or generates one on first start and writes it there. The default directory name is `zerotier` under the working directory. The secret file is `state_directory/identity.secret` (`identity.public` and other node state are also stored; the directory is created with permission `0700`).

Copy that one-line file into the profile's `identity_secret`, then restart.

### How to edit the config

Add or replace the `identity_secret` field on the zerotier endpoint in the profile JSON (the CLI `-c` file, or the SFA / SFI profile JSON). The value below is a labeled placeholder, not a real secret:

```json
{
  "type": "zerotier",
  "tag": "zt-ep",
  "network_id": "0123456789abcdef",
  "identity_secret": "<paste the one-line contents of identity.secret here>"
}
```

After it is in the profile, later starts use the same identity. The log line `using ZeroTier identity …` prints the identity address (the first field of the secret). If the network requires authorization, approve that address in ZeroTier Central (or your controller).

### Persistence

- `state_directory` still holds `identity.secret`, `identity.public`, and other node state (created `0700`). Multiple ZeroTier endpoints must not share a `state_directory`.
- A configured `identity_secret` is not auto-rotated on identity collision.
- SFA's default working path is `getExternalFilesDir(null)`, typically `/storage/emulated/0/Android/data/io.nekohasekai.sfa/files/`, so the default file is `.../files/zerotier/identity.secret`.
- SFI's working path is the App Group `Library/Caches/Working/`, so the default file is under `.../Library/Caches/Working/zerotier/`. iOS may purge Caches, which is why putting `identity_secret` in the profile is the recommended way to keep the same identity.

## Example and test instructions

See the copy-paste configs and CLI steps in the repository:

- [`docs/examples/zerotier.md`](../../examples/zerotier.md)
- [`docs/examples/zerotier.zh.md`](../../examples/zerotier.zh.md)
- [`docs/examples/zerotier-socks.json`](../../examples/zerotier-socks.json)
- [`docs/examples/zerotier-tun.json`](../../examples/zerotier-tun.json)

Build with `-tags with_zerotier`, replace the sample `network_id` and `10.144.0.0/16` with your ZeroTier network, put `identity_secret` in the profile as described above, start `sing-box run -c ...`, authorize the printed identity if the controller requires it, then:

```sh
curl --socks5 127.0.0.1:1080 http://10.144.0.2/
```

Or, with the tun example (typically requires root):

```sh
ping 10.144.0.2
```
