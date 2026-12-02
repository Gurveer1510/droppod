# DropFile

Browser-to-browser file sharing with Go signaling and plain JavaScript. Devices appear on a simple radar. Tap one to send a connection request and accept on the other device. Each file requires separate receiver approval; contents travel over one encrypted, reliable, ordered WebRTC data channel.

**Experimental implementation.** See `docs/verification.md` for observed checks. Deployment, live TURN and physical-device validation are separate release gates.

## Run

```powershell
go run ./cmd
```

Open **http://localhost:8080** in two tabs. Use that exact hostname, which matches the default origin policy. Tap the other device on the radar, accept the connection there, then choose files on the requesting device. The receiver approves each file and downloads it after checksum verification. Code/QR pairing remains under **Connect with a code instead**. Choose **Release this file & continue** after starting the download, or **Discard & continue**, before another queued file can arrive.

Go must match `go.mod`. Node is needed only for tests. Keep devices awake and tabs in the foreground. A phone using the PC's plain HTTP LAN address is not a secure context; use the HTTPS deployment for real devices. Reload, terminal network loss or a server restart requires a new room.

## Features

- Live radar, device visibility and receiver-approved nearby requests; secure six-digit codes, random 128-bit guest invites, local QR rendering, host approval, matching phrase, consumed capabilities and room/pending expiry.
- Membership-bound fixed-offerer signaling, attempt IDs, bounded early ICE, negotiation timeout and disconnect grace.
- Per-file consent, strict binary framing, 16 KiB chunks, negotiated memory caps, cancellable backpressure, receiver ACK progress, speed/ETA and mandatory SHA-256.
- Sequential multi-file queue, download release coordination, batch counts/bytes, safe filenames, cancel/reject/failure cleanup.
- Optional paired-only 75-minute TURN credentials, throttled to twice/member, with independent Coturn quotas.
- Exact origin validation, fixed schemas, rates, room/connection/IP caps, bounded IP buckets, 32-message outbound queues and tracked shutdown.
- Private aggregate metrics; Docker/Caddy/Coturn setup; CI; manual immutable image release and rollback helper.

## Nearby discovery and ngrok

Only active DropFile pages using the **same URL** can appear. This is server-assisted address grouping, not browser Wi-Fi scanning: private IPv4 uses a /24 hint, public IPv4 an exact shared NAT address, and IPv6 a /64 hint. VPNs, carrier NAT, guest networks or IPv4/IPv6 differences can produce extra or missing peers. Use code/QR pairing as a fallback. Radar positions are a layout, not distance or location.

You can rename the anonymous device and turn **Visible** off. A list contains at most 24 available peers, excludes busy/hidden devices and expires presence after 45 seconds without a 15-second heartbeat. Only the device you tap receives your request, and **it must accept**; a network hint never grants room membership. Names/kinds/ephemeral device IDs stay in memory and no IP is included in peer lists. A nickname and visibility preference are stored locally in your browser; default names are anonymous.

For mobile testing, keep ngrok running in one terminal:

```powershell
ngrok http http://127.0.0.1:8080
```

In another, stop the old app, set the exact HTTPS forwarding URL, then restart:

```powershell
$env:PUBLIC_ORIGIN='https://YOUR-NAME.ngrok-free.dev'
go run ./cmd
```

Open that same URL on both devices. Known ngrok domains automatically trust only the local agent hop and use the last X-Forwarded-For address, as ngrok appends its authentic value. Custom domains/other proxy chains require correctly configured trusted hops and header handling. Existing MAX_* environment variables override the new defaults; remove old values if you still see smaller limits. A tunnel exposes signaling, not a TURN relay.

## Policy

Defaults are now **100 MiB per file, 500 MiB per room, up to 20 files**, raised at the user’s request. Set smaller values when testing constrained devices; for example:

```powershell
$env:MAX_FILE_BYTES='26214400'
$env:MAX_BATCH_BYTES='104857600'
$env:MAX_FILES='10'
go run ./cmd
```

Peers negotiate the lower limits. Rejected/cancelled offers consume declared room budgets. The receiver retains only its current file and must release it before the next offer. Maximum configurable policy is 20 files, 100 MiB/file, 500 MiB/room. Sender hashing reads 1 MiB slices, and receiver hashing updates as chunks arrive; neither hashes another whole-file buffer. The receiver still needs memory for one file and its downloadable Blob.

| Variable | Default / purpose |
|---|---|
| `LISTEN_ADDR` | `127.0.0.1:8080`; container uses `0.0.0.0:8080` |
| `PORT` | Optional platform override, listening on `0.0.0.0:PORT` |
| `PUBLIC_ORIGIN` | `http://localhost:8080`; exact origin, no trailing slash; public HTTPS required |
| `ADMIN_ADDR` | `127.0.0.1:9090`; private JSON `GET /metrics` |
| `TRUSTED_PROXIES` | Explicit trusted proxy CIDRs; only loopback is auto-trusted for known canonical ngrok domains |
| `PROXY_IP_HEADER` | `X-Real-IP`; ngrok uses final XFF; Render selects canonical `CF-Connecting-IP` from managed ingress |
| `STUN_URLS`, `TURN_URLS` | Empty; comma-separated configured STUN/TURN URLs |
| `TURN_SECRET_FILE` | Preferred signing secret file; alternative `TURN_SECRET`, ≥32 bytes |
| `MAX_ROOMS`, `MAX_CONNECTIONS`, `MAX_PER_IP` | 100, 200, 10 |
| `MAX_FILE_BYTES`, `MAX_BATCH_BYTES`, `MAX_FILES` | 104857600, 524288000, 20 |

Rooms expire after 10 minutes idle or 60 minutes absolute; pending approval has 30 seconds. Active transfers send a bounded activity report. Without configured STUN/TURN, only known working direct routes should be expected. **Use relay only** requires configured TURN. Leaving a room does not revoke already-issued TURN credentials immediately.

## Verify

```powershell
go test ./... -count=1
go vet ./...
go test -race ./... -count=1
npm ci --ignore-scripts
npm test
npx playwright install chromium
npm run test:e2e
```

Browser tests own a Go server at localhost:8787 and a test-only reverse proxy at localhost:8786. They use real WebRTC and independently hash actual downloaded files. Synthetic per-test IPs are supplied through the test-only trusted loopback proxy to keep real rate limits active. Chromium automation does not certify Safari, Firefox or phones.

## Free hosted demo on Render

`render.yaml` declares one free Docker web service. Push the current repo to GitHub, then use Render **New > Blueprint** and select it. Render supplies the HTTPS URL and PORT; the app automatically uses RENDER_EXTERNAL_URL as its allowed origin unless PUBLIC_ORIGIN explicitly overrides it. Do not reuse the ngrok PUBLIC_ORIGIN on Render.

Cloudflare STUN is included; TURN is not provisioned. The free service can sleep/restart and loses temporary rooms. Radar uses the canonical client-IP header only from configured managed ingress; missing/unexpected forwarding hides discovery instead of grouping all visitors together. Local tests cover this integration; verify actual headers, WebSockets and two-device behavior after deployment. Full steps and current limitations are in `deploy/RENDER.md`.

## Deploy and privacy

Follow `deploy/RUNBOOK.md`. Local Docker without `.env`: `docker compose up --build -d`, then open **http://localhost**. Public deployment needs actual VM/DNS/HTTPS configuration. Add `compose.turn.yaml` only with the final secret, Coturn config and certificates. The manual release workflow publishes the tested revision as an immutable image digest; no hosting resources are provisioned automatically.

The app server sees pairing/network signaling metadata, but never receives filenames, hashes or file contents. TURN sees encrypted traffic timing, volume and addresses. The matching phrase prevents accidental pairing; it is not identity verification against a compromised frontend/signaling service.

Private metrics contain coarse counts only and reset on restart. A bounded per-room ledger deduplicates observations; receiver completion overrides unconfirmed sender failure. Accepted transfers without outcomes become `unknown` at room close. Show finalized `completed / accepted` with unknown and pending separately. Missing/false client observations can bias results. No room/event IDs remain after aggregation. No accounts, background guarantee, resume or server file fallback is provided.

Runtime code: `internal/signaling`, `internal/router`, `web/{peer,transfer,codec,channel}.js`. `PROTOCOL.md` documents the `ready_next` extension used to coordinate download release. QR and incremental hash provenance/licenses are in `web/vendor/README.md`.
