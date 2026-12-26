# Porkbun API v3 Documentation Reference

- **Upstream Version Audited:** Porkbun API **v3.149** (audited `2026-12-25`, 173 OpenAPI paths)
- **Source of Truth:** [Porkbun API v3 Documentation](https://porkbun.com/api/json/v3/documentation)
- **Machine-Readable Specs:** [OpenAPI 3.0.0 Spec](https://porkbun.com/api/json/v3/spec) | [`llms.txt`](https://porkbun.com/llms.txt) | [`llms-full.txt`](https://porkbun.com/llms-full.txt)

## General Information

- **Base URLs:**
  - Dual-stack (default): `https://api.porkbun.com/api/json/v3`
  - IPv4-only: `https://api-ipv4.porkbun.com/api/json/v3`
- **Methods:** Write endpoints use `POST`. Most read-only endpoints accept both `POST` (body or header auth) and `GET` (header auth).
- **Authentication:** Pass credentials either in the JSON body (`apikey` and `secretapikey`) or via HTTP headers (`X-API-Key` and `X-Secret-API-Key`). Public endpoints (`/ip`, `/pricing/get`, `/mock/*`) require no credentials.
- **Error Handling:** Non-200 HTTP responses and JSON payloads with `"status": "ERROR"` indicate failures; error payloads include a machine-readable `message` (and may include structured error codes like `INVALID_DOMAIN`, `INSUFFICIENT_SCOPE`, `SANDBOX_UNSUPPORTED`).
- **Inconsistent JSON Types:** Legacy responses may return numeric fields (`id`, `securityLock`, `whoisPrivacy`, `autoRenew`, `notLocal`, `label.id`) as either JSON numbers or strings — decode with `UseNumber()` / `FlexibleString` in Go.
- **Sandbox Mode:** Keys prefixed `pk1_sb_` / `sk1_sb_` execute against an isolated sandbox datastore on the same base URL (`"sandbox": true`, header `X-Porkbun-Sandbox: true`) with fake credit and `/sandbox/reset`, `/sandbox/topup`, `/sandbox/triggerWebhook`. Hosting, email, closeouts, and ANS return `SANDBOX_UNSUPPORTED`.
- **Mock Server (No Credentials):** `GET /mock` lists mockable endpoints; `GET|POST /mock/<path>` returns schema-accurate example responses (`X-Porkbun-Mock: true`, append `?status=error` for error shapes).

---

## Utility & Authentication

### Ping
Verify API credentials and retrieve your public IP address.
- **Endpoint:** `POST` or `GET` `/ping`
- **Request:**
```json
{
  "secretapikey": "YOUR_SECRET_API_KEY",
  "apikey": "YOUR_API_KEY"
}
```
- **Response:**
```json
{
  "status": "SUCCESS",
  "yourIp": "192.0.2.1"
}
```

### Caller IP (Public)
- **Endpoint:** `GET` or `POST` `/ip` (no credentials required)

---

## Domain Management

### List All Domains
- **Endpoint:** `POST` or `GET` `/domain/listAll`
- **Request:**
```json
{
  "secretapikey": "YOUR_SECRET_API_KEY",
  "apikey": "YOUR_API_KEY",
  "start": "0",
  "includeLabels": "yes"
}
```
  - `start` (optional): pagination offset, increment by `1000`.
  - `includeLabels` (optional): `"yes"` to include user-defined domain labels.

### Get Single Domain
- **Endpoint:** `GET` `/domain/get/{domain}`

### Domain Check — Single
- **Endpoint:** `POST` `/domain/checkDomain/{domain}`
- **Request:** `{"secretapikey": "...", "apikey": "..."}`
- **Response:**
```json
{
  "status": "SUCCESS",
  "response": {
    "avail": "yes",
    "premium": "no",
    "price": "10.37"
  }
}
```
- **Rate Limits:** Single checks are strictly rate-limited (e.g., 1 check per 10 seconds). **Prefer batch check below for multi-domain lookups.**

### Domain Check — Batch (Up to 25 Domains)
- **Endpoint:** `POST` `/domain/checkDomain`
- **Note:** Preferred by Porkbun over looping single checks; uses a separate higher allowance (200 domains) and deduplicates input automatically.
- **Request:**
```json
{
  "secretapikey": "YOUR_SECRET_API_KEY",
  "apikey": "YOUR_API_KEY",
  "domains": ["example.com", "example.net", "example.dev"]
}
```
- **Response:**
```json
{
  "status": "SUCCESS",
  "checked": 3,
  "domains": {
    "example.com": { "avail": "no" },
    "example.net": { "avail": "yes", "premium": "no", "price": "11.18" }
  },
  "unresolved": [],
  "invalid": []
}
```
  - `unresolved`: registry did not answer — **not** a statement of availability; retry later.

### Domain Pricing (All TLDs, Public)
- **Endpoint:** `GET` or `POST` `/pricing/get` (no credentials required)
- **Request (POST):** `{}`
- **Response:**
```json
{
  "status": "SUCCESS",
  "pricing": {
    "com": {
      "registration": "10.37",
      "renewal": "10.37",
      "transfer": "10.37"
    }
  }
}
```

### Nameservers
- **Get Nameservers:** `GET` or `POST` `/domain/getNs/{domain}` → `{"status": "SUCCESS", "ns": ["ns1.porkbun.com", "ns2.porkbun.com"]}`
- **Update Nameservers:** `POST` `/domain/updateNs/{domain}`
```json
{
  "secretapikey": "YOUR_SECRET_API_KEY",
  "apikey": "YOUR_API_KEY",
  "ns": ["ns1.example.com", "ns2.example.com"]
}
```

### URL Forwarding
- **List:** `GET` or `POST` `/domain/getUrlForwarding/{domain}`
- **Add:** `POST` `/domain/addUrlForward/{domain}`
```json
{
  "secretapikey": "YOUR_SECRET_API_KEY",
  "apikey": "YOUR_API_KEY",
  "subdomain": "www",
  "location": "https://destination.example.com",
  "type": "permanent",
  "includePath": "no",
  "wildcard": "yes"
}
```
  - `type`: `"permanent"` (HTTP 301), `"temporary"` (HTTP 302), or `"masked"`.
- **Delete:** `POST` `/domain/deleteUrlForward/{domain}/{id}`

### Auto-Renew
- **Endpoint:** `POST` `/domain/updateAutoRenew/{domain}`
```json
{
  "secretapikey": "YOUR_SECRET_API_KEY",
  "apikey": "YOUR_API_KEY",
  "status": "on",
  "domains": ["extra.example.com"]
}
```

### Glue Records
- **Endpoints:**
  - Get: `GET` or `POST` `/domain/getGlue/{domain}`
  - Create: `POST` `/domain/createGlue/{domain}/{subdomain}`
  - Update: `POST` `/domain/updateGlue/{domain}/{subdomain}`
  - Delete: `POST` `/domain/deleteGlue/{domain}/{subdomain}`
- **Request (Create/Update):**
```json
{
  "secretapikey": "YOUR_SECRET_API_KEY",
  "apikey": "YOUR_API_KEY",
  "ips": ["192.0.2.1", "2001:db8::1"]
}
```

### Additional Domain Lifecycle Endpoints (v3.149)
- Registration & Renewal: `POST /domain/create/{domain}`, `POST /domain/renew/{domain}`, `GET /domain/getRegistrationRequirements/{tld}`
- Transfers: `POST /domain/transfer/{domain}`, `GET /domain/getTransfer/{domain}`, `GET /domain/listTransfers`, `POST /domain/prepareTransfer/{domain}`, `GET /domain/getTransferSetup/{domain}`, `POST /domain/startTransfer/{domain}`, `POST /domain/cancelTransfer/{domain}`, `POST /domain/updateTransferAuthCode/{domain}`
- Contacts: `GET /domain/getContacts/{domain}`, `POST /domain/updateContacts/{domain}`

---

## Porkbun DNS & Zone Restore Points

### Retrieve Records
- **All Records:** `GET` or `POST` `/dns/retrieve/{domain}`
- **By Record ID:** `GET` or `POST` `/dns/retrieve/{domain}/{id}`
- **By Name & Type:** `GET` or `POST` `/dns/retrieveByNameType/{domain}/{type}/{subdomain}`

### Create Record
- **Endpoint:** `POST` `/dns/create/{domain}`
- **Request:**
```json
{
  "secretapikey": "YOUR_SECRET_API_KEY",
  "apikey": "YOUR_API_KEY",
  "name": "www",
  "type": "CNAME",
  "content": "ghs.google.com",
  "ttl": "600",
  "prio": "0",
  "notes": ""
}
```
  - Supported `type` values: `A`, `MX`, `CNAME`, `ALIAS`, `TXT`, `NS`, `AAAA`, `SRV`, `TLSA`, `CAA`, `HTTPS`, `SVCB`, `SSHFP`.
  - `name`: optional subdomain; blank `""` for root domain, `*` for wildcard.
  - **Subdomain Delegation (`NS`):** Fails if a conflicting `CNAME` record exists for that subdomain. Root `A`/`AAAA` fails if a root `ALIAS`/`CNAME` exists.
- **Response:** `{"status": "SUCCESS", "id": 106926659}`

### Edit Record
- **By ID:** `POST` `/dns/edit/{domain}/{id}` (same fields as Create; `notes: ""` clears notes, `null` leaves unchanged)
- **By Name & Type:** `POST` `/dns/editByNameType/{domain}/{type}/{subdomain}`

### Delete Record
- **By ID:** `POST` `/dns/delete/{domain}/{id}`
- **By Name & Type:** `POST` `/dns/deleteByNameType/{domain}/{type}/{subdomain}`

### Zone Restore Points, Diff, Preflight & Bulk Import (v3.149)
Porkbun automatically snapshots zones before the first write each hour:
- **List Restore Points:** `GET /dns/history/{domain}`
- **Diff Snapshot vs Live:** `GET /dns/diff/{domain}/{snapshotId}` (returns `missing`, `extra`, `inSync`)
- **Restore Zone:** `POST /dns/restore/{domain}` (`{"snapshotId": 1234, "prune": false, "dryRun": true}`)
- **Preflight Safety Check:** `GET /dns/preflight/{domain}` (read-only check before delegation/transfer/DNSSEC changes)
- **Scan Live DNS:** `GET /dns/scan/{domain}`
- **Bulk Import:** `POST /dns/import/{domain}`

---

## DNSSEC

- **Get Records:** `GET` or `POST` `/dns/getDnssecRecords/{domain}`
- **Create Record:** `POST` `/dns/createDnssecRecord/{domain}`
```json
{
  "secretapikey": "YOUR_SECRET_API_KEY",
  "apikey": "YOUR_API_KEY",
  "keyTag": "64087",
  "alg": "13",
  "digestType": "2",
  "digest": "...",
  "maxSigLife": "",
  "keyDataFlags": "",
  "keyDataProtocol": "",
  "keyDataAlgo": "",
  "keyDataPubKey": ""
}
```
- **Delete Record:** `POST` `/dns/deleteDnssecRecord/{domain}/{keytag}`

---

## SSL Certificates

### Retrieve SSL Bundle
Retrieves the auto-renewed Let's Encrypt certificate bundle for a domain (requires certificate status `HAVECERT`; limited-scope OAuth apps receive `INSUFFICIENT_SCOPE`).
- **Endpoint:** `GET` or `POST` `/ssl/retrieve/{domain}`
- **Response:**
```json
{
  "status": "SUCCESS",
  "certificatechain": "-----BEGIN CERTIFICATE-----\n...",
  "privatekey": "-----BEGIN PRIVATE KEY-----\n...",
  "publickey": "-----BEGIN PUBLIC KEY-----\n..."
}
```

---

## Email Forwarding & Mailboxes

### Email Forwarding
- **List Forwards:** `GET` or `POST` `/email/getForwards/{domain}`
```json
{
  "status": "SUCCESS",
  "domain": "example.com",
  "forwards": [
    {
      "address": "hello@example.com",
      "forwardTo": "destination@example.org",
      "created": "2026-01-01 12:00:00"
    }
  ],
  "limits": { "used": 1, "max": 20 },
  "dnsConfigured": true
}
```
- **Add Forward:** `POST` `/email/addForward/{domain}` (`{"address": "hello", "forwardTo": "destination@example.org"}`)
- **Delete Forward:** `POST` `/email/deleteForward/{domain}` (`{"address": "hello", "forwardTo": "destination@example.org"}`)

### Email Mailboxes (v3.149)
- `GET`/`POST /email/getMailboxes/{domain}`, `POST /email/createMailbox/{domain}`, `POST /email/setupMailbox/{domain}`, `POST /email/renewMailbox/{domain}`, `POST /email/setPassword`

---

## Agent Naming (ANS)

Porkbun's experimental Agent Naming Service registers AI agents under Porkbun-managed domains, seals them in a public transparency log (`https://tl.ans.porkbun.com`), issues identity certificates, and supports public content provenance verification.

### Account & Agent Lifecycle (Authenticated)
- **List Agents:** `GET` or `POST` `/ans/listAll` → `{"status": "SUCCESS", "agents": [...]}`
- **Get Agent:** `GET` or `POST` `/ans/get/{agentId}` → `{"status": "SUCCESS", "agent": {...}}`
- **Register Agent (Public & Permanent):** `POST` `/ans/register` (`endpointUrl`, `identityCsrPEM`, optional `version`, `protocol`, `displayName`, `description`, `capabilities`, `metaDataUrl`, `transports`, `agentHost`, `serverCertificatePEM`, `dryRun`)
- **Advance Validation:** `POST` `/ans/advance/{agentId}` (optional `dryRun`; repeat until `agentStatus == "ACTIVE"`)
- **Verify Registered Agent:** `GET` or `POST` `/ans/check/{agentId}` → `verdict` (`PASS`/`FAIL`/`INCONCLUSIVE`), `proofs` (`identity`, `liveness`, `possession`), `log`, `checks`
- **Fetch Identity Certificates:** `GET` `/ans/certificates/{agentId}` (header auth `X-API-Key` / `X-Secret-API-Key`; returns `certificatePEM`, `chainPEM`, `x5c`, `fingerprint`, `keyType`, `signsWith`)
- **Enable DNSSEC:** `POST` `/ans/enableDnssec/{agentId}` (optional `dryRun`)
- **Rotate Identity Key:** `POST` `/ans/rotateIdentity/{agentId}` (`identityCsrPEM`, optional `dryRun`)
- **Revoke Agent (Permanent & Public):** `POST` `/ans/revoke/{agentId}` (`confirm: "revoke"`, `reason`, optional `comments`, `dryRun`)
- **Search Public Directory:** `POST` `/ans/search` (`query`, optional `tags`, `capabilities`, `pageSize`, `pageToken`)

### Public Verification (No Credentials Required)
- **Verify Agent Host:** `GET` `/ans/verifyHost/{host}[?version=...]`
- **Verify Published Artifact Provenance:** `GET` `/ans/verifyArtifact?url=...[&fresh=1]`
- **Verify Signed Provenance Manifest:** `GET` `/ans/verifyManifest?url=...[&checkArtifacts=0][&fresh=1]`

---

## Additional API v3.149 Namespaces

The upstream [OpenAPI 3.0.0 spec](https://porkbun.com/api/json/v3/spec) also exposes the following namespaces not yet wrapped by `steamer`:

| Namespace | Ops | Highlights |
| :--- | ---: | :--- |
| **Account** | 17 | Balance, invoices/PDFs, API spend settings, auto top-up, USDC (x402) & card (MPP) funding, email/phone verification |
| **API Key Management** | 8 | Key request/approval flow, key revocation, single-domain site sharing |
| **Cloudflare Connect** | 17 | Connect domains to customer Cloudflare accounts and manage Cloudflare DNS & zone settings |
| **Hosting** | 35 | Static hosting deployment and managed WordPress hosting (staging, backups, posts/media) |
| **Webhooks** | 11 | Signed real-time webhook subscriptions, deliveries, retries, secret rotation |
| **Link in Bio** | 11 | Profile, links, appearance, and social icon management |
| **Aftermarket / Closeouts / Marketplace** | 6 | Aftermarket search, expired-domain closeout search & purchase, marketplace listings |
| **Sandbox / Mock** | 5 | Isolated sandbox reset/topup/webhook trigger and credential-free `/mock/<path>` |
