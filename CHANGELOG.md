# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and [Common Changelog](https://common-changelog.org/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.5.0] - 2026-12-25

### Added

- Agent Naming Service (ANS) management and verification suite (`steamer ans`): `list`, `get`, `register`, `advance`, `check`, `certs` (with optional atomic `identity.pem` export), `enable-dnssec`, `rotate-identity`, `revoke`, `search`, plus credential-free public verification commands `verify-host`, `verify-artifact`, and `verify-manifest` `[steamer-1la]`.
- Header-authenticated and public unauthenticated `GET` request support in `porkbun.Client`, plus full `/ans/*` client methods (`internal/porkbun/ans.go`) `[steamer-1la]`.

### Changed

- Updated `docs/api_reference.md` to Porkbun API v3.149 (173 OpenAPI paths including DNS, DNSSEC, SSL, Agent Naming, Web Hosting, Domain Management, and Email) `[steamer-9fg]`.
- Rewrote `README.md` to lead with capabilities and command examples before implementation details.

## [0.4.0] - 2026-12-25

### Added

- **Performance & UX:** Streamed human-readable `steamer search` results incrementally as each domain completes, paced rate-limit intervals from request start, and deduplicated `--tlds` entries `[steamer-ixy]`.
- **Performance & UX:** Added per-domain DNS record caching, request cancellation, stale-response protection, an `r` refresh keybind, and `tea.WindowSizeMsg` viewport windowing with scroll indicators to the Bubble Tea TUI `[steamer-ixy]`.
- **Performance & UX:** Enabled offline warm-cache hits for `steamer list-tlds --json` without requiring API credentials by streaming cached JSON directly, and switched `printJSON` to stream with `json.NewEncoder` `[steamer-ixy]`.

### Changed

- **Performance:** Streamed HTTP 200 responses directly from a size-capped reader into `json.NewDecoder` in `porkbun.Client`, eliminating double-buffering heap allocations on large API payloads `[steamer-ixy]`.
- Updated `.goreleaser.yml` Homebrew cask post-install hook from `post.install` to `post.install_steps` for GoReleaser v2.20+.

### Security

- Hardened `ssl retrieve` atomic file writes to use `O_CREATE|O_EXCL` crypto-random temporary filenames inside `os.Root` (`0600` initial mode) and `Lstat` checks, preventing predictable `.tmp` file capture and in-root symlink overwrites `[steamer-63m]`.
- Replaced `godotenv.Load()` with `godotenv.Read()` and an explicit Porkbun credential allowlist (`PORKBUN_APIKEY`, `PORKBUN_SECRETAPIKEY`, `API_KEY`, `API_SECRET`), preventing untrusted `.env` files from injecting arbitrary process environment variables such as `HTTPS_PROXY` or `SSL_CERT_FILE` `[steamer-63m]`.
- Configured `porkbun.Client` with a `CheckRedirect` policy that refuses HTTP redirects so API credentials in POST bodies are never replayed across origins or downgraded schemes `[steamer-63m]`.
- Added shared ANSI/VT escape and control-character sanitization (`theme.Sanitize`) for human-readable CLI output, stderr errors, and Bubble Tea TUI views `[steamer-63m]`.
- Pinned all GitHub Actions in CI and Release workflows to immutable commit SHAs with `persist-credentials: false`, scoped `contents: write` to the release job only, and pinned `golangci-lint`, `govulncheck`, and `goreleaser` versions `[steamer-63m]`.
- Upgraded Go module floor to `go 1.27.5` and updated dependencies to resolve Go standard library advisories (`GO-2026-7052`, `GO-2026-7051`, `GO-2026-7049`, `GO-2026-7038`) `[steamer-63m]`.

## [0.3.0] - 2026-11-21

### Added

- Managed Porkbun SSL certificate commands: `steamer ssl status <domain>` (inspects issuer, SANs, expiry, chain count, and SHA-256 fingerprint without exposing the private key) and `steamer ssl retrieve <domain>` (atomically writes `fullchain.pem` with mode `0644` and `privkey.pem` with mode `0600`, skipping rewrites when unchanged) `[steamer-g22]`, `[steamer-yg6]`, `[steamer-c0d]`.
- Porkbun API client support for `/ssl/retrieve/<domain>` (`RetrieveSSLBundle`) and X.509 PEM chain metadata parsing (`ParseCertificateChain`) `[steamer-g22]`.

### Security

- Upgraded Go module floor to `go 1.27.4` to resolve standard library advisory `GO-2026-6859` in CI and downstream builds `[steamer-vnk]`.
- Scoped `ssl retrieve` atomic PEM writes with `os.OpenRoot` and strict filename validation to prevent path traversal and symlink escapes `[steamer-yg6]`.

## [0.2.0] - 2026-11-21

### Added

- DNS record management commands: `add-a`, `add-aaaa`, `add-txt`, `add-ns` (subdomain delegation), and `rm`.
- Domain availability search (`search`) with single-domain and multi-TLD phrase lookup plus Porkbun rate-limit pacing.
- TLD pricing browser (`list-tlds`) rendered as an interactive Bubble Tea table with 7-day local caching and `--force` refresh `[steamer-zrk]`.
- Email forwarding management commands: `email list`, `email add`, and `email rm`.
- Binary version reporting via `steamer --version` and `steamer version [--json]` using release `-ldflags` with `runtime/debug.ReadBuildInfo` fallback `[steamer-098]`.
- Deterministic `--json` output across query and mutation commands (`list-domains`, `list-records`, `list-tlds`, `search`, `add-*`, `rm`, `email *`, `version`).
- Cross-platform release automation via GoReleaser (GitHub Releases, checksums, and `ghchinoy/homebrew-tap` cask publishing) and GitHub Actions CI (`go test -race`, `golangci-lint`, `govulncheck`) `[steamer-rg4]`, `[steamer-098]`.

### Changed

- **Breaking:** `rm` and `email rm` now prompt for interactive confirmation before deleting resources and refuse non-interactive execution unless `-y`/`--yes` is passed `[steamer-d1s]`.
- Improved CLI discoverability with grouped `--help` categories, semantic adaptive Lipgloss styling via `internal/theme`, and `RunE`-based stderr error reporting `[steamer-x4j]`.
- Upgraded the Go module floor to `go 1.26.10` and updated transitive dependencies (`golang.org/x/text` to `v0.44.0`, `golang.org/x/sys` to `v0.50.0`) `[steamer-f42]`.

### Fixed

- Handled inconsistent Porkbun API JSON types (numeric vs. string values) for DNS record IDs, `securityLock`, `whoisPrivacy`, `autoRenew`, `notLocal`, and `Label.ID` using `FlexibleString` and `json.Decoder.UseNumber()`, preventing scientific notation formatting on large IDs `[steamer-63q]`, `[steamer-9p8]`.
- Fixed `search --json` serializing Go errors as empty `{}` objects instead of error message strings `[steamer-x4j]`.
- Fixed `domain/checkDomain` response unmarshaling, `email list` ANSI column alignment, root-domain leading-dot formatting in `add-*` output, double config loading, and missing `status == "SUCCESS"` response checks `[steamer-x4j]`.

### Security

- Validated and URL-escaped user-supplied domain and record ID path segments before issuing authenticated Porkbun API POST requests `[steamer-d1s]`.
- Hardened the Porkbun HTTP client with a default 30-second timeout, `context.Context` cancellation, a 10 MiB response body cap, and truncated non-JSON error output `[steamer-d1s]`.
- Scoped TLD cache reads and writes with `os.OpenRoot`, restricted current-directory `.env` loading to fallback-only when credentials are absent, added permission warnings for group/world-readable config files, and replaced personal email addresses and domains with RFC 2606 placeholders `[steamer-d1s]`.
- Resolved `govulncheck` package and module advisories (`GO-2026-5970`, `GO-2026-6629`, `GO-2026-5024`) `[steamer-f42]`.

## [0.1.0] - 2026-02-08

_Initial release._

### Added

- Interactive Bubble Tea TUI (`tui`) and core CLI commands (`list-domains`, `list-records`, `add-cname`) backed by the Porkbun API v3 client `[steamer-gqh]`, `[steamer-k9c]`, `[steamer-3ar]`, `[steamer-2i6]`, `[steamer-xq7]`.
- Multi-source credential configuration supporting XDG (`~/.config/steamer/config.yaml`), macOS Application Support, legacy `~/.steamer.yaml`, `.env`, and `PORKBUN_*` environment variables `[steamer-0w6]`, `[steamer-c9x]`.
- Extracted Markdown reference for the Porkbun API v3 (`docs/api_reference.md`) `[steamer-asg]`, `[steamer-4fj]`.

### Fixed

- Aligned `go.mod` module path to `github.com/ghchinoy/steamer` for `go install` compatibility and resolved initial `golangci-lint` issues `[steamer-m6f]`, `[steamer-rcu]`, `[steamer-7ft]`, `[steamer-eew]`, `[steamer-zod]`.

[Unreleased]: https://github.com/ghchinoy/steamer/compare/v0.5.0...HEAD
[0.5.0]: https://github.com/ghchinoy/steamer/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/ghchinoy/steamer/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/ghchinoy/steamer/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/ghchinoy/steamer/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/ghchinoy/steamer/releases/tag/v0.1.0
