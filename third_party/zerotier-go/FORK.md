# Vendored MetaCubeX/zerotier-go (moosetk fork delta)

Pinned from `github.com/metacubex/zerotier-go` @ `13fa6f45da5f` via
`replace` in the sing-box `go.mod`.

Local changes vs upstream pin:

1. `default_planet.bin` — current official Earth topology (timestamp
   `1738848951118`) with roots `cafe80ed74`, `778cde7190`, `cafefd6717`,
   `cafe04eba9`. The upstream pin still shipped a 2022 Earth blob that listed
   obsolete `cafe9efeb9` / `62f865ae71` and lacked two current cafe roots.
2. `requestWhoisLocked` — fan WHOIS to every planet/moon root with a usable
   path, not only `bestRoot`. Needed when a self-hosted controller and a leaf
   share Earth but have disjoint live root sets.
3. `bondedPathsLocked` / `contactNetworkSpecialistsLocked` — when a controller
   or network specialist has no direct path yet, fan `VerbNetworkConfigRequest`
   and relayed specialist `HELLO` to every planet/moon root with a usable path
   (`usableRootPathsLocked`), not only `bestRoot`.

Upstream project is MPL-2.0; see `LICENSE` / `NOTICE`. Prefer returning these
deltas upstream when possible, then drop the replace.
