# ZeroTier endpoint example

This fork needs a sing-box binary built with `-tags with_zerotier`. Replace
`0123456789abcdef` and `10.144.0.0/16` with your ZeroTier network ID and
managed IPv4 prefix (check ZeroTier Central if you are unsure).

## Build

From the repository root, using the official default tags plus `with_zerotier`
(do not add `with_zerotier` to `release/DEFAULT_BUILD_TAGS_*` unless you intend
to turn it on for every official default build):

```sh
go build -tags "with_zerotier,$(tr '\n' ',' < release/DEFAULT_BUILD_TAGS_OTHERS | sed 's/,$//')" \
  -ldflags "-checklinkname=0" -o sing-box ./cmd/sing-box
```

## SOCKS inbound (TCP/UDP via the endpoint)

1. Copy [zerotier-socks.json](zerotier-socks.json) and edit `network_id` and `ip_cidr`.
2. Generate a ZeroTier identity and put the full one-line secret into the
   endpoint's `identity_secret` (recommended so the identity lives in the
   profile). See [Generate and persist `identity_secret`](../configuration/endpoint/zerotier.md#generate-and-persist-identity_secret).
   The example JSON uses a labeled placeholder; replace
   `<paste the one-line contents of identity.secret here>` with your one-line
   `identity.secret`.
3. Run:

```sh
./sing-box run -c docs/examples/zerotier-socks.json
```

4. Watch the log for `using ZeroTier identity …`. If the network requires
   authorization, approve that identity address in ZeroTier Central (or your
   controller). Wait for Info lines that list assigned addresses and the route
   table. Default `listen_port`/`secondary_port` are `0` (ephemeral UDP), **not**
   official ZeroTier One `9993`. Outbound still uses UDP 9993 to roots/peers
   (and TCP 443 for TCP fallback). Opening only inbound host `9993` does not
   match the default listen sockets.
5. On another device already on the same ZeroTier network, run a reachable HTTP
   service (for example at `10.144.0.2:80`). Then test from this machine:

```sh
curl --socks5 127.0.0.1:1080 http://10.144.0.2/
```

Traffic matching `10.144.0.0/16` is sent out through the `zt-ep` endpoint.
Other destinations use `direct`.

Inbound: if another ZeroTier member connects to this node's virtual IP, the
userspace stack hands the connection to sing-box for inbound routing. With only
a SOCKS inbound, those connections are not forwarded unless you add matching
inbound/route rules (for example a `direct` inbound or a tun). For a first
connectivity test, use the SOCKS outbound path above, or the tun example below.

## TUN inbound (including ping)

[zerotier-tun.json](zerotier-tun.json) adds a tun inbound so the OS can send
traffic (including ICMP ping) into sing-box, which then splits ZeroTier
prefixes to `zt-ep`. This typically requires root or the appropriate
capability, and will change system routes (`auto_route`). Replace the
`identity_secret` placeholder with your one-line `identity.secret`, and edit
`network_id` and `ip_cidr`, as in the SOCKS example.

```sh
sudo ./sing-box run -c docs/examples/zerotier-tun.json
ping 10.144.0.2
```

Alternatively, set `"system_interface": true` on the endpoint to create a
system L3 TUN owned by ZeroTier. In that mode, the kernel (not sing-box)
receives inbound connections on the ZeroTier addresses.

## Persist the identity in the profile

Putting `identity_secret` in the profile is recommended (especially on SFA and
SFI). There is no `sing-box` subcommand to generate an identity. Either:

```sh
zerotier-idtool generate identity.secret identity.public
```

and paste the one-line contents of `identity.secret` into `identity_secret`, or
start once with `identity_secret` empty, then copy `state_directory/identity.secret`
(default `zerotier/identity.secret` under the working directory) into the config
and restart.

The secret form is `address:0:<public_hex>:<private_hex>` (four fields). The
public form has three fields and will be rejected. Treat the value as a secret:
do not share it or commit it to a public repo. After it is in the profile, later
starts use the same identity. Authorize the first field (also logged as
`using ZeroTier identity …`) in ZeroTier Central if the network requires it.

`state_directory` still holds `identity.secret`, `identity.public`, and other
node state (created `0700`). Multiple endpoints must not share a
`state_directory`. A configured `identity_secret` is not auto-rotated on
identity collision.

On SFA the default working path is `getExternalFilesDir(null)`, typically
`/storage/emulated/0/Android/data/io.nekohasekai.sfa/files/`, so the default
file is `.../files/zerotier/identity.secret`. On SFI the working path is the
App Group `Library/Caches/Working/`, so the default file is under
`.../Library/Caches/Working/zerotier/`. iOS may purge Caches, which is why
putting `identity_secret` in the profile is the recommended way to keep the
same identity.

A Chinese version of these steps is in [zerotier.zh.md](zerotier.zh.md).
