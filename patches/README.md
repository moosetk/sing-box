# Fork patch set (ZeroTier + CI/docs)

These patches capture the durable fork-only delta versus `SagerNet/sing-box`
`testing`. They are regenerated after each successful upstream sync so the next
sync can re-apply them if a merge drops or conflicts on ZeroTier / fork CI.

## Contents

| Patch | Covers |
| --- | --- |
| `0001-zerotier-endpoint.patch` | `protocol/zerotier`, `option/zerotier.go`, `include/zerotier*.go` |
| `0002-zerotier-docs-and-registration.patch` | Type registration + the two ZeroTier endpoint doc pages (`docs/content/docs/configuration/endpoint/zerotier.mdx`, `docs/content/translations/configuration/endpoint/zerotier.zh-Hans.mdx`) |
| `0003-zerotier-build-tags-and-modules.patch` | `with_zerotier` in `experimental/libbox/ffi.json` `build.tags`; zerotier-go / lz4 in go.mod/sum + test modules |
| `0004-fork-ci-sfa-sfi-and-manual-official-builds.patch` | SFA/SFI/Linux-ZT workflows (sing-ffi mechanism); keep official Build/Linux/Docker and Update packages `workflow_dispatch`-only; Apple jobs use `moosetk-xcode-27` |
| `0005-agents-and-handoff.patch` | `AGENTS.md`, `HANDOFF.md` (force-tracked; upstream gitignores `AGENTS.md`) |
| `0006-linux-zerotier-binaries-workflow.patch` | Narrow `linux-amd64` / `linux-arm64` archive workflow |

`with_zerotier` must **not** be added to `release/DEFAULT_BUILD_TAGS_*`.
Libbox / SFA / SFI / the narrow Linux job pass it explicitly.

Since the 2026-12-13 upstream sync: libbox build tags live in
`experimental/libbox/ffi.json` (`cmd/internal/build_libbox` is gone); docs are
Fumadocs (`.mdx` under `docs/content/`); `docs/schema.json` is generated from
the code registry, so the ZeroTier option is picked up automatically and is no
longer patched by hand. Client libbox builds use **sing-ffi**
(`make lib_android` / `make lib_apple`); the fork client branches must carry
the matching sing-ffi migration before `sfa-zerotier.yml` /
`sfi-zerotier-deb.yml` can build (see `HANDOFF.md`).

Since the 2026-12-17 upstream `4047513ce` sync: upstream moved its
documentation out of `testing` ("Move documentation to
sing-box.sagernet.org"), leaving only `docs/schema.json` under `docs/`.
Xiang Xiang decided to keep **only** the two ZeroTier doc pages at their old
paths and let the rest of the upstream docs removal stand. `0002` therefore no
longer patches the endpoint index tables or build-from-source pages. Also in
that sync, `protocol/zerotier/bridge.go` was adapted to the sing-tun rename
`UpdateRouteOptions` -> `UpdateOptions` (included in `0001`).

Since the 2026-12-22 upstream `3a4e9abdc` sync: upstream migrated WireGuard /
Tailscale into `sing-wireguard` / `sing-tailscale` and made outbound detours
parameterized (`option.DialerOptions.Detour` is now `option.OutboundReference`).
Fork adaptations included in `0001`: `bridge.go` uses
`MemoryTun.WriteBuffers([]*buf.Buffer{buf.As(packet)})` (the old
`WritePackets` is gone from sing-tun); `transport.go` finds the UDP listener
control through a local `UDPListenerControl() control.Func` interface
(upstream removed `common/dialer`'s `UDPListener`); `endpoint.go` stores
`options.Detour.Tag`. `0003` was redone by hand because the upstream dependency
migration rewrote `go.mod` / `test/go.mod`; re-run `go mod tidy` in both
modules and keep the zerotier-go `replace`.

Since the 2026-12-23 upstream `ec013e24c` sync: upstream rewrote history again
(previous baseline `3a4e9abdc` is no longer an ancestor; the new tip adds the
Tailcat DERP dial-field fix and the VPN endpoint / DERP server option
unification, which do not touch the ZeroTier dependency surface). All six
patches applied cleanly with `--3way` on the new tip (0003 included, no manual
work this time) and no fork code adaptation was needed. Patches were
regenerated against `ec013e24c` and verified to re-apply cleanly onto a clean
`upstream/testing` checkout, reproducing the same tree.

Since the 2026-12-24 upstream `e4bce0704` sync: upstream is a direct
descendant of `ec013e24c` (no history rewrite), so `testing` was merged with
`git merge --no-ff upstream/testing` and no patch replay was needed. Upstream
added `.github/workflows/update-packages.yml` (triggered on `release: published`
and `workflow_dispatch`, publishes to `SagerNet/sing-box-packages`) and made the
`build.yml` release job dispatch it automatically. The fork keeps both
`workflow_dispatch`-only: `update-packages.yml` drops the `release: published`
trigger and `build.yml` drops the auto-dispatch line. `0004` now also covers
`.github/workflows/update-packages.yml`; include it when regenerating:

```bash
git diff upstream/testing -- .github/workflows/build.yml \
  .github/workflows/docker.yml \
  .github/workflows/update-packages.yml \
  .github/workflows/sfa-zerotier.yml .github/workflows/sfi-zerotier-deb.yml \
  .github/workflows/test.yml \
  > patches/0004-fork-ci-sfa-sfi-and-manual-official-builds.patch
```

Since the 2026-12-25 upstream `744473e946` sync: upstream rewrote history again
(removing `.github/workflows/linux.yml`) and added NetBird endpoint and DNS
support. Replayed `patches/` onto `744473e946`, keeping both NetBird and
ZeroTier in `include/registry.go` and `experimental/libbox/ffi.json`, and
dropped `.github/workflows/linux.yml` from `0004`.

Since 2026-12-27: Apple / macOS / iOS compile and test jobs use the custom
runner label `moosetk-xcode-27` instead of GitHub-hosted `xcode-27`,
`macos-latest`, `macos-15`, or `macos-26`. `0004` now also covers
`.github/workflows/test.yml`. When regenerating `0004`, include `test.yml` as
shown above so a later patch replay keeps the custom Apple runner label.

Since the 2026-12-28 upstream `364ff31cc` sync: upstream rewrote history again
(`744473e946` is no longer an ancestor; a direct merge gave 150 conflicts).
All six patches applied cleanly with `--3way` on the new tip and no fork code
adaptation was needed; patches were regenerated against `364ff31cc`.

Since the 2026-12-29 upstream `1914b7044` sync: upstream rewrote history again
(`364ff31cc` is no longer an ancestor; a direct merge gave 54 conflicts).
All six patches applied cleanly with `--3way` on the new tip and no fork code
adaptation was needed; patches were regenerated against `1914b7044`.

Since 2026-12-29: `sfi-zerotier-deb.yml` no longer runs `sudo xcode-select` and
uses the Xcode already selected on `moosetk-xcode-27`. It also accepts an
optional `version` input to pin the Libbox version. Both are part of `0004`.
No job on the self-hosted `moosetk-xcode-27` runner may use `sudo`; keep the
fork's `sudo` skips when replaying or regenerating patches. Linux and
GitHub-hosted runners keep their `sudo` calls.

## Weekday sync procedure

A Grok Bot routine named **「sing-box 上游同步与正式发版」** runs on weekdays
around 11:00 Asia/Shanghai. Manual / agent sync should follow the same steps:

1. `git fetch upstream testing` and `git fetch origin testing`.
2. Branch from `origin/testing`, then `git merge --no-ff upstream/testing`.
3. If the merge is clean (or conflicts are limited to the ZeroTier / fork CI
   surfaces and resolve by keeping fork pieces + upstream dependency bumps):
   - ensure `with_zerotier` remains in `experimental/libbox/ffi.json`
     `build.tags` (libbox shared tags);
   - ensure `TypeZeroTier` remains in `constant/proxy.go`;
   - ensure `github.com/metacubex/zerotier-go` remains in `go.mod` (`go mod tidy`)
     together with `replace github.com/metacubex/zerotier-go => ./third_party/zerotier-go`
     and the `third_party/zerotier-go` tree;
   - keep official Build / Linux / Docker on `workflow_dispatch` only.
4. If the merge is messy or ZeroTier files were dropped, abort and apply this
   series on top of a clean `upstream/testing` checkout instead:
   ```bash
   git checkout -B sync/reapply upstream/testing
   git apply --3way patches/0001-*.patch patches/0002-*.patch \
     patches/0003-*.patch patches/0004-*.patch patches/0005-*.patch \
     patches/0006-*.patch
   # third_party/zerotier-go is NOT in the patch series (too large);
   # restore it from the fork's previous testing tip:
   git checkout origin/testing -- third_party/zerotier-go
   git add -f AGENTS.md HANDOFF.md
   ```
5. When clean: open a PR into `testing` and merge with a **merge commit**
   (`gh pr merge --merge --match-head-commit …`). Never squash or rebase.
6. Release **only when upstream has published a release**, and use **exactly the
   same version** as upstream (no `.1` / `.2` suffix). Sync and release are
   separate: a clean sync may land on `testing` with no tag/release. If the
   upstream version tag already exists on this fork, or upstream has not
   released yet: sync only; do not tag, do not create/overwrite a Release, and
   do not move existing tags.
7. When releasing: official assets only — signed SFA `armeabi-v7a` +
   `arm64-v8a`, SFI `iphoneos-arm64` deb, `sing-box-$VERSION-linux-amd64.tar.gz`,
   `sing-box-$VERSION-linux-arm64.tar.gz`, plus `SHA256SUMS`. Re-run
   `sfa-zerotier.yml`, `sfi-zerotier-deb.yml`, and
   `linux-zerotier-binaries.yml` on the release tip; verify
   `assigned addresses:` / `route table:` before publishing.
   If Xiang Xiang asks for a **Linux-only** package, run only
   `linux-zerotier-binaries.yml`. Do not run the SFA/SFI workflows, and do not
   move existing tags (`v1.15.0-alpha.16` / `.16.1` / `.17` / `.17.1` / `.17.2`
   / `.17.3` / `.18`).
8. If there are conflicts that cannot be cleanly resolved, or Lint/Test fail in
   a way that cannot be fixed: **stop**, do not merge or release, and report the
   conflict paths.

## Regenerating this series

After a successful sync commit on `testing`:

```bash
git fetch upstream testing
# Prefer diff vs upstream/testing tip for apply-on-clean-upstream patches:
git diff upstream/testing -- protocol/zerotier option/zerotier.go \
  include/zerotier.go include/zerotier_stub.go \
  > patches/0001-zerotier-endpoint.patch
git diff upstream/testing -- constant/proxy.go include/registry.go \
  docs/content/docs/configuration/endpoint/zerotier.mdx \
  docs/content/translations/configuration/endpoint/zerotier.zh-Hans.mdx \
  > patches/0002-zerotier-docs-and-registration.patch
git diff upstream/testing -- experimental/libbox/ffi.json \
  go.mod go.sum test/go.mod test/go.sum \
  > patches/0003-zerotier-build-tags-and-modules.patch
git diff upstream/testing -- .github/workflows/build.yml \
  .github/workflows/docker.yml \
  .github/workflows/update-packages.yml \
  .github/workflows/sfa-zerotier.yml .github/workflows/sfi-zerotier-deb.yml \
  .github/workflows/test.yml \
  > patches/0004-fork-ci-sfa-sfi-and-manual-official-builds.patch
git diff upstream/testing -- AGENTS.md HANDOFF.md \
  > patches/0005-agents-and-handoff.patch
git diff upstream/testing -- .github/workflows/linux-zerotier-binaries.yml \
  > patches/0006-linux-zerotier-binaries-workflow.patch
git add patches/*.patch
```

`third_party/zerotier-go` stays out of the patch series; restore it with
`git checkout origin/testing -- third_party/zerotier-go` (step 4 above).
Keep patch numbering stable; replace file bodies in place.

## Vendored zerotier-go

`third_party/zerotier-go` plus `replace github.com/metacubex/zerotier-go => ./third_party/zerotier-go`
carries Earth planet + WHOIS fan-out fixes (see `third_party/zerotier-go/FORK.md`).
Keep the tree and the replace line when re-applying patches or running `go mod tidy`.
As of 2026-12-07 those changes are in `v1.15.0-alpha.17.2` but have **not** made the
ASB Linux leaf visible on the self-hosted controller; see `HANDOFF.md`.

