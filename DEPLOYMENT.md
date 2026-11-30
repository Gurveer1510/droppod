# droppod deployment plan

Planning date: 28 November 2026. Nothing has been provisioned, purchased, deployed or load-tested. The first HTTPS release is a direct-only experimental preview; full MVP adds authenticated TURN and the remaining release gates from [TESTING.md](TESTING.md).

## Small deployment architecture

Use one Linux VM with a public IP, Docker Engine/Compose, Caddy, Go, and eventually Coturn. Windows + VS Code + Docker Desktop remain your development environment. A VM with UDP networking is simpler for learning TURN than an HTTP-only hosting service.

```mermaid
flowchart TB
    Internet[Browser devices] -->|TCP 443 HTTPS/WSS| Caddy
    Caddy -->|Private container network 8080| Go[Go app and static frontend]
    Internet -->|UDP/TCP 3478; TLS TCP 5349| Turn[Coturn]
    Internet <-->|UDP relay port range| Turn
    Go --> Rooms[Ephemeral in-memory rooms]
    Go --> Aggregates[Optional fixed-label aggregate snapshot]
    Caddy --> Certs[Persistent certificate volume]
```

Direct transfers bypass the VM data path. Relay transfers consume VM network capacity; they remain encrypted in transit and are not permanently stored by the app. TURN, reverse-proxy and host logs still need careful configuration to avoid sensitive metadata retention.

## Ports, names and TLS

| Port | Public exposure | Purpose |
|---|---|---|
| TCP 22 | Restrict to your management source/VPN | SSH with keys |
| TCP 80 | Public when using HTTP challenge/redirect | Caddy ACME and redirect |
| TCP 443 | Public | HTTPS/WSS application |
| TCP/UDP 3478 | Public for full MVP | STUN/TURN |
| TCP 5349 | Public for full MVP | TURN over TLS |
| UDP 49160–49200 | Public for full MVP, example bounded range | Coturn media/data relay allocations; choose and load-test capacity |
| TCP 8080 | Private only | Go behind Caddy |
| Metrics/admin endpoint | Private only | Operations; no public diagnostics |

Set DNS A records for `droppod.example.com` and `turn.example.com` to your public address. These are placeholders, not owned domains. Add AAAA only when IPv6 routing/firewall is correct. If the VM is behind NAT, Coturn must advertise the real external address and correct internal mapping. DNS records alone do not make relay ports reachable.

Caddy handles the website's certificates and HTTPS given working DNS/challenge reachability and persistent certificate storage. See [Caddy automatic HTTPS](https://caddyserver.com/docs/automatic-https). Coturn TLS needs its own correctly provisioned certificate/key and renewal/reload process; configuring Caddy does not automatically configure TURN TLS. Treat certificate renewal as a tested operational task.

`turns:turn.example.com:5349?transport=tcp` provides a TLS relay option, but networks allowing only port 443 may still block it. On a single public IP, web TCP 443 and TURN TLS TCP 443 cannot both be bound conventionally. Add a separate TURN public IP/VM for TLS 443 if measured requirements justify it; do not casually introduce an untested multiplexing proxy. Basic Caddy HTTP reverse proxy does not forward TURN UDP/TCP as an HTTP path. Cross-network success is best effort even with TURN.

## Windows development to VM sequence

1. Check Go/Git locally. Start Docker Desktop with Linux containers/WSL 2 when the container milestone arrives; follow [Docker's Windows instructions](https://docs.docker.com/desktop/setup/install/windows-install/). Keep PowerShell commands separate from remote Linux commands.
2. Build and test Go/browser behavior before Docker. No database, upload volume or Redis required.
3. Create a multistage Dockerfile, pinned supported Go/base image versions, minimal runtime and non-root Go user. Either copy static assets to a known directory or embed them deliberately; test path behavior from the image. `.dockerignore` excludes `.git`, work, outputs, secrets and local artifacts.
4. Define Compose services and explicit limits/restart policies. Go is only on the internal network; Caddy exposes web ports. Coturn may use host networking on the production Linux VM to avoid a large NAT mapping; document its implications. Docker Desktop networking is not proof that production UDP works.
5. Create `.env.example` with placeholders and document required values. Never include the actual `.env`, shared secret, SSH key or private TLS key in Git, the image or browser assets.
6. After files exist, local PowerShell validation:

   ```powershell
   docker compose config --quiet
   docker compose build
   docker compose up -d
   docker compose ps
   docker compose logs --tail 50 app
   ```

   Check logs privately. `docker compose config` without `--quiet` can print interpolated secret values. Service names are proposed and must match the Compose file you write.
7. Choose a provider/region/budget and domain. Install Linux/Docker using the provider and [Docker Engine docs](https://docs.docker.com/engine/install/). Apply cloud firewall and OS firewall rules together; Docker port publishing may affect host firewall assumptions, so verify externally.
8. From Windows use `ssh deploy@YOUR_VM_IP` (replace the placeholder). Inside that SSH session, run Linux commands; do not paste Linux package-manager commands directly into PowerShell. Deploy the tested immutable image and nonsecret config, install secrets on the host using restrictive permissions, then start services.
9. Verify DNS, certificate, HTTPS/WSS and a real direct two-device transfer. Full MVP must additionally pass forced-relay and different-network tests. Check public reachability from outside the VM, not only from localhost.
10. Stop/restart Go intentionally: rooms disappear and clients get a clear fresh-room message. Roll back to the previous image digest and smoke-test it. Preserve Caddy certificate data; there are no server files to recover.

Tiny Caddy example to understand the proxy, not a complete production configuration:

```caddyfile
droppod.example.com {
    reverse_proxy app:8080
}
```

Add validated security headers, private endpoint restrictions and appropriate logging policy as part of implementation. A hostname/certificate/port problem must be fixed before public testing.

## TURN authentication and abuse limits

Use Coturn's shared-secret time-limited credential mechanism. The Go server knows the secret; a paired browser receives only expiring credentials. This is called TURN REST authentication in Coturn, but you implement credential issuance in Go—it does not mean you deploy a general public credential API. Follow the [Coturn manual](https://github.com/coturn/coturn/blob/master/man/man1/turnserver.1) and [maintained sample config](https://github.com/coturn/coturn/blob/master/examples/etc/turnserver.conf).

Proposed username: `<expiry-unix-seconds>:<random-nonidentifying-suffix>`. Password: Base64(HMAC-SHA1(shared secret, exact username bytes)). The SHA-1 here is Coturn's credential compatibility mechanism, separate from file SHA-256 integrity. Keep host clock synchronized. Proposed credential TTL is 75 minutes, covering the 60-minute absolute room lifetime plus margin. The client sees these short-lived credentials; that is normal. Never expose the static signing secret.

Issue only over a paired, authorized WS connection, at most twice per room member with throttling. Close-room policy does not instantly revoke issued credentials or existing relay allocations, so also set allocation/bandwidth quotas. Start with bounded per-user/global allocations (for example 2 per credential identity and 20 global) and a measured bandwidth ceiling. These are initial budgets, not asserted capacity; observe valid ICE behavior and adjust. Browser-enforced file caps alone cannot prevent a modified client from abusing a relay.

Configuration review includes: authentication enabled; stable realm; external/relay IP correct; explicit min/max relay ports; no multicast peers; denial of loopback, private, link-local, cloud metadata, management and other forbidden relay destinations for IPv4 **and** IPv6; bounded allocations and bandwidth; no publicly reachable admin interface; minimal logs; credentials/certs out of image. Read current Coturn address-rule syntax and test both denied and legitimate public peer destinations. Avoid copying an arbitrary sample configuration unchanged.

Test valid, invalid and expired credentials; paired-only issuance; forced relay; certificate renewal; secret rotation including overlap and existing allocations. Test 3478 UDP separately from TURN TCP/TLS. A UDP-only test does not validate restrictive-network fallback.

## Web and process security checklist

| Threat | Required control and evidence |
|---|---|
| Code guessing/session hijack | Secure code, short TTL, global/IP/room limits, host confirmation, consumed code/invite, server-bound roles |
| Cross-site WS abuse | Exact configured origin, explicit absent-Origin policy, no permissive wildcard; limits still apply to non-browser clients |
| Oversize/flood messages | Read limits, fixed schema/types, message rates, queues, ICE/room/connection/IP-bucket caps |
| XSS and malicious filenames | `textContent`, filename sanitization, no inline execution or automatic file preview; restrictive CSP |
| Leaked invitations | Fragment QR, immediate removal, no third-party analytics/scripts, no URL/body/SDP logging |
| Open relay/bill shock | Authenticated expiring TURN, paired-only issuance, quotas and independent usage alerts |
| TURN access to internal hosts | Deny forbidden IPv4/IPv6 peer destinations; test in owned lab |
| Secret compromise | Host secret files/secret store, least permissions, no secrets in Actions PR jobs or images |
| Resource leak/shutdown | Explicit tracked WS closure, cancelled loops, expiry, memory/queue/file limits |
| Untrusted forwarded IP | Trust proxy headers only from the private Caddy hop; configure canonical public origin separately |

Suggested web headers: CSP restricting scripts/styles/connect destinations to required origins, `frame-ancestors 'none'`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`. Introduce HSTS after HTTPS is proven and consider subdomain effects before enabling `includeSubDomains`. Bundle required frontend libraries; do not use a public CDN that adds secret-bearing navigation exposure or runtime supply-chain dependency. Test CSP against actual WS and blob-download behavior.

## CI/CD path

Start with CI only: checkout → Go setup from module version → `go mod download` → vet/tests/race/build → pure JS tests → browser integration once available → container build. Use Linux for race checks and commit dependency lock/sum files. Use [GitHub's Go workflow docs](https://docs.github.com/en/actions/tutorials/build-and-test-code/go), adapting outdated example Go versions to your supported installation.

For full MVP, add a release workflow triggered by a trusted tag or explicit dispatch after the checked revision. Publish immutable image tags/digests, then deploy exactly that digest through a restricted deployment account. Avoid building a different revision during deployment. Minimal workflow token permissions, pinned action commit SHAs, protected deployment secrets and separation from untrusted fork code follow [GitHub Actions secure-use guidance](https://docs.github.com/en/actions/reference/security/secure-use).

Keep the previous known-good image/config. If health/WS/transfer smoke fails, redeploy the previous digest, restore compatible nonsecret config, notify users of interrupted rooms and investigate. No automatic claim of zero-downtime deployment: a single in-memory instance intentionally interrupts active sessions during restart. A short maintenance notice is acceptable for this stage.

## Observability, privacy and retention

Expose a private health endpoint and aggregate snapshot/metrics endpoint. Public health can reveal only a fixed `ok` if used by infrastructure. Structured logs use time, severity, fixed event/reason, duration and counters. Avoid raw request URLs, bodies, file metadata, SDP, candidates, tokens, IPs and raw user agents. Use short random request correlation IDs only when necessary and never reuse them as analytics identifiers. Review Caddy and Coturn defaults too; application redaction alone is insufficient.

Initial retention choices: aggregate-only daily counts for 30 days; sanitized diagnostic logs for 7 days with rotation; no per-user histories, cookies, device identifiers or persistent client IDs. Transient in-memory rate limiting still processes IPs. Network services still observe IPs during operation. Say “aggregate usage statistics without file contents” rather than claiming all processing is anonymous.

Metrics: pairing attempts/confirmations, channel opens, accepted files, receiver-verified completions, cancellations, failure reasons, unresolved outcomes and direct/relay/unknown paths. Use PROTOCOL's fixed buckets and dedup rules, not room-ID labels. Persist only counts, optionally as an atomic small local snapshot on a restricted volume with daily reset/retention. If you keep counters purely in memory initially, clearly mark resets/deployment gaps; do not compare inconsistent windows. No database needed.

Alerts: process unhealthy, prolonged relay/connect failures, disk/log cap, VM memory near configured budget, relay egress allowance and provider billing budget. Suggested initial notifications at 50% and 80% of the selected bandwidth/spend allowance; alerts are not hard spend caps. Have a switch to stop issuing credentials/new rooms while investigating usage. Document that active TURN allocations may continue until their expiry/policy ends.

## Estimated cost, with assumptions

Costs below are planning estimates in USD, excluding tax, foreign-exchange effects and optional backups. Only provider figures explicitly cited are quoted prices; other lines are allowances to confirm before purchase. No INR conversion is assumed. Checked 28 November 2026; recheck checkout/region prices before paying.

| Item | Monthly planning amount | Basis |
|---|---|---|
| One VM, 1 GiB example | $6 | DigitalOcean lists a 1 GiB Basic plan with 1,000 GiB included transfer; illustrative choice, not measured droppod capacity |
| VM headroom option, 2 GiB | $12 instead of $6 | Listed plan with 2,000 GiB; choose based on observed memory and relay needs |
| Domain | Allow $10–25/year, about $0.83–2.08/month amortized | Budget assumption; registrar/TLD renewal quote required |
| TLS, Caddy, Go, Coturn | $0 software/license budget | Self-hosted open-source stack; VM bandwidth/operations still cost money |
| Optional backups/monitoring/second IP or TURN VM | Not included | Get provider quotes if selected |
| Egress beyond allowance | Usage-dependent | Verify current rate and accounting rules; never assume unlimited relay |

Provider reference: [DigitalOcean Droplet pricing](https://www.digitalocean.com/pricing/droplets). A small one-VM deployment therefore has a **rough fixed budget of $7–15/month** using the two example VM sizes plus domain amortization, before optional services/overage. This is arithmetic from assumptions, not a capacity recommendation.

Estimate relay use as:

```text
relay_egress_GiB ≈ total_transferred_file_GiB × relay_fraction × accounting_factor
overage_cost ≈ max(0, measured_billable_egress - included_allowance) × provider_rate
```

Example planning scenario, not observed usage: 1,000 transfers averaging 10 MiB with 50% relayed gives about 4.88 GiB of file payload delivered through a same-host relay path before protocol overhead/accounting. Same-server relay forwarding should not be assumed to bill both inbound and outbound identically. Extra relay hosts, multi-hop paths, retransmission, TLS/TCP and abuse alter usage. Reconcile actual server/provider counters using [provider bandwidth billing rules](https://docs.digitalocean.com/platform/billing/bandwidth/). Credentials permit arbitrary modified-client traffic, so genuine transfer counts do not bound total spend.

## Before calling it deployed

Complete TESTING's release gate, verify required device/network rows, review privacy wording, confirm bills/alerts, test cert renewal and rollback, and record date/version/config. If TURN or mobile evidence is missing, keep the preview label and its narrower compatibility claim. Public reachability alone is not product readiness.
