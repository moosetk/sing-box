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
2. Run:

```sh
./sing-box run -c docs/examples/zerotier-socks.json
```

3. Watch the log for the ZeroTier identity. If the network requires authorization,
   approve that identity in ZeroTier Central (or your controller). Wait for
   Info lines that list assigned addresses and the route table.
4. On another device already on the same ZeroTier network, run a reachable HTTP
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
capability, and will change system routes (`auto_route`).

```sh
sudo ./sing-box run -c docs/examples/zerotier-tun.json
ping 10.144.0.2
```

Alternatively, set `"system_interface": true` on the endpoint to create a
system L3 TUN owned by ZeroTier. In that mode, the kernel (not sing-box)
receives inbound connections on the ZeroTier addresses.

Identity and node state are stored in `state_directory` (default `zerotier`
under the working directory). Keep that directory private (`0700`).
