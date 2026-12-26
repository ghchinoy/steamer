# 🐷 steamer

[![CI](https://github.com/ghchinoy/steamer/actions/workflows/ci.yml/badge.svg)](https://github.com/ghchinoy/steamer/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/ghchinoy/steamer)](https://github.com/ghchinoy/steamer/releases/latest)
[![License](https://img.shields.io/github/license/ghchinoy/steamer)](LICENSE)

Manage your [Porkbun](https://porkbun.com) domains, DNS records, email forwarding, managed SSL certificates, and AI agent identities (ANS) from the terminal — interactively or in scripts and AI agent workflows.

Search domain availability and TLD pricing, create or safely delete DNS records (`A`, `AAAA`, `CNAME`, `NS`, `TXT`), configure email forwarding rules, sync auto-renewed wildcard SSL bundles, and register or verify AI agents in Porkbun's Agent Naming Service without opening the web dashboard.

> [!NOTE]
> **Maintenance Mode & Official Porkbun Tools:** Porkbun now offers official, OpenAPI-generated first-party tools covering the full Porkbun API v3:
> - **[Official Porkbun CLI (`@porkbunllc/cli`)](https://porkbun.com/cli)** — Node.js CLI with browser OAuth (`porkbun login`), natural-language command discovery, and full API v3 coverage.
> - **[Official Porkbun MCP Server](https://porkbun.com/mcp)** — Hosted (`https://mcp.porkbun.com/mcp`, browser OAuth + scoped permissions) and local (`@porkbunllc/mcp-server`) MCP server for AI assistants.
>
> `steamer` is in **maintenance mode** (security/dependency updates and personal workflows; no plans to add an MCP server or chase full API v3 parity). Choose `steamer` if you prefer a **single static Go binary** (no Node.js runtime), an **interactive Bubble Tea TUI** (`steamer tui`, `list-tlds`), or **local-filesystem ops** like atomic SSL/ANS PEM sync (`ssl retrieve`, `ans certs --out-dir`).

## Capabilities

- **DNS Record Management:** Create `A`, `AAAA`, `CNAME`, `NS` (subdomain delegation), and `TXT` records in one command, or delete records (`rm`) behind an interactive confirmation prompt (`--yes` for automation).
- **Domain Discovery & TLD Pricing:** Check single-domain or multi-TLD phrase availability with live streaming output and automatic rate-limit pacing (`search`), and browse locally cached TLD registration/renewal/transfer pricing (`list-tlds`, works offline on a warm 7-day cache).
- **Email Forwarding:** List configured rules, quota usage, and MX/SPF DNS status (`email list`), add rules (`email add`), and safely remove rules (`email rm`).
- **Managed SSL Bundles:** Inspect certificate issuer, SANs, expiry, and SHA-256 fingerprint without touching disk (`ssl status`), or atomically sync `fullchain.pem` (`0644`) and `privkey.pem` (`0600`) for hot-reloading TLS services (`ssl retrieve`, skipping rewrites when unchanged).
- **Agent Naming Service (ANS):** Register, validate (`advance`), inspect (`list`, `get`, `certs`), enable DNSSEC, rotate identity keys, and revoke AI agents in Porkbun's transparency log; search the public agent directory; and publicly verify agent hosts, published artifacts, and signed manifests without API keys.
- **Interactive Terminal Browser:** Navigate domains and DNS records with keyboard shortcuts, viewport scrolling, in-memory record caching, and on-demand refresh (`tui`).
- **Deterministic Automation:** Pass `--json` to any query or mutation command for structured, script- and agent-friendly stdout while errors stay on stderr.

## Installation

### Homebrew (macOS & Linux)

```bash
brew install ghchinoy/tap/steamer
```

### Go Install

```bash
go install github.com/ghchinoy/steamer@latest
```

Ensure `$GOPATH/bin` (typically `~/go/bin`) is in your `PATH`.

### Prebuilt Binaries

Download platform archives and `checksums.txt` for macOS, Linux, and Windows from [GitHub Releases](https://github.com/ghchinoy/steamer/releases/latest).

## Quick Start

1. Create an API key pair in your [Porkbun API settings](https://porkbun.com/account/api) and save it to `~/.config/steamer/config.yaml`:

```bash
mkdir -p ~/.config/steamer
cat <<'EOF' > ~/.config/steamer/config.yaml
apikey: pk1_your_api_key
secretapikey: sk1_your_secret_key
EOF
chmod 600 ~/.config/steamer/config.yaml
```

2. Inspect your domains, add a record, or launch the interactive browser:

```bash
steamer list-domains
steamer add-a example.com www 192.0.2.1
steamer tui
```

## Configuration

`steamer` resolves Porkbun credentials in this order:

1. **Config file (recommended):** `~/.config/steamer/config.yaml` (also checks `~/Library/Application Support/steamer/config.yaml`, `~/.steamer.yaml`, or `--config <path>`). `steamer` warns if your config file is group- or world-readable.
2. **Environment variables:**
   ```bash
   export PORKBUN_APIKEY=pk1_...
   export PORKBUN_SECRETAPIKEY=sk1_...
   ```
3. **`.env` fallback:** If credentials are not provided by a config file or environment variables, `steamer` reads only allowlisted Porkbun keys (`PORKBUN_APIKEY`, `PORKBUN_SECRETAPIKEY`, `API_KEY`, `API_SECRET`) from `./.env` without mutating other process environment variables.

## Usage

### Interactive TUI

Browse your portfolio and inspect DNS records interactively. Use `j`/`k` (or arrow keys) to navigate, `enter` to open a domain's records (cached across visits), `r` to refresh, `esc` to go back, and `q` to quit.

```bash
# Start the TUI
steamer tui

# Jump straight to a specific domain's DNS records
steamer tui -d example.com
```

### Domain Discovery & Pricing

```bash
# Check availability and pricing for a single domain
steamer search mynewidea.com

# Search a phrase across specific TLDs (results stream as each check finishes)
steamer search mynewidea --tlds com,dev,app

# Browse TLD registration, renewal, and transfer prices (cached locally for 7 days)
steamer list-tlds
steamer list-tlds --force
steamer list-tlds --json

# List your domains and DNS records
steamer list-domains --json
steamer list-records example.com --json
```

### DNS Record Management

```bash
# Add an A or AAAA record (use "" for the root domain)
steamer add-a example.com home 192.0.2.1
steamer add-aaaa example.com home 2001:db8::1

# Add a CNAME alias or TXT record
steamer add-cname example.com blog ghs.google.com
steamer add-txt example.com _dmarc "v=DMARC1; p=none;"

# Delegate a subdomain via NS records
steamer add-ns example.com int ns-cloud-b1.googledomains.com --json

# Remove a DNS record by ID (prompts for confirmation; pass --yes to skip)
steamer rm example.com 123456789
steamer rm example.com 123456789 --yes
```

### Email Forwarding

```bash
# List email forwards, quota usage, and MX/SPF DNS status
steamer email list example.com --json

# Add or remove an email forwarding rule
steamer email add example.com hello user@example.org
steamer email rm example.com hello user@example.org --yes
```

### Managed SSL Certificates

```bash
# Inspect issuer, SANs, expiry, and SHA-256 fingerprint (never prints private key)
steamer ssl status example.com --json

# Atomically sync fullchain.pem (0644) and privkey.pem (0600); skips rewrite if unchanged
steamer ssl retrieve example.com --out-dir ./certs
steamer ssl retrieve example.com --out-dir /etc/tls/certs --cert-file cert.pem --key-file key.pem --json
```

### Agent Naming Service (ANS)

```bash
# Public verification commands (no Porkbun API credentials required)
steamer ans verify-host myagent.example.com
steamer ans verify-artifact https://example.com/guide.html
steamer ans verify-manifest https://example.com/.well-known/apm.json --json

# Manage AI agents registered under your Porkbun account
steamer ans list
steamer ans register --endpoint https://myagent.example.com/mcp --csr ./identity.csr --dry-run
steamer ans advance <agent-id>
steamer ans check <agent-id>
steamer ans certs <agent-id> --out-dir ./certs
steamer ans rotate-identity <agent-id> --csr ./new-identity.csr
steamer ans revoke <agent-id> --reason CESSATION_OF_OPERATION --yes
steamer ans search "domain search" --json
```

### Command Reference

| Command | Description | Flags |
| :--- | :--- | :--- |
| `steamer tui` | Interactive TUI for domains and DNS records | `-d, --domain <domain>` |
| `steamer list-domains` | List all domains in your Porkbun account | `--json` |
| `steamer list-records <domain>` | List all DNS records for a domain | `--json` |
| `steamer list-tlds` | Browse TLD registration, renewal, and transfer pricing | `--force`, `--json` |
| `steamer search <query>` | Check domain availability and first-year pricing | `--tlds <list>`, `--json` |
| `steamer add-a <domain> <sub\|""> <ip>` | Create an IPv4 `A` record | `--json` |
| `steamer add-aaaa <domain> <sub\|""> <ip>` | Create an IPv6 `AAAA` record | `--json` |
| `steamer add-cname <domain> <sub> <target>` | Create a `CNAME` alias record | `--json` |
| `steamer add-ns <domain> <sub> <nameserver>` | Create an `NS` record to delegate a subdomain | `--json` |
| `steamer add-txt <domain> <sub\|""> <text>` | Create a `TXT` record | `--json` |
| `steamer rm <domain> <record-id>` | Delete a DNS record by ID | `-y, --yes`, `--json` |
| `steamer email list <domain>` | List configured email forwards and quota usage | `--json` |
| `steamer email add <domain> <addr> <to>` | Create an email forwarding rule | `--json` |
| `steamer email rm <domain> <addr> <to>` | Remove an email forwarding rule | `-y, --yes`, `--json` |
| `steamer ssl status <domain>` | Inspect Porkbun managed SSL issuer, SANs, and expiry | `--json` |
| `steamer ssl retrieve <domain>` | Atomically save `fullchain.pem` (`0644`) & `privkey.pem` (`0600`) | `--out-dir`, `--cert-file`, `--key-file`, `--json` |
| `steamer ans list` | List all ANS agents registered in your account | `--json` |
| `steamer ans get <agent-id>` | Inspect a registered ANS agent by ID | `--json` |
| `steamer ans register` | Register an AI agent in Porkbun's ANS transparency log | `--endpoint`, `--csr`, `--version`, `--protocol`, `--dry-run`, `-y`, `--json` |
| `steamer ans advance <agent-id>` | Run an ANS DNS validation round toward `ACTIVE` | `--dry-run`, `--json` |
| `steamer ans check <agent-id>` | Independently verify a registered agent's ANS proofs | `--json` |
| `steamer ans certs <agent-id>` | Fetch identity certificates (optionally save `identity.pem`) | `--out-dir`, `--json` |
| `steamer ans enable-dnssec <agent-id>` | Sign the agent domain's zone and publish its DS record | `--dry-run`, `--json` |
| `steamer ans rotate-identity <agent-id>` | Re-issue identity certificate for a new CSR key | `--csr`, `--dry-run`, `--json` |
| `steamer ans revoke <agent-id>` | Permanently revoke an agent in the transparency log | `--reason`, `--comments`, `--dry-run`, `-y`, `--json` |
| `steamer ans search <query>` | Search Porkbun's public AI agent directory | `--tag`, `--capability`, `--page-size`, `--page-token`, `--json` |
| `steamer ans verify-host <host>` | Publicly verify any ANS agent by hostname (no API key) | `--version`, `--json` |
| `steamer ans verify-artifact <url>` | Publicly verify content provenance for a URL (no API key) | `--fresh`, `--json` |
| `steamer ans verify-manifest <url>` | Publicly verify a signed provenance manifest (no API key) | `--skip-artifacts`, `--fresh`, `--json` |
| `steamer version` | Display steamer version and build metadata | `--json` |

## How It's Built

`steamer` is compiled as a single static binary (`CGO_ENABLED=0`) using:

- **Go (`1.27+`)** with [Cobra](https://github.com/spf13/cobra) for grouped CLI discovery and [Viper](https://github.com/spf13/viper) for XDG/environment configuration.
- **[Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles), and [Lipgloss](https://github.com/charmbracelet/lipgloss)** for the interactive TUI, TLD pricing table, and adaptive light/dark semantic styling (`internal/theme`).
- **Hardened Porkbun API v3 client (`internal/porkbun`):** Streams JSON responses directly through a 10 MiB capped decoder with `UseNumber()` and `FlexibleString` (handling Porkbun's mixed string/numeric fields without float64 precision loss), enforces a 30-second timeout and context cancellation, validates and escapes URL path segments, and refuses HTTP redirects so API credentials are never replayed across origins.
- **Filesystem & terminal safety:** Uses Go's `os.OpenRoot` with exclusive `O_CREATE|O_EXCL` random temporary files for atomic SSL key and cache writes, allowlists `.env` keys without mutating `os.Environ()`, and strips ANSI/control escape sequences from untrusted remote fields rendered to the terminal.
- **Local API Reference:** See [docs/api_reference.md](docs/api_reference.md) for the Porkbun v3 API endpoints supported by `steamer`, and [CHANGELOG.md](CHANGELOG.md) for release history.

## Local Development

**Prerequisites:** Go `1.27.5` or later (and optionally [`golangci-lint`](https://golangci-lint.run/) and [`govulncheck`](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)).

```bash
git clone https://github.com/ghchinoy/steamer.git
cd steamer
go test -race -cover ./...
go vet ./...
golangci-lint run ./...
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
go build -o steamer .
```

## Releasing

Releases are automated via [GoReleaser](https://goreleaser.com) ([.goreleaser.yml](.goreleaser.yml)) and [GitHub Actions](.github/workflows/release.yml) when a `v*` tag is pushed:

1. Move entries from `## [Unreleased]` into a dated release section in [CHANGELOG.md](CHANGELOG.md) and commit to `main`.
2. Tag and push the release:
   ```bash
   git tag -a vX.Y.Z -m "vX.Y.Z"
   git push origin vX.Y.Z
   ```
3. The release workflow runs tests, extracts release notes from `CHANGELOG.md`, publishes cross-platform archives and `checksums.txt` to GitHub Releases, and updates the Homebrew cask in [`ghchinoy/homebrew-tap`](https://github.com/ghchinoy/homebrew-tap).

## Contributing

Pull requests are welcome. For larger changes, please open an issue first to discuss what you'd like to change, and make sure tests and `golangci-lint` pass. See [CONTRIBUTING.md](CONTRIBUTING.md) for CLA and review details.

## Why "steamer"?

Because we're cooking with Pork(bun) and moving fast. 💨

## License

Licensed under the [Apache License 2.0](LICENSE).

---

This is not an official Google product.
