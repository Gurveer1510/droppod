# droppod testing and release gates

The test inventory below is the design checklist. Implemented checks now include Go unit/HTTP/WebSocket/concurrency tests, Node protocol/state tests and real Chromium WebRTC/download tests. See docs/verification.md for observed results and docs/release-checklist.md for remaining device/deployment gates. Local automation does not establish physical-device or WAN compatibility.

Use the policy values in [PROTOCOL.md](PROTOCOL.md). Correct bytes, explicit consent, bounded resources and honest failure states matter more than raw throughput. Tests should check behavior/invariants, not reproduce the implementation line for line.

## Layers and tools

| Layer | Tool/approach | Meaningful behaviors |
|---|---|---|
| Pure Go logic | Standard `testing`, table tests, injected time/randomness | Code formatting, collision handling, room invariants, limits and expiry |
| HTTP | `httptest` | Status/content type, routes, origin/upgrade rejection, health |
| WS integration | Real `coder/websocket` clients against `httptest.Server` | Pair, relay, reject spoofing, disconnect, slow clients and shutdown |
| Concurrency | Concurrent join/leave/expire tests plus race detector | At most two authorized members; maps/indexes consistent |
| Pure frontend logic | `node:test` or small browser assertion page first | Codec boundaries, state transitions, progress math, URL parsing |
| Browser integration | Playwright introduced in phase 10 | Actual negotiation, consent, download bytes, terminal UI |
| Physical devices | Manual controlled matrix | Safari/mobile lifecycle, download UX, cellular and relay behavior |
| Load | Small custom Go WS harness | Bounded rooms/queues/goroutines, limit behavior, no leaked resources |
| Deployment | External smoke test and rollback exercise | HTTPS/WSS, TURN, firewall, health, restart semantics |

Before using a new tool, read its maintained primary docs: [Go testing](https://pkg.go.dev/testing), [httptest](https://pkg.go.dev/net/http/httptest), [Node test runner](https://nodejs.org/api/test.html), [Playwright](https://playwright.dev/docs/intro). Do not build a frontend testing framework for Day 2's button.

## Day-to-day commands on Windows

Run these from the repository after the relevant files exist:

```powershell
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
```

Windows race support depends on architecture, CGO and a compatible C compiler. If that command fails due to toolchain availability, record it and run the required race job in Ubuntu GitHub Actions, rather than skipping concurrency checks. See the [official supported-platform requirements](https://go.dev/doc/articles/race_detector). Add frontend commands only after choosing the test layout, for example `node --test web/tests/codec.test.mjs`. If testing `.js` ES modules from Node, explicitly configure module type; browser `<script type="module">` alone does not configure Node.

Use a Linux CI job for vet, unit/integration and race tests. The workflow should fail on any check error. Browser integration can run in a separate job once implemented; real-device checks remain manual. Test only affected areas after a small fix unless new evidence warrants broader checks.

## Milestone test inventory

| Phase | Manual demonstration | Automated requirements | Acceptance gate |
|---|---|---|---|
| 1 | GET health, POST health, missing route; button click | Handler status, content type, exact body and wrong method | You explain request/response and all cases pass |
| 2 | Open/close two tabs; kill server | Echo, invalid JSON, oversize read, bounded writes, client teardown | No orphan connection/goroutine; readable close status |
| 3 | Code with zeros, host confirm/reject, third tab, expired code | Collision retry, simultaneous join, expired pending, stale index cleanup, limiter expiry | At most two authorized members; paired code consumed |
| 4 | Two tabs then two devices; observe channel open | Fixed-offerer authorization, description order, early/stale ICE, attempt deadlines | Channel or explicit timed failure; no silent endless connecting |
| 5 | Direct text with WS frame inspection | Send-before-open guard, parser and safe renderer behavior | Text uses channel and renders harmlessly |
| 6 | Accept/reject tiny text/image/binary/empty file | Pre-consent binary rejection, metadata and length validation | No payload before approval; downloaded bytes exact |
| 7 | Boundary sizes, slow receive, progress, queue wait | Header codec, max size, offset order, watermark race, abort waits, ACK math | Bounded producer and exact receipt; ACK gates success |
| 8 | Cancel both sides, network off, reload, peer close | Terminal-state races, duplicate cancel, timeout cleanup, unauthorized messages | No resurrection or retained partial buffer |
| 9 | Keyboard, small viewport, native-camera QR, phone download | Fragment parsing, guest token scope/expiry, name handling | Usable without drag/drop; QR needs host confirmation |
| 10 | HTTPS/WSS, forced TURN, restart, rollback | CI, credential vectors/auth/rate, metrics schema/dedup, smoke and bounded load | All production gates below verified |
| 11 | Clean-browser demo, feedback and accurate limits | Deployed smoke; metric denominator/dedup checks | Release claims match actual evidence |

## Detailed correctness cases

### Rooms and lifecycle

- Format exactly six decimal digits, including `000000`; random-generation failure does not create a room. Stub collisions to verify retry bound and eventual error.
- Join race: coordinate two goroutines with a barrier; only one obtains the pending slot. Confirmation consumes the room code/invite under the same lock that installs membership.
- Rejected/expired pending join cannot later be confirmed. Third client cannot send offer, answer, ICE, refresh, metrics or credential requests into the room.
- Test unrelated rooms simultaneously to prove no cross-room delivery. Client-selected `from`/room IDs never change server authority.
- Sweep idle/absolute deadlines with injected time, including boundary equality. Expiry closes active application state according to policy even if pings continue.
- Peer left, writer failure, read failure, queue full, handler shutdown and process shutdown all unregister exactly once. Teardown uses explicit wait groups/deadlines, not arbitrary sleeps.
- Idle/IP-bucket cap and room/connection cap remain bounded under rotating fake addresses. Configure trusted proxy IP extraction before testing real per-IP enforcement.

### Files and binary framing

Generate deterministic fixtures for 0, 1, 16383, 16384, 16385, 1 MiB, and the active policy cap. Test cap+1 rejection; after cap increases test 10 MiB and 20 MiB batch boundaries. Include same filename twice, Unicode, long names, invalid path-like names, misleading MIME, empty files and binary data containing zero bytes.

Reject truncated header, wrong magic/version/kind/reserved fields, payload length mismatch, empty nonzero-file chunk, inactive/reused transfer ID, duplicate chunk, skipped offset, integer overflow attempts, excess actual bytes, early/duplicate `file_end`, missing digest when negotiated and digest mismatch. Check no binary before `accept`, no accepted second active file, and no offered batch budget bypass after rejection/cancellation.

After download, compare size and SHA-256 externally (even before in-app hashes exist):

```powershell
Get-FileHash -Algorithm SHA256 -LiteralPath 'C:\path\to\original.bin'
Get-FileHash -Algorithm SHA256 -LiteralPath 'C:\path\to\downloaded.bin'
```

Do not use real sensitive files as public test fixtures. Empty-file SHA-256 is a valid digest; an empty file does not justify omitting completion verification.

### Pressure, cancellation and failure

Use a fake channel whose `bufferedAmount` you control. Check a wait that becomes eligible immediately after listener registration, an event that fired just before registration, abort while waiting, channel close while waiting, deadline expiration and send failure after a slice read. Every path settles and removes listeners/timers. Frame-inclusive queued bytes stay within the configured producer bound; distinguish browser/internal transport buffers from this application policy.

Cancel just before accept, during read, while pressure-paused, after last chunk, during digest and after completion. Repeated terminal events are harmless. One terminal result wins; late complete cannot turn cancelled into success. Cleanup should release partial parts and old URLs after their supported lifetime, and repeated transfers should not retain a growing list of file buffers.

Without TURN, a failure on a restrictive network is an expected preview limitation. With TURN, forced-relay failure is a full-MVP blocker. Brief ICE disconnection may recover inside the grace window; permanent failure must end honestly. No retransmission/resume machinery is required for the MVP.

### Consent, security and abuse

Try a disallowed browser origin, absent/malformed origin according to explicit policy, unpaired WS, guessed code, consumed QR token, host capability substitution, flood of joins, oversized JSON, unsupported version, unknown message fields, floods of ICE and binary after rejection. Use only your own endpoints and bounded traffic.

Confirm filenames render as text, no content is opened automatically, security headers work, WS/TURN credentials never enter logs, and private/local network destinations cannot be used as arbitrary TURN relay targets. Full TURN tests include invalid/expired credentials, issuance before pairing, issuance floods, quota exhaustion and credential rotation behavior. Short-lived credentials remain usable until their validity/allocation rules end; room closure cannot magically revoke all already-issued TURN use.

## Browser and network matrix

Record date, browser/OS versions, both endpoints, file size/count, direction, actual selected path, consent/download result, checksum, observed timing and outcome. No results are pre-filled.

| Endpoint A | Endpoint B | Minimum check | Status |
|---|---|---|---|
| Windows Chrome | Windows Edge | Tabs plus separate machines; small/boundary file | Not run |
| Windows Chrome | Windows Firefox | Real cross-engine negotiation/file correctness | Not run |
| Windows Chrome | Android Chrome | Wi-Fi and cellular, file picker/download | Not run |
| Windows Chrome | iOS Safari | Consent, empty/cap file, explicit download | Not run |
| macOS Safari | Windows Chrome | Safari desktop interoperability | Not run |
| Android Chrome | iOS Safari | Phone-to-phone on different networks | Not run |
| Any supported pair | Same pair, relay forced | Credentials, relay candidate selected, bytes verified | Not run |
| Any supported pair | Same pair, UDP blocked in controlled lab | TURN TCP/TLS where configured; fail clearly if inaccessible | Not run |

Also check IPv4, available IPv6, VPN, tab backgrounding, phone lock and Wi-Fi→cellular transition. Foreground-only behavior and fresh-room recovery are explicit limitations; background success is not required. Playwright WebKit is useful but does not replace testing actual iOS Safari. If hardware is unavailable, keep the status untested and request tester evidence; do not claim universal support or pass the full launch gate by assumption.

Browser DevTools HTTP throttling does not necessarily throttle WebRTC UDP. Use fake buffers for deterministic pressure tests, and a controlled router/Linux network impairment setup later for realistic latency/loss. Record that environment; no privileged network changes are necessary on your Windows machine for early milestones.

## Controlled load and performance

For the first signaling measurement, configure a smaller test cap and open 10, then 25 two-peer rooms against a local/staging instance. Keep below the deployment's configured budgets, send a bounded number of signaling messages, close everything and observe memory/client/goroutine counters returning near the baseline. Runtime caches mean exact memory equality is not expected; retained clients and monotonic resource growth are failures. Test configured-cap and cap+1 behavior separately.

Measure setup latency, negotiated path, ACKed throughput, terminal reason, process memory and cleanup delay. Keep direct-file traffic out of the Go server; relay load must be budgeted and measured separately. Choose success criteria before the run: no unauthorized routing, no crash/data race, no bypassed cap, bounded timeouts and no retained application clients after teardown. Do not invent a throughput target or support a user-capacity claim from a single small run.

## Metrics correctness and privacy

Full-MVP definitions:

- Pairing attempts, paired rooms and channel-open rooms have separate counters. A pairing failure is not a failed file transfer.
- Observed accepted file transfer is the success-rate denominator: receiver sends `file_accepted` with the offer's shared random event ID immediately on approval. Receiver-confirmed verification is completion. Persist aggregate `accepted`, `completed`, `cancelled`, `failed`, and `unknown` counts, not IDs. Missing acceptance reports can bias this measurement and must be disclosed.
- At room close/expiry, accepted but unresolved transfers become `unknown`; finalize terminal aggregates then. Compute confirmed completion as `completed / accepted` over finalized cohorts, and display pending rooms separately to avoid comparing incomplete and finalized windows. Display denominator, sample window and unresolved counts. Also show cancellation/failure separately. No rate for zero denominator.
- Deduplicate terminal reports from both peers using per-room ephemeral state, cap events at batch count, and handle duplicate/reordered report tests. After aggregation, discard IDs. Reports can be falsified or lost; label these approximate observations.
- Fixed label values only. Attempted filenames, user agents, IDs, IPs, SDP or arbitrary error strings in a metric payload are rejected. Never use room IDs as metric labels.

## Release gates

**Preview gate:** phases 1–8 behavior passes, small responsive UI works, 1 MiB cap and consent enforced, no known byte mismatch/resource leak, HTTPS/WSS works, basic origin/membership/rate checks pass, and direct-only/foreground/tested-browser limitations are visible. Publish an experimental preview only after an actual two-device direct test. It does not meet full MVP connectivity promises.

**Full-MVP gate:** all preview gates plus authenticated TURN and forced-relay test, QR with expiry/confirmation, sequential multiple files and batch limits, SHA-256 verification, speed/ETA correctness, required real-device matrix, bounded load/race checks, aggregate metrics/privacy review, budget alert, rollback/restart drill, and no unresolved security/data-loss blocker. Unsupported environments must be described; unavailable required device evidence postpones general cross-platform launch.

Use release evidence with pass/fail/not-run, actual date and version. Add only observed measurements to the portfolio. Passing tests does not prove all network configurations will work; the product must still expose failure/retry clearly.
