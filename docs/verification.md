# Verification · 2 December 2026

Full implementation was requested in place of the guided daily exercises. Results below describe this local working tree, based on commit `6848cac` with uncommitted implementation changes. No code was pushed, no infrastructure was provisioned and no public release was made.

| Check | Observed result |
|---|---|
| Go unit / HTTP / real WebSocket tests | PASS: room creation/approval, consumed invite, fixed roles, SDP/ICE routing, stale attempts, origin, binary/oversize/schema rejection, expiry, rates, caps and shutdown |
| Go race detector | PASS: `go test -race ./... -count=1` on Windows amd64 with the available MinGW compiler |
| Go vet | PASS |
| Bounded signaling load | PASS: 25 paired rooms / 50 real WebSocket connections; all tracked rooms/connections removed on shutdown |
| Random code policy | PASS: leading zeros, bounded collision retries and randomness failure |
| Slow-client queue | PASS: overflow cancels the slow connection without blocking a healthy queue |
| TURN credential logic | PASS: independent HMAC vector, paired-only issuance, issuance throttle/cap; live Coturn not exercised |
| Metrics | PASS: bounded/deduplicated observations; receiver completion precedence and room finalization |
| Node unit/state tests | PASS: 18 tests, including binary boundaries, byte equality, checksum corruption, consent, backpressure, batch/release behavior and cancellation races |
| Chromium real WebRTC | PASS: 7 browser tests; empty/binary/16 KiB/16 KiB+1/1 MiB/10 MiB downloaded fixtures match independent SHA-256; sequential explicit release, invite retry/fragment removal, decline, cap+1 rejection, safe filename text, cancel/reuse and peer loss |
| File-data separation | PASS: browser test observes outbound WS messages and finds no fixture filenames, file-offer messages or file digests |
| Responsive layout | PASS: browser assertion at 390×844; visual review in the app browser; critical controls remain readable |
| Build | PASS: native Windows amd64 executable and CGO-free Linux amd64 cross-build |
| Packaged executable smoke | PASS: health, embedded page, default policy and security header; terminal Ctrl+C with two real WS protocol clients closed both and printed shutdown_complete without hanging |
| Compose configuration | PASS: base and TURN overlay `config --quiet`, with a placeholder TURN URL for interpolation; this is schema validation only |
| Deployment scripts | PASS: shell syntax and mocked success/rollback/invalid-image tests; no real VM used |
| Container build / container smoke | NOT RUN: Docker daemon unavailable; automatic approval review blocked starting Docker Desktop with a policy-blocked result |
| HTTPS / production WSS / live TURN / physical devices | NOT RUN: requires the deployment and device matrix in `release-checklist.md` |

The 10 MiB Chromium fixture is a local correctness check, not a mobile memory/network benchmark. At the user request, defaults are now 100 MiB/file, 500 MiB/room and 20 files. A separate bounded-buffer transfer-engine test sends an entire 100 MiB file, verifies it and hashes the generated download independently; a 100 MiB checksum test proves 1 MiB slice reads. This is not a physical-device memory or 100 MiB WebRTC browser claim.

## Implementation decisions

Rooms, rate buckets, TURN issuance and the bounded metric ledger live under one signaling owner and mutex. State-transition deliveries are ordered separately, enqueued without socket writes under the state lock. Each connection has one reader, one bounded queue and one writer; cancellation ends both loops before unregistering. One sweep handles expiration.

The frontend now has a minimal radar with live device nodes, editable anonymous names, visibility, request/accept UI and a collapsed code/QR fallback. Discovery unit tests cover group isolation, trusted final-XFF extraction (including ngrok origin handling), hidden/stale/busy devices, request races, pending ownership and bounded lists. Browser tests use a separate trusted proxy to assign fixture network addresses to real WS handshakes and verify visible/isolated networks, consent, transfer, opt-out and disconnect. The frontend has separate signaling, peer, transfer, codec and buffer modules. SHA-256 is always required. `ready_next` and `cancel_ack` are documented v1 control extensions: the first protects a pending download, the second drains already-in-flight bytes after receiver cancellation. No resume, server file fallback or automatic download execution is implemented.

The original temporary echo tests were replaced with protocol/lifecycle tests rather than leaving a second public echo behavior. Standard `net/http` routing replaces the unused Chi dependency. Runtime dependencies are pinned in Go sums; frontend test dependencies in the npm lock; QR code is vendored with its license; deployment images/actions are pinned by digest/SHA.

## Remaining evidence

Follow `release-checklist.md` and `deploy/RUNBOOK.md`: real Linux container operation, public DNS/TLS/WSS, forced TURN across networks, invalid/expired credentials against Coturn, forbidden relay destinations, actual mobile/Safari/Firefox behavior, certificate/secret rotation, billing alerts and external rollback. The earlier user-performed browser-tab Ctrl+C check was never confirmed. This build instead passed an automated Windows terminal Ctrl+C smoke with two real protocol clients; a manual physical-device/browser matrix is still not claimed.

## Render preparation

Added a `plan: free` Blueprint, platform-provided origin fallback, PORT-aware Docker health check and Render-specific canonical client-IP handling. Go tests/vet/race pass, including explicit origin/proxy overrides, ignored spoofed XFF, invalid/missing edge headers and untrusted hops. No Render resources were created and no live Render deployment is claimed; image build and ingress behavior still need deployment verification.
