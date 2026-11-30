# droppod progress tracker

Last review update: 1 December 2026. Application status: **Days 1–3 and Day 4A complete. Day 4B tracked shutdown is next.**

## How to use this tracker

After each session, fill one log row. Check implementation after acceptance behavior passes. Record concept checks separately; the user requested skipping questions for Day 2. Ask for a review with the diff and evidence; we will update this file together when you return. No background monitoring or automatic future update is configured.

Assistance levels: 1 conceptual → 2 hints → 3 pseudocode/partial examples → 4 walkthrough of the blocked component. Choose the level that helps you learn. If a concept is unclear, add a short exercise and repeat the session instead of checking it off.

## Preparation

- [x] Inspect workspace: no existing application or `.git` found.
- [x] Read pasted brief and create seven planning documents.
- [x] Find Go, Git, Docker, Node and Python command executables.
- [ ] Verify tool versions and Docker readiness when needed.
- [ ] Complete initial understanding check in LEARNING_GUIDE.
- [ ] Initialize repository/module yourself during Day 1.

## Milestone evidence

| Phase | Implementation accepted | Concepts explained | Evidence/commit | Remaining blocker |
|---|---|---|---|---|
| 1 Setup/HTTP/DOM | [x] | Day 1 discussed; Day 2 questions skipped | Tests/vet pass; prior browser click verified | None for implementation |
| 2 WS lifecycle | Day 3 complete; Day 4 pending | Not independently assessed | WS reply/rejection tests pass; UI overwrite removed | Day 4 ownership, cancellation and shutdown |
| 3 Rooms/pairing | [ ] | [ ] | — | Depends on phase 2 |
| 4 WebRTC/ICE | [ ] | [ ] | — | Depends on phase 3 |
| 5 Direct text | [ ] | [ ] | — | Depends on phase 4 |
| 6 Small file/consent | [ ] | [ ] | — | Depends on phase 5 |
| 7 Chunking/pressure/progress | [ ] | [ ] | — | Depends on phase 6 |
| 8 Failure/security | [ ] | [ ] | — | Depends on phase 7 |
| 9 Responsive UI/QR | [ ] | [ ] | — | Preview UI first; QR extension |
| 10 Deploy/test/monitor | [ ] | [ ] | — | Preview then full-MVP gates |
| 11 Launch/feedback | [ ] | [ ] | — | Release evidence required |

Table checkboxes are status markers; the daily lists below use Markdown task lists for easy editing.

## First 21 sessions

- [x] Day 1 — Health handler and tests; header timing/default status/concurrency discussed.
- [x] Day 2 — Served page, button and stylesheet verified; concept questions skipped at user request.
- [x] Day 3 — Bounded WebSocket text replies, browser status handling and rejection tests accepted.
- [ ] Day 4 — Cancellation/queues/shutdown; show cleanup.
- [x] Day 4A — Application cancellation and connection isolation implemented and tested.
- [ ] Day 4B — Tracked shutdown and process signals.
- [ ] Day 4C — Bounded queues and reader/writer ownership.
- [ ] Day 5 — Secure codes/store/expiry exercises.
- [ ] Day 6 — Atomic two-peer create/join and tests.
- [ ] Day 7 — Host confirmation, consumed codes, limits, cleanup.
- [ ] Day 8 — Manual local offer/answer exercise.
- [ ] Day 9 — WS-signaled browser connection.
- [ ] Day 10 — Early ICE, attempt binding and timeout.
- [ ] Day 11 — Direct text demonstration.
- [ ] Day 12 — Metadata and explicit file consent.
- [ ] Day 13 — Tiny byte-identical file and download.
- [ ] Day 14 — Chunk codec and capped receiver.
- [ ] Day 15 — Cancellable backpressure and ACK progress.
- [ ] Day 16 — Cancel/failure cleanup and honest terminal states.
- [ ] Day 17 — Basic responsive/keyboard UI.
- [ ] Day 18 — Go/JS/integration/race checks.
- [ ] Day 19 — Local Docker/Caddy configuration.
- [ ] Day 20 — HTTPS/WSS preview and direct device test.
- [ ] Day 21 — Review/reserve, preview feedback and limitation notice.

## Full-MVP extension sessions

- [ ] 22 — ICE route/Coturn configuration exercise.
- [ ] 23 — Public relay networking.
- [ ] 24 — Time-limited credential generator and vectors.
- [ ] 25 — Paired-only bounded issuance.
- [ ] 26 — Forced relay and invalid credentials.
- [ ] 27 — Different networks and TCP/TLS checks.
- [ ] 28 — Pairing/expiry/abuse test expansion.
- [ ] 29 — Relay destination restrictions/quotas/logs.
- [ ] 30 — SHA-256 verification.
- [ ] 31 — Mobile memory measurement and cap decision.
- [ ] 32 — Sequential per-file consent queue.
- [ ] 33 — Batch count/byte limits and cleanup.
- [ ] 34 — Speed/ETA from ACKs.
- [ ] 35 — Stall/consent/ACK/grace deadlines.
- [ ] 36 — Malformed traffic and terminal-state races.
- [ ] 37 — Repeated teardown/fresh-room recovery.
- [ ] 38 — Guest QR rendering.
- [ ] 39 — Fragment parsing/removal and invite lifecycle.
- [ ] 40 — Actual mobile UX/keyboard/drag-drop.
- [ ] 41 — Real-browser integration checks.
- [ ] 42 — Bounded signaling load evidence.
- [ ] 43 — Aggregate event schema/privacy copy.
- [ ] 44 — Dedup/counters/persistence.
- [ ] 45 — Release workflow and rollback drill.
- [ ] 46 — Device/network/security release matrix.
- [ ] 47 — Tester round and evidence.
- [ ] 48 — Verified blocker fix and regression.
- [ ] 49 — Full launch gate and measured demo.
- [ ] 50–60 reserve — Record actual repeated sessions individually below; no extra features required.

## Concepts I can explain and apply

### Networking

- [ ] TCP versus UDP and what reliability means.
- [ ] HTTP versus persistent WebSocket messages.
- [ ] Signaling versus peer-to-peer data path.
- [ ] Private/public addresses and NAT.
- [ ] STUN discovery versus TURN relay.
- [ ] ICE candidates, route selection and early-candidate queue.
- [ ] Local/remote SDP offer/answer and fixed offerer.
- [ ] Data-channel open/reliable/ordered behavior.

### Go backend

- [ ] Modules, handlers, errors and table tests.
- [ ] WS upgrade, reading control frames and lifecycle.
- [ ] Concurrent clients and bounded queues.
- [ ] Goroutine ownership, context cancellation and waiting.
- [ ] Mutex-protected room invariants and snapshots.
- [ ] Shutdown of upgraded sockets.
- [ ] Secure randomness/collision handling/leading zeros.
- [ ] Fake-clock expiration and absolute/idle TTL.
- [ ] Rate limits, bounded IP maps and trusted proxy extraction.
- [ ] Sanitized structured logs and safe error messages.

### Frontend

- [ ] Semantic HTML, labels and basic CSS responsiveness.
- [ ] DOM, event listeners and `textContent`.
- [ ] Promises, async/await and error handling.
- [ ] Browser WebSocket events.
- [ ] RTCPeerConnection and data-channel events.
- [ ] File, Blob, object URLs and explicit downloads.
- [ ] ArrayBuffer, typed arrays and DataView.
- [ ] File input and drag/drop enhancement.
- [ ] QR fragment token lifecycle.

### File transfer

- [ ] Metadata versus file bytes and receiver consent.
- [ ] Binary framing, offsets, length validation.
- [ ] Chunking and exact reassembly, including empty file.
- [ ] Outgoing pressure versus receiver memory limits.
- [ ] Cancellable watermark wait without a missed event.
- [ ] Transfer state/terminal races/idempotent cleanup.
- [ ] ACKed progress, smoothed speed and ETA.
- [ ] SHA-256 integrity versus identity/encryption.
- [ ] Sequential batch budgets and download resource release.
- [ ] Browser memory/storage/background limitations.

### Production

- [ ] Unit, integration, browser and actual-device testing.
- [ ] What race detection/load tests can and cannot prove.
- [ ] DNS, HTTPS/WSS and origin validation.
- [ ] TURN authentication, credentials, quotas and relay ports.
- [ ] Hijack/guessing/abuse prevention and trust boundaries.
- [ ] Docker/Compose/Caddy and secret handling.
- [ ] CI versus CD, immutable images and rollback.
- [ ] Aggregate metrics, deduplication and honest denominators.
- [ ] Infrastructure/egress budgets and privacy retention.

## Release checklists

**Experimental preview**

- [ ] TESTING preview gate passes with date/version evidence.
- [ ] 1 MiB/single-file/direct-only/foreground limits visible.
- [ ] No claim that TURN, QR, mobile matrix or full MVP is complete.
- [ ] HTTPS/WSS and actual two-device direct transfer verified.

**Full MVP**

- [ ] Authenticated TURN/forced relay/different-network evidence.
- [ ] QR pairing and per-file consent across multiple files.
- [ ] Bounded chunks/queues/batches, hashes and ACK completion.
- [ ] Failure/cancel/expiry/abuse/cleanup tests pass.
- [ ] Required real browser/OS/network matrix completed.
- [ ] CI/CD, rollback, TLS renewal, private diagnostics.
- [ ] Aggregate metrics, privacy copy, retention and budget alerts.
- [ ] Known issues recorded; no open security/data-corruption blocker.
- [ ] Portfolio claims based only on actual measurements.

## Session and review log

| Date/session | Attempted task | What I can explain | Checks and evidence | Help level | Next small step |
|---|---|---|---|---|---|
| Day 1 follow-up | Correct health Content-Type, exact response bodies and localhost binding verified | Header commit timing, implicit 200 and concurrent handler/mutex reasoning checked in chat | `go test ./...` and `go vet ./...` pass; `gofmt -l cmd internal` returns no files | Level 2 review | Add the missing health Content-Type assertion; then start Day 2 |

| 29 November 2026 / Day 2 review | Embedded HTML/JS, explicit page routes and route tests | DOM/module/event explanation pending | Go tests/vet pass, formatting clean; browser Upload click changes Not connected to Button clicked | Level 2 review | Wire stylesheet; assert health Content-Type; explain module timing and textContent |

| 29 November 2026 / Days 1–2 completion | Existing stylesheet wiring retained; added visible CSS and health header assertion; CSS test checks actual content | Day 2 questions skipped at user request | Go tests/vet pass; formatting clean; click behavior verified in prior review | Targeted implementation requested | Day 3 WS echo |

| 30 November 2026 / Day 3 review | WebSocket handler and browser events implemented | Not assessed this review | Existing tests/vet pass; temporary real WS probes: static Hello Client then normal close, binary accepted, 1025-byte input rejected with 1009; bad handshake response has extra JSON | Level 2 review | Persistent text echo, correct WS-only error handling, bounded write context, HTTPS scheme and connected UI; add permanent WS tests |

| 30 November 2026 / Day 3 second review | Loop and HTTPS scheme corrected; Send controls added | Not assessed | Existing tests pass; vet detects cancel leak; repeated messages both receive static Hello Client; binary ignored rather than closed; oversize still 1009; HTTP writes still occur after hijack | Level 3 targeted hints | Fix input ID/value/declaration; echo payload; fix context/error branches; add permanent WS tests |

| 30 November 2026 / Day 3 third review | HTTP error writes removed; connection context moved outside loop; bounded child write added | Not assessed | Existing tests/vet pass; format still pending; probes still return static Hello Client and binary receives no explicit rejection | Level 3 targeted hints | Echo payload and fix unchanged browser input handler; explicitly reject binary; visible states and permanent tests still pending |

| 30 November 2026 / Day 3 fourth review | JS ID/value/declaration fixed; write cancellation/error exit fixed; response now includes received text | Not assessed | Tests/vet pass; real WS sends first/second and gets Client sent: first/second on one connection; handler formatting pending | Level 2 review | Explicit binary rejection, visible states/Send disabling, two-minute lifetime, payload-log removal and permanent WS tests |

| 30 November 2026 / Day 3 test guidance | Binary rejection, two-minute lifetime and payload-log removal implemented; WS test started | Test guidance requested | Full tests/vet blocked by unused testCases; isolated actual-router tests pass repeated prefixed replies, binary 1003 and oversize 1009 | Level 3 guided test example | Finish typed WS test table, use CloseNow cleanup, fix disabled typo/status overwrite and format |

| 30 November 2026 / Day 3 acceptance review | Permanent repeated-response and binary/oversize rejection tests implemented; disabled typo fixed | Questions optional | Uncached full Go suite passes, vet passes, formatting clean | Review | Remove Upload status overwrite; remaining test cleanup is optional |

| 30 November 2026 / Day 3 complete | Verified obsolete Upload status listener removed | No additional quiz | Previous full suite/vet/format checks passed; focused source check confirms final UI fix | Review | Day 4 connection ownership and cleanup |

| 30 November 2026 / Day 4A review | NewHandler/appCtx wired through main, router and existing tests; read limit moved outside loop | Not assessed | Full suite/vet/format pass; temporary router probes verify root cancellation, sibling isolation and separate-root survival | Level 2 review | Derive write context from connection ctx; add permanent cancellation/isolation tests |

| 1 December 2026 / Day 4A second review | Write context now correctly derives from connection ctx; permanent stop/isolation tests added | Cancellation scope discussed in chat | Full tests/vet pass; ws_test.go formatting pending; error paths can log/return or skip assertions without failing tests | Level 3 targeted test correction | Use Fatalf for Write/Read errors and explicitly assert text type in both new tests |

| 1 December 2026 / Day 4A accepted | Parent context hierarchy and explicit test type/read assertions verified | Cancellation scope discussed | Full uncached suite and vet pass; formatting clean | Review | Day 4B; optional explicit write-error assertion remains in isolation test |

## Decisions and measurements

| Date | Decision/observation | Evidence | Follow-up |
|---|---|---|---|
| Day 1 review | Chi router on net/http; one process and in-memory rooms remain planned | Existing implementation uses Chi; an allowed choice in the brief | Keep Chi; no router rewrite needed |
| Planning | Preview 1 MiB; MVP proposed 10 MiB/file and 20 MiB/batch | Conservative design choice, not measured compatibility | Measure actual mobile memory before raising cap |
| Planning | Full MVP target 55–60 sessions with reserve | Learning and test scope estimate | Adjust to actual session log |

## Current challenge

Day 4A accepted: application cancellation test validates both connections before cancelling and confirms closure with independent live client context; isolation test closes one client and explicitly validates the other still replies. Correct context parent hierarchy. Full uncached suite, vet and formatting pass. Phase 2/Day 4 remain in progress for 4B and 4C.

Optional diagnostic cleanup: explicitly check ws2.Write error in TestOneClientStopped; remove redundant returns after Fatalf and duplicate rejection assertion. These do not block 4A acceptance because the isolated-client successful Read/type/body assertions now enforce the observable behavior. No application source changed in acceptance review. Next session: 4B, tracked connection shutdown and process signals.
