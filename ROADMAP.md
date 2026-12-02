# droppod development roadmap

Planning baseline: 28 November 2026. On 2 December the user changed from guided study sessions to full implementation. The application and deployment configuration are implemented; actual validation status is in docs/verification.md. The original sessions below remain a learning/reference path, not a current completion ledger or a claim that production/device release gates passed.

## Scope and pace

Twenty-one 60–90 minute sessions provide 21–31.5 hours. For someone learning browser development and WebRTC, that is a reasonable target for a **direct-connection preview**, not a reliable cross-network MVP. Repeat sessions whenever understanding or acceptance checks need more time. A working first version is more useful than racing through every feature.

| Release | Included | Explicit limits |
|---|---|---|
| First preview, sessions 1–21 | Two peers; six-digit pairing; host confirmation; direct text; one approved file; bounded chunking/backpressure; received-byte progress; cancellation; HTTPS; basic abuse limits | One file at a time, 1 MiB file cap; foreground tabs; tested desktop browsers and known working networks; no TURN, QR, multi-file queue, automatic recovery, or usage analytics yet. Connections can fail on restrictive networks. Label it experimental. |
| Full MVP, target sessions 22–49 plus 6–11 reserve sessions | Authenticated Coturn fallback; QR; sequential multi-file transfer; speed/ETA; integrity checks; mobile matrix; anonymous aggregate outcomes; CI/CD; public launch | Proposed 10 MiB per file and 20 MiB per batch, subject to device tests; two peers; no resume or background guarantee |
| Future, only after evidence | Streaming to disk where supported, larger files, resume, ICE restart, accessibility refinements, optional relay-only privacy mode | No Redis until multiple signaling instances actually require shared state and routing; no Kafka, Kubernetes, accounts, or server file storage |

The full MVP estimate is **55–60 sessions, about 55–90 hours including reserve**, not a promise. If your foundations need more time, extend it. Security, receiver consent, and byte correctness are release gates, never stretch features.

## How each day works

Use 10–15 minutes for one concept or exercise, 35–50 minutes for implementation, 10–15 minutes for verification, and 5–10 minutes to explain your result and commit. Optional videos can replace reading time; do not add a full lecture to a short coding session. Every numbered row below is one 60–90 minute session. If it runs over, stop at a demonstrable sub-step and continue next time.

Start at assistance Level 1: explain the behavior and try. After 15–20 unproductive minutes, request Level 2 hints. Request Level 3 pseudocode or a partial example when syntax or sequencing blocks you. Level 4 is a complete walkthrough of the **specific component**, followed by explaining and changing it yourself. These are help choices, not rewards. We will not advance a milestone until you can demonstrate its behavior and explain the central idea.

For a review, bring your diff, the command/browser steps used, expected versus actual behavior, a sanitized error, and your answer to the milestone question. Never paste secrets, SDP, or ICE dumps into public issues. I can review when you return; nothing here implies unattended review or automatic progress updates.

## Daily path to the first deployable preview

| Day | Phase | Small implementation task | Evidence to keep |
|---|---|---|---|
| 1 | 1 | Verify tools; initialize a local Git repo and Go module; write one `/healthz` handler | HTTP status/body and explanation of handler inputs |
| 2 | 1 | Serve an HTML page; add one button and JS event listener; use DevTools Network | One click changes text; no reload |
| 3 | 2 | Accept a same-origin WebSocket; echo one bounded text message | Browser open/message/close events |
| 4 | 2 | Add connection ownership, cancellation and bounded writes; close two tabs cleanly | No lingering clients after disconnect |
| 5 | 3 | Write pure code-generation and expiry exercises; create mutex-protected room store | Collision and fake-clock tests |
| 6 | 3 | Implement create/join messages and two-peer capacity under one lock | Third peer and simultaneous join rejected |
| 7 | 3 | Add host confirmation, per-connection role authorization, join rate limits and cleanup | Guess attempts limited; unapproved peer cannot signal |
| 8 | 4 | Make a local two-peer exercise with manually exchanged offer/answer | Explain each local/remote description |
| 9 | 4 | Relay offer, answer and ICE through authenticated room membership | Data channel opens between tabs |
| 10 | 4 | Queue early ICE; add negotiation deadlines and new-attempt reset | Delayed candidate works; stale one rejected |
| 11 | 5 | Send direct text on one reliable ordered data channel | Text never appears in WebSocket payloads |
| 12 | 6 | Read a selected file's metadata and tiny slice; offer/accept/reject over data channel | No bytes sent before approval |
| 13 | 6 | Transfer a file of at most 8 KiB, create Blob download | Original/downloaded SHA-256 match locally |
| 14 | 7 | Generalize to 16 KiB payload chunks, strict offset/size checks, 1 MiB cap | Boundary-size fixtures reproduce exactly |
| 15 | 7 | Implement high/low-water waits with close/cancel handling | Send loop stops growing its queue |
| 16 | 8 | Add cancellation, timeout, peer-loss behavior and terminal cleanup | Cancel frees receiver chunks; no false success |
| 17 | 9 | Add basic responsive form, explicit state labels and keyboard behavior | Usable narrow viewport; errors readable |
| 18 | 10 | Write Go integration tests and JS state/codec tests; run race detection in Linux CI | Invalid transitions, join race, shutdown covered |
| 19 | 10 | Create Docker image and Compose/Caddy setup locally; configure environment limits | Container health check and no secret in image |
| 20 | 10 | Deploy HTTPS preview to a chosen VM; verify WSS, origin, limits, firewall | Two-device direct test on known working networks |
| 21 | 11 | Reserve/review session, preview feedback and documented demo | Honest preview limits and reproducible demo; if checks fail, do not release |

The earliest point worth demonstrating is day 11 (direct text). Day 21 is a restricted experimental preview with explicit known limitations. It is not the cross-network product described in the full objective.

## Milestone instructions

Each milestone below defines its files, design prompts, implementation sequence, pitfalls, tests, acceptance gate and commit. Concepts, prerequisite exercises, documentation and videos are indexed by matching phase in [LEARNING_GUIDE.md](LEARNING_GUIDE.md). Message fields and limits live in [PROTOCOL.md](PROTOCOL.md); avoid inventing another protocol while coding.

### Phase 1 — Setup and networking fundamentals

**Objective/time:** An HTTP endpoint and browser page you can explain; days 1–2, 2–3 hours.

**Prerequisites/why:** A Go function, error, module, HTTP request/response, TCP connection, HTML element and JS event. HTTP lets the browser retrieve the page; JavaScript makes it interactive. UDP comes later when comparing WebRTC paths. Do not build your own TCP or UDP transport.

**Steps:** Verify tools using the Day 1 challenge below. Initialize Git/module, create a handler, and run it. Test a wrong method and an unknown path. On day 2 serve `web/index.html`, `styles.css`, and a module script; add a button that changes status via `textContent`. Read the HTTP request in DevTools. Separate URL paths from Windows filesystem paths.

**Files/design:** `cmd/droppod/main.go`, `internal/httpserver/health.go`, `health_test.go`, `web/index.html`, `web/app.js`, `web/styles.css`. Consider `Health(w http.ResponseWriter, r *http.Request)` and an `http.Server` with header timeouts. Choose standard `net/http`; Chi is optional later if routing becomes awkward.

**Mistakes/edges:** Running from the wrong directory, double-writing HTTP headers, using `file://`, port already occupied, accepting every method accidentally. Bind local exercises to `127.0.0.1` initially.

**Manual/automated:** `Invoke-WebRequest` GET and wrong-method requests; `httptest.NewRecorder` tests for body, content type, method and status. No DOM testing framework for the single button.

**Acceptance/question:** Page loads through Go, status changes on click, health test passes. What is the difference between the response body and a status code?

**Commit:** `chore: initialize droppod learning skeleton and health endpoint`

### Phase 2 — WebSocket server and two tabs

**Objective/time:** Two independent browser clients with observable lifecycle; days 3–4, 2–3 hours. A temporary echo is enough; room relay starts next phase.

**Prerequisites/why:** Upgrade handshake, persistent bidirectional messages, goroutines, contexts and JSON. A WebSocket stays open so the server can deliver a peer's signaling message without polling.

**Steps:** Add `coder/websocket`; echo a small validated message; inspect browser frames. Give each connection one reader and a bounded outbound queue with one writer. Define who cancels, closes and waits for each goroutine. Keep a reader running for control frames; ensure shutdown explicitly closes upgraded connections. See [library lifecycle documentation](https://pkg.go.dev/github.com/coder/websocket).

**Files/design:** `internal/signaling/{handler,client,message}.go`, `web/signaling.js`. Consider `Client{ID, Conn, Out, Cancel}` and `Run(ctx) error`. Prefer concrete structs; add an interface only for a real test seam. Derive the long-lived lifecycle deliberately rather than assuming a hijacked request context behaves like an ordinary handler.

**Mistakes/edges:** Concurrent readers, orphan writers, unbounded queues, assuming HTTP shutdown closes WebSockets, using an expired timeout context for later writes. On a full queue, close the slow client and cancel its room; never block the whole server.

**Manual/automated:** Connect/close both tabs, send malformed/oversized frames, stop the server. Integration test echo, close and slow-client timeout; assert clients unregister within a bounded wait.

**Acceptance/question:** Two clients work independently and cleanup is deterministic. Who owns stopping the writer if the reader fails?

**Commit:** `feat: add bounded WebSocket lifecycle and browser client`

### Phase 3 — Temporary rooms and pairing

**Objective/time:** Two authorized roles in an expiring room; days 5–7, 3–4.5 hours; strengthen abuse tests day 28.

**Prerequisites/why:** Maps, mutexes, timestamps, secure randomness, bearer capabilities and rate limiting. A map does not become safe just because each request has its own goroutine. A six-digit code is convenient and guessable; it cannot provide strong identity assurance.

**Steps:** Generate a uniformly random integer in `[0,1000000)` with `crypto/rand.Int`, format as six digits, then atomically check/insert with bounded collision retries. Exercise expiry with injected time. Add create/join, reserve one pending join slot, require host confirmation, then invalidate the pairing code. Bind roles to server-owned connection state. Limit attempts before looking up rooms; give generic unavailable errors. Add one cancellable sweep goroutine. See [secure randomness API](https://pkg.go.dev/crypto/rand).

**Files/design:** `internal/rooms/{store,code,store_test}.go`, `internal/limits/limiter.go`. Suggested `Store{mu sync.Mutex, rooms map[string]*Room, codes map[string]string}`, `Room{ID, HostID, GuestID, PendingID, CreatedAt, ExpiresAt}`, `Create(now)`, `RequestJoin(code, clientID, now)`, `Confirm(hostID, pendingID)`, `Leave(clientID)`, `Sweep(now)`. Keep map pointers private; return snapshots. No network write under the store mutex.

**Decisions/edges:** Exactly two peers; pending confirmation deadline 30 s; room idle TTL 10 min and absolute 60 min. Expire pending state too. A rejected request frees the pending slot; paired code is never reusable. Reconnect creates a new room. Avoid logging codes/tokens and avoid relying on client-declared identity.

**Manual/automated:** Leading-zero code, wrong code, reject join, third tab, race two joiners, expire during pending, peer leaves. Fake clock and fake random source make collisions and expiry testable; concurrent tests plus race detector.

**Acceptance/question:** No third peer, unapproved signal relay, reusable paired code or leaked expired room. Why must the collision check and insertion happen inside the same critical section?

**Commit:** `feat: add expiring two-peer rooms with confirmed pairing`

### Phase 4 — WebRTC establishment

**Objective/time:** A data channel opens through signaling; days 8–10, 3–4.5 hours; TURN extension days 22–27.

**Prerequisites/why:** NAT, STUN, TURN, ICE and SDP. SDP describes a connection, ICE tests routes, and signaling carries those descriptions. Read the analogy and flow in the learning guide before writing API calls.

**Steps:** Do a two-local-peer manual exercise first. Host alone creates the channel and offer; guest listens for `datachannel` and returns an answer. Relay validated messages only to the confirmed other member. Send `pc.localDescription` after setting it; trickle ICE with attempt ID. Buffer candidates until remote description is set, then drain in order; bound this buffer and handle the end marker. Close old peer/channel on a new attempt. See [candidate API prerequisites](https://developer.mozilla.org/en-US/docs/Web/API/RTCPeerConnection/addIceCandidate).

**Files/design:** `web/peer.js`, signaling message validators. Consider `createPeer(iceServers)`, `handleSignal(message)`, `pendingCandidates`, `attemptID` and `closePeer(reason)`. Fixed host-offerer avoids simultaneous offers; do not implement generic renegotiation yet.

**Mistakes/edges:** Offer collision, ICE arriving early, duplicate/stale descriptions, leaving rejected promises unhandled, publishing SDP logs. Local tabs do not prove NAT traversal. Do not request microphone/camera for file transfer.

**Manual/automated:** Same tabs, two machines on LAN, different networks when possible. Test message ordering/role checks, early-ICE queue and cleanup with fakes; later use real-browser integration for actual negotiation.

**Acceptance/question:** One channel opens, failed negotiation times out clearly, no SDP/ICE logged. Which service carries file bytes: signaling, STUN or TURN?

**Commit:** `feat: negotiate WebRTC data channels through room signaling`

### Phase 5 — Direct text

**Objective/time:** Demonstrate the actual peer data path; day 11, 1–1.5 hours.

**Prerequisites/why:** Async events and `readyState`. Being WebSocket-connected does not mean a data channel is ready.

**Steps/files/design:** Add `web/channel.js`; register handlers before sending; send capped JSON text only while open; render with `textContent`; set `binaryType = "arraybuffer"` for later. Use one channel named `droppod-v1`, ordered and reliable with no partial-reliability settings. Introduce `sendControl(type, payload)` and a strict parser.

**Mistakes/edges:** Sending before `open`, double event listeners, treating text as HTML. Decide to keep signaling alive for room lifetime but never route content through it.

**Manual/automated:** Exchange text, inspect WebSocket frames, close channel then try sending. Test parser and send guard. A diagnostic local test may close WS after channel opens to demonstrate independence; normal app behavior aborts on signaling loss.

**Acceptance/question:** Text reaches only the intended peer via data channel. Why can WebRTC data survive loss of signaling at the transport level?

**Commit:** `feat: exchange direct peer text messages`

### Phase 6 — One small file

**Objective/time:** Approve and download a byte-identical file; days 12–13, 2–3 hours.

**Prerequisites/why:** File, Blob, ArrayBuffer, UTF-8 bytes versus JS characters, and object URLs. A filename is untrusted display data. A Blob download is not evidence that the user saved it to disk.

**Steps:** First inspect metadata without reading the whole file. Offer one file, await explicit receiver acceptance, read up to 8 KiB and send one framed binary message. Receiver validates length/offset, builds Blob and shows an explicit Download button. Handle rejection and a zero-byte file. Compare downloaded bytes using local hashes. Do not auto-open files.

**Files/design:** `web/{transfer,download}.js`, `FileOffer{id,name,size,mime}`, `acceptOffer(id)`, `receiveFrame(buffer)`, `makeDownload(parts)`. Start the protocol state machine now; use the same binary frame as phase 7.

**Mistakes/edges:** Base64 overhead, `readAsText` corruption, revoking URLs before a download can start, trusting MIME, forgetting zero-byte completion. Decide on one file/one sender per connection.

**Manual/automated:** Text, image, random binary, empty file, rejected file, malicious filename; verify byte equality. Test metadata validation and receive-state guard.

**Acceptance/question:** Reject means no file payload; approve yields matching bytes. What data lives in an ArrayBuffer compared with a Blob?

**Commit:** `feat: add consent-based small file transfer and download`

### Phase 7 — Chunking, backpressure and progress

**Objective/time:** A bounded sender and correct receiver; days 14–15, 2–3 hours, plus days 30–34 for full MVP.

**Prerequisites/why:** Offsets, binary headers, queues and asynchronous waits. Backpressure is a loading dock: when it is full, stop bringing more boxes. Browser outgoing-buffer pressure and receiver memory limits are separate problems.

**Steps:** Implement codec functions independently, then loop over `file.slice(offset, end).arrayBuffer()`. Choose payload at most 16 KiB and below negotiated message size after header overhead. Use proposed high/low-water marks 256/64 KiB. Wait cancellably when the next frame would exceed high water; recheck after registering listeners to avoid a missed event. Validate exact next offset and remaining bytes at the receiver. Rate-limit cumulative acknowledgments and update received-byte progress. Full MVP adds speed/ETA and SHA-256 verification.

**Files/design:** `web/{codec,transfer,progress}.js`; `encodeChunk`, `decodeChunk`, `waitForCapacity(channel, frameBytes, signal)`, `Transfer{state,id,expectedOffset,received,parts}`. Pseudocode is in PROTOCOL. Keep one async sender loop, never `Promise.all` over file chunks.

**Mistakes/edges:** `send` means enqueued, not delivered; `bufferedAmount` falling to zero is not success. Blob reassembly and hashing consume whole-file memory. Cap files even when the queue is bounded. Do not claim streaming-to-disk across all browsers. See [file transfer sample](https://webrtc.github.io/samples/src/content/datachannel/filetransfer/) and [buffer accounting](https://developer.mozilla.org/en-US/docs/Web/API/RTCDataChannel/bufferedAmount).

**Manual/automated:** Sizes 0, 1, 16383, 16384, 16385 and 1 MiB; cancel during low-water wait; simulate a slow drain. Unit-test codec boundaries, early close, invalid offsets and exactly-once completion.

**Acceptance/question:** Correct bytes at cap, bounded send queue, no stuck waits, receiver ACK required for success. Why can a capped outgoing queue still leave the receiver short of memory?

**Commit:** `feat: add bounded chunk transfer and received-byte progress`

### Phase 8 — Failures and security

**Objective/time:** Honest terminal states and cleanup; day 16, 1–1.5 hours for preview behavior; days 28–29 and 35–37 deepen tests and defenses.

**Prerequisites/why:** State machines, idempotent cleanup, threat boundaries and deadlines. A cancellation can race a final chunk; one terminal transition must win.

**Steps/files/design:** Centralize transitions in `web/transfer-state.js`; use an `AbortController` per transfer, one `finish(reason)` cleanup and deadlines from PROTOCOL. Handle reject/cancel/error/close and ACK timeout. Delete partial chunks, release object URLs at the appropriate lifecycle point, remove listeners/timers, close peers on room loss. Add `internal/signaling/validate.go`, bounded inputs, origin validation, room and IP budgets. See TESTING for hostile-peer cases.

**Decisions/edges:** New room after reload or network failure; no resume. Brief ICE `disconnected` can recover; allow a 10 s grace while showing status, then fail. `failed` or channel close aborts immediately. HTTPS protects delivery, but peers still trust the delivered JS and signaling server. No strong identity promise from a code or QR alone.

**Manual/automated:** Cancel on either side, tab close, network off, pending consent timeout, forged roles, malicious frames. Test every terminal transition, duplicate cancel, success/cancel race, per-room and global limits.

**Acceptance/question:** No success after partial receipt; no retained partial transfer; unpaired peer cannot signal or get TURN credentials. What stops a guessed code from becoming immediate file access?

**Commit:** `fix: handle transfer termination and enforce session boundaries`

### Phase 9 — Responsive UI and QR

**Objective/time:** Accessible pairing/consent/download flow; day 17, 1–1.5 hours for basics; days 38–40 add QR and device tests.

**Prerequisites/why:** Semantic forms, CSS layout, DOM events and URL fragments. A QR code is a scannable link, not encryption or device discovery.

**Steps/files/design:** Keep separate pairing, connection and transfer status. Add labeled code input (text with numeric input mode, preserves leading zeros), file input and explicit buttons. Use `web/ui.js`, `styles.css`, `pairing.js`; render filenames with `textContent`, progress with `<progress>`, status with polite live region. Add drag/drop as enhancement while retaining file input. Vendor a pinned QR generator with license; encode an expiring high-entropy invite in a fragment, clear it after reading. Use the phone's camera app to scan; in-page scanning is future scope. QR join still needs host confirmation.

**Mistakes/edges:** QR containing host capability, query-string leakage, tiny contrast, multiple downloads blocked, input unusable by keyboard, background suspension. QR does not make HTTP LAN origins trusted.

**Manual/automated:** Narrow portrait viewport, keyboard-only, mobile Safari/Chrome, zoom, repeated QR scan, expired token. Test URL parsing and token removal; use manual accessibility/device checks rather than snapshot tests for CSS.

**Acceptance/question:** Pairing and consent usable without drag/drop; no secret in HTTP URL/logs; QR cannot claim the host role. Why is a fragment useful but still not safe from scripts running on the page?

**Commit:** `feat: add responsive pairing UI and QR invitation flow`

### Phase 10 — Testing, deployment and monitoring

**Objective/time:** Reproducible HTTPS preview and later production gates; days 18–20, 3–4.5 hours; days 41–46 plus reserve for full MVP.

**Prerequisites/why:** Containers, reverse proxies, DNS/TLS, UDP firewall rules, CI and aggregate metrics. Caddy handles web HTTPS; it is not a normal TURN reverse proxy.

**Steps/files/design:** Follow TESTING and DEPLOYMENT. Write a multistage `Dockerfile`, `.dockerignore`, `compose.yaml`, `deploy/Caddyfile`, `.github/workflows/ci.yml` and later `release.yml`. Serve same-origin static assets/WS through Go behind Caddy. Add private health/metrics diagnostics and sanitized structured logging. Full MVP introduces `internal/turn/credentials.go`, bounded aggregate `internal/metrics` counters and local JSON snapshot persistence if needed; no file data or per-user histories. Do not provision paid resources until choosing a budget.

**Decisions/edges:** One Linux VM; an intentional restart invalidates rooms. Set cloud and application quotas. Run Linux `go test -race ./...` in CI when Windows toolchain support is missing. Configure explicit upgraded-connection shutdown. Follow [Go race detector guidance](https://go.dev/doc/articles/race_detector) and [Caddy HTTPS prerequisites](https://caddyserver.com/docs/automatic-https).

**Manual/automated:** HTTPS/WSS, forced relay for full MVP, DNS, public firewall, container restart, corrupt config, healthcheck/rollback drill, CI checks and controlled load test. No production load tests without a bounded budget and owned endpoints.

**Acceptance/question:** Preview is labeled accurately; full MVP meets every release gate in TESTING, including real-device and relay checks. Which ports carry web traffic versus TURN allocations?

**Commit:** `ops: add tested HTTPS deployment and bounded observability`

### Phase 11 — Launch and feedback

**Objective/time:** A reproducible demonstration and evidence-driven improvements; day 21, 1–1.5 hours for preview; days 47–49 plus reserve for MVP launch.

**Prerequisites/why:** Denominators, selection bias, failure classification and privacy. A successful localhost transfer is neither a benchmark nor proof of mobile reliability.

**Steps/files/design:** Add `docs/release-checklist.md`, `docs/measurements.md`, `docs/feedback.md` when needed. Write actual browser/OS/network versions, file sizes, direct/relay path, times and failures. Ask testers for task outcome and confusing UI, never files or raw signaling. Prepare a two-minute interview demo and explain trade-offs. Publish only after the gate; postpone if it fails.

**Mistakes/edges:** Calling queue completion success, reporting zero-denominator rates, claiming all browsers from a single device, calling identifiable logs anonymous. Metrics are approximate untrusted client observations, not fraud-resistant product analytics.

**Manual/automated:** Repeat the documented demo on a clean browser, verify privacy wording and version label. Smoke-test deployed health/page/WS; verify counter deduplication for full MVP.

**Acceptance/question:** Feedback is recorded without content/identifiers, claims match measurements, known issues are visible. What is the denominator of your reported transfer-success rate?

**Commit:** `docs: record launch evidence limitations and feedback`

## Daily extension to the full MVP

Each row remains a 60–90 minute session, with the corresponding milestone acceptance gate above. Commit each independently using the indicated intent. Days 50–60 are available to repeat failed gates; do not fill them with extra features.

| Day | Phase | Task and verification | Suggested commit |
|---|---|---|---|
| 22 | 4 | Explain STUN vs relay; configure Coturn locally as a configuration exercise | `docs: map ICE routes and TURN configuration` |
| 23 | 4 | Configure public TURN VM networking and restricted relay range; verify ports | `ops: configure authenticated TURN networking` |
| 24 | 4 | Implement expiring credential generation; fixed-vector unit tests | `feat: issue scoped temporary TURN credentials` |
| 25 | 4 | Bind credential endpoint to paired WS member; rate-limit issuance | `fix: restrict TURN credential issuance` |
| 26 | 4 | Force relay, inspect selected candidate pair locally, test invalid credentials | `test: verify TURN-only peer connection` |
| 27 | 4 | Test Wi-Fi/cellular and restrictive TCP/TLS paths; document unsupported paths | `docs: record cross-network connectivity evidence` |
| 28 | 3/8 | Exercise rate-limit, room/peer caps, expiry and guessing; repair gaps | `test: cover pairing abuse and expiry` |
| 29 | 8 | Harden TURN quotas, private-destination restrictions, secret/log handling | `fix: bound relay abuse and redact diagnostics` |
| 30 | 7 | Add whole-file SHA-256 only within bounded file cap; digest mismatch test | `feat: verify completed file digests` |
| 31 | 7 | Profile memory on available mobile device; decide whether to raise cap | `docs: record bounded-file memory measurements` |
| 32 | 7 | Implement sequential multiple-file queue; per-file approval; reject middle file | `feat: queue files sequentially with consent` |
| 33 | 7 | Enforce batch size/count and cleanup; repeated filenames and cancel tests | `fix: enforce file batch resource budgets` |
| 34 | 7 | Add smoothed speed/ETA from cumulative ACKs; stall/zero-byte tests | `feat: show received throughput and remaining time` |
| 35 | 8 | Add ACK, consent, no-progress and disconnect deadlines with fake timers | `test: cover stalled and disconnected transfers` |
| 36 | 8 | Inject malformed/oversize/duplicate frames and terminal-state races | `test: reject invalid peer transfer traffic` |
| 37 | 8 | Repeat shutdown/cleanup and recover using a fresh room | `fix: release resources on every terminal path` |
| 38 | 9 | Vendor QR encoder at a reviewed version and encode guest-only invites | `feat: render expiring QR invitations` |
| 39 | 9 | Parse fragments, clear secrets, confirm join, test expired/reused invites | `test: secure QR pairing lifecycle` |
| 40 | 9 | Real phone consent/download, keyboard, drag/drop and layout checks | `fix: improve mobile and keyboard transfer flow` |
| 41 | 10 | Browser integration on Chromium/Firefox; record engine vs real-device limits | `test: add browser transfer integration` |
| 42 | 10 | Run bounded WS/room load and goroutine cleanup test; record observations | `test: measure bounded signaling load` |
| 43 | 10 | Design aggregate event schema, local-only inspection and privacy copy | `docs: define anonymous outcome measurement` |
| 44 | 10 | Implement deduplicated room outcome counters, capped labels and persistence | `feat: collect aggregate transfer outcomes` |
| 45 | 10 | Add release workflow after CI, immutable image tags and rollback exercise | `ops: add reproducible release and rollback` |
| 46 | 10 | Complete device/network matrix and security/deployment checklist | `test: complete MVP release gates` |
| 47 | 11 | Release candidate and small tester round; record failures without content | `docs: record release candidate feedback` |
| 48 | 11 | Repair highest-impact failure; repeat affected checks only | `fix: address verified release blocker` |
| 49 | 11 | Publish MVP only if gates pass; record real success rates and demo | `docs: publish validated MVP release notes` |
| 50–60 | As needed | Each session repeats one failed concept/check or fixes one blocker; remaining sessions are reserve | Use a commit describing the actual fix |

## Your first development challenge — Day 1

**Goal:** Write a tiny server yourself that answers `GET /healthz` with status 200, `Content-Type: text/plain; charset=utf-8`, and body `ok\n`. A non-GET request should receive 405; an unknown path should receive 404. Standard `net/http` is sufficient.

1. In VS Code open this project folder. Use PowerShell, not an assumed Unix shell.
2. Check versions (tools are present in the inspected environment; service readiness is not yet checked):

   ```powershell
   go version
   git --version
   docker version
   ```

   Docker is not needed today; an unavailable Docker daemon can wait. If Go is missing, use the [official Windows installer](https://go.dev/doc/install). Docker setup later follows [Docker's Windows guide](https://docs.docker.com/desktop/setup/install/windows-install/).
3. Initialize only if these do not exist yet:

   ```powershell
   git init
   go mod init example.com/droppod
   New-Item -ItemType Directory -Force -Path cmd/droppod, internal/httpserver
   ```

   `example.com/droppod` is a local learning module path, not a real deployment address. Replace it with your eventual repository module path before publishing reusable packages.
4. Write `internal/httpserver/health.go` and `cmd/droppod/main.go`. Start from signatures, not a copied full server:

   ```go
   func Health(w http.ResponseWriter, r *http.Request) {
       // Check method; set Content-Type before writing; write the body.
   }
   ```

   Sketch: create mux → register method/path behavior → create server on `127.0.0.1:8080` → handle listen error. Use an explicit server with a nonzero `ReadHeaderTimeout`. A modern mux's `GET` route also matches HEAD; explicitly check the method if you want today's GET-only contract.
5. Run `go run ./cmd/droppod`. In another PowerShell terminal:

   ```powershell
   Invoke-WebRequest -Uri http://127.0.0.1:8080/healthz
   curl.exe -i -X POST http://127.0.0.1:8080/healthz
   curl.exe -i http://127.0.0.1:8080/missing
   ```

6. Add one table-driven handler test with `httptest` covering those three cases; run `go test ./...` and format your Go files. Commit after reviewing `git diff --cached`; do not commit credentials or scratch outputs.
7. Return with your implementation and explain: What do `ResponseWriter` and `*Request` represent? Why do headers precede the body? What happens if two requests arrive together? If unsure, say where the explanation stops making sense—we will work there before day 2.

**Hints when needed:** Level 2: inspect `http.NewServeMux`, `HandleFunc`, `http.Error` and `httptest.NewRecorder`. Level 3: request a partial handler or a single test example. Level 4: request a walkthrough of this handler only. No WebRTC, frontend framework or database is needed to pass Day 1.
