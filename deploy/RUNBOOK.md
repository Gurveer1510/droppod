# Deploy and roll back

Prepared configuration, not deployment evidence. Use one Linux VM with public UDP/TCP networking. Keep signaling to one instance because rooms and socket delivery are in memory.

## HTTPS app

1. Configure real web/TURN DNS. Only add AAAA when IPv6 routing works.
2. Install Docker Engine/Compose. Restrict SSH to management sources. Allow web TCP 80/443 and optional UDP 443.
3. Copy `.env.example` to ignored `.env`; set real `DOMAIN` and exact HTTPS `PUBLIC_ORIGIN`.
4. Run `docker compose config --quiet`, `docker compose build`, `docker compose up -d`.
5. Verify external HTTPS/WSS and a two-device file/hash smoke. Confirm ports 8080/9090 are not public.

Go trusts only Caddy's fixed internal IP for its overwritten `X-Real-IP`; change both subnet/proxy configuration together. Never trust internet-supplied forwarded identities. No Caddy access log is configured. Review HSTS separately after TLS works. Access metrics privately inside the app container with `wget -qO- http://127.0.0.1:9090/metrics`.

## Coturn

1. Generate ≥32 random secret bytes on the VM (e.g. `openssl rand -hex 32`). Put exact matching bytes in ignored `secrets/turn-secret` and the `static-auth-secret` field of ignored `deploy/turnserver.conf`, copied from the example. Restrict permissions; never print real configuration in CI.
2. Set final public/listening/relay addresses, realm and any NAT `external-ip=PUBLIC/PRIVATE` mapping. Add denial of the VM's own public IPs/management destinations to the private/link-local/multicast IPv4/IPv6 rules.
3. Provision valid TURN-hostname certificates in `secrets/turn-tls/{fullchain.pem,privkey.pem}`. The app and TURN share group 10001: on Linux use group-readable, non-world-readable secret/config/key files owned by that group (for example root:10001, mode 0640). App UID 10001 and Coturn UID 65534 run without root. The TURN preflight rejects placeholders, mismatched/short secrets and unreadable TLS files. Test renewal/restart. Web TLS does not configure TURN TLS.
4. Set `TURN_URLS`. Run `docker compose -f compose.yaml -f compose.turn.yaml config --quiet`, then start that same configuration. Linux host networking is intentional.
5. Open TCP/UDP 3478, TCP 5349 and UDP 49160–49200 in both host/cloud firewalls. Validate actual external reachability.
6. Pair with **Use relay only** checked on both devices. Verify a relay route and matching downloaded hash. Test valid, invalid and expired credentials; unauthorized issuance; denied IPv4/IPv6 destinations; quotas; UDP, TURN over TCP and TURN TLS separately.

`no-tcp-relay` disables RFC6062 relay endpoints, not client-to-TURN TCP/TLS transport. Port 5349 may still be blocked on restrictive networks; conventional TURN TLS 443 alongside web 443 needs a separate IP/host. Credentials last 75 minutes and cannot be instantly recalled on room close. Coturn quotas, bandwidth caps and provider budget alerts are required independently of app file limits. Test shared-secret rotation and certificate renewal in staging.

## Immutable release

CI runs Go tests/vet/race, JS tests, real Chromium flows and image smoke. After pushing reviewed code, run **Release image** manually on the intended revision. It repeats checks and records the immutable GHCR digest. Configure registry visibility/authentication before deployment.

Set that digest as `APP_IMAGE` in `.env`, or run on the VM:

```sh
sh deploy/release.sh 'ghcr.io/account/repo@sha256:64_HEX_DIGEST'
```

Use `WITH_TURN=1` for the TURN overlay. The helper pulls the digest, replaces the app and checks internal health. On failure it restores the previous recorded digest. `.release-image` contains only an image reference and is ignored by Git. Restarts interrupt rooms; keep previous compatible config/image. Internal health is not external WSS/WebRTC validation: finish external transfer, forced-relay and rollback smokes and record actual evidence in `docs/measurements.md`.
