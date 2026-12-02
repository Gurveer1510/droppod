# droppod learning guide

Use one phase at a time alongside [ROADMAP.md](ROADMAP.md). You do not need to finish a networking course before writing your first handler. Read the concept, do the short exercise, then apply it to the milestone. Resource links are primary documentation or talks by the technology's developers; older talks teach concepts, not current API syntax. Documentation was checked for planning on 28 November 2026; recheck versions when installing dependencies.

## Start with a low-pressure understanding check

Explain in your own words, without looking anything up:

1. What happens from entering a URL until a page appears?
2. What does a Go mutex protect? What would happen if two goroutines changed the same map?
3. How would you arrange for a goroutine to stop when a browser disconnects?
4. What is the difference between calling a function and registering it as an event listener?
5. What does `await` wait for, and what can still run while it waits?

“I have used it but cannot explain it yet” is a useful answer. Start with the Day 1 handler regardless; answers determine which prerequisite exercises to repeat. Do not mark a concept understood because it appeared on a résumé or because a test passed.

## Reusable video shelf

- **V1 — Browser inspection:** [Inspect Network Activity, Chrome for Developers](https://www.youtube.com/watch?v=e1gAyQuIFQo). Watch only the relevant few minutes; compare headers, requests and responses in your own page.
- **V2 — Go lifecycle thinking:** [Go Concurrency Patterns, Rob Pike / Google](https://www.youtube.com/watch?v=f6kdp27TYZs), with [official slides](https://go.dev/talks/2012/concurrency.slide). Use it for ownership and cancellation discussions; examples are older than current context-based code.
- **V3 — WebRTC concepts:** [Real-time communication with WebRTC, Google I/O 2013](https://www.youtube.com/watch?v=p2HzZkd2A40). Use the connection/signaling concepts; ignore obsolete callback APIs and media-specific setup. Current implementations must follow current browser docs.
- **V4 — Measurement workflow:** [Advanced Network Analysis, Chrome for Developers](https://www.youtube.com/watch?v=kuliHlLk9wQ). Useful for web requests and frontend diagnosis; its HTTP network throttling is not a dependable simulator of WebRTC UDP conditions.

The same video can support several milestones; no full video is mandatory. There is no claim that a video alone covers Coturn hardening, binary protocols or privacy policy. Read the linked primary documentation for those specifics.

## Phase 1 — HTTP, Go and a browser page

**Before implementation:** Review functions, returned errors, packages, pointers and handler parameters as needed. A server listens; a client makes a request; a handler writes a response. TCP provides an ordered byte stream with retransmission. HTTP adds methods, headers, status and body on top of a transport. UDP sends datagrams without TCP's delivery guarantees; WebRTC adds its own layered protocols rather than asking you to implement reliability manually.

```text
Browser -- HTTP GET /healthz --> Go handler
Browser <-- status + headers + body -- Go handler
```

**Small exercises:** Predict the result of writing headers after the body, then verify with a 10-line scratch handler. Change a paragraph using a button's click listener. Compare selecting an element (`querySelector`) with changing its displayed text (`textContent`). Use a CSS class to change appearance instead of mixing styling into transfer logic.

**Resources:** [Go getting started](https://go.dev/doc/tutorial/getting-started), [net/http reference](https://pkg.go.dev/net/http), [MDN JavaScript foundations](https://developer.mozilla.org/en-US/docs/Learn_web_development/Core/Scripting), [MDN HTML basics](https://developer.mozilla.org/en-US/docs/Learn_web_development/Core/Structuring_content), and V1. Read only handlers, elements and events needed today.

**Teach-back:** Explain why your handler can be called concurrently even though you did not explicitly start a goroutine in it. Pass: demonstrate Day 1 status/body tests and independently change one behavior.

## Phase 2 — WebSocket lifecycle and asynchronous work

**Before implementation:** HTTP commonly finishes after a response; a WebSocket upgrades the connection so either endpoint can send messages. A Go goroutine is an independently scheduled function. A context carries cancellation/deadlines; cancellation signals a task to stop but does not automatically kill arbitrary code. A queue separates reading a message from writing it to another client.

Analogy: HTTP is ordering at a counter; WebSocket is keeping an intercom open. Someone still has to hang up and clean up the intercom.

**Exercises:** Write a goroutine that waits on `ctx.Done()` and reports termination through a channel. Then create a bounded channel of capacity two and reason about the third enqueue. In the browser register `open`, `message`, `error`, `close`; predict event order, then disconnect deliberately. List resources owned by one connection.

**Resources:** [coder/websocket API](https://pkg.go.dev/github.com/coder/websocket), [context](https://pkg.go.dev/context), [browser WebSocket](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket), V2. Learn `Accept` (upgrade), `Read` (messages and control processing), `Write` (bounded send), `SetReadLimit` (memory defense), and `Close` (resource lifecycle) as you use them. Do not copy an echo example as the whole application design.

**Teach-back:** Trace cancellation from a read error to the writer's exit. Pass: no goroutine remains waiting forever for a queue that nobody will service.

## Phase 3 — Maps, locks, time and capabilities

**Before implementation:** A mutex makes a critical section exclusive. Protect an invariant, not just individual map writes: a room must never gain two guests. An opaque ID names a resource; a capability grants authority. They are not interchangeable. A six-digit code has a small search space even when randomly generated.

**Exercises:** First deliberately race two joins in a scratch test, then lock the capacity check and assignment together. Inject a `now` value to test expiry without sleeping ten minutes. Inject a random source returning a collision twice to check bounded retries. Implement a token-bucket sketch: capacity, refill rate, last refill, consume one token or reject.

Small signatures, not a complete store:

```go
func GenerateCode() (string, error)
func (s *Store) RequestJoin(code, clientID string, now time.Time) (RoomSnapshot, error)
// Predict the invariant that must hold throughout RequestJoin.
```

**Resources:** [sync.Mutex](https://pkg.go.dev/sync#Mutex), [crypto/rand](https://pkg.go.dev/crypto/rand), [time](https://pkg.go.dev/time), [Go race detector](https://go.dev/doc/articles/race_detector), V2. For rate-limiter API exploration later, use [golang.org/x/time/rate](https://pkg.go.dev/golang.org/x/time/rate); bounding and expiring the surrounding IP map is still your responsibility.

**Teach-back:** Why is `math/rand` inappropriate for pairing? Why does a secure random six-digit code still need limits and confirmation? Pass: describe a concurrent join and demonstrate one accepted guest.

## Phase 4 — NAT, SDP, ICE, STUN and TURN

**Before implementation:** NAT translates private addresses to public mappings. Two private devices generally cannot connect merely by knowing each other's LAN address. STUN can reveal a mapped address. TURN is a reachable relay when direct routes fail. ICE collects and tests candidate routes. SDP describes parameters such as transport/security/channel negotiation; it is not a file and does not itself carry the transfer.

```text
Signaling: A -- offer / answer / candidates via Go -- B
Data:      A ============ direct =================== B
Fallback:  A ======== TURN relay =================== B
```

A practical analogy: SDP is the meeting instructions, candidates are possible entrances, ICE tries entrances, STUN helps discover one, and TURN provides a staffed connecting corridor. It costs bandwidth to run the corridor.

**Exercises:** Draw the three paths before coding. Create two `RTCPeerConnection` instances locally; create a channel on only the offerer. Transfer descriptions manually, inspect their types without uploading them anywhere, and describe local versus remote from each peer's perspective. Delay the remote description to demonstrate why ICE needs a queue. Once TURN exists, force `iceTransportPolicy: "relay"` in a local test build and inspect the selected pair using `getStats()`.

**Resources:** [WebRTC protocols](https://developer.mozilla.org/en-US/docs/Web/API/WebRTC_API/Protocols), [RTCPeerConnection](https://developer.mozilla.org/en-US/docs/Web/API/RTCPeerConnection), [addIceCandidate](https://developer.mozilla.org/en-US/docs/Web/API/RTCPeerConnection/addIceCandidate), [official WebRTC samples](https://webrtc.github.io/samples/), [Coturn sample configuration](https://github.com/coturn/coturn/blob/master/examples/etc/turnserver.conf), V3. Do not send SDP or real candidates to public debugging services.

**Teach-back:** Why is a signaling server needed when the eventual transfer is peer-to-peer? What changes when both devices are behind restrictive NAT? Pass: explain both offer/answer direction and both directions of ICE exchange.

## Phase 5 — Data channels, events and promises

**Before implementation:** A Promise represents an eventual result or error. `async` returns a Promise; `await` suspends that async function's continuation while other events can run. Missing `await` can cause an ordering bug even without threads. A data channel's `open` event, not page load or WS open, permits sending.

**Exercise:** Predict the console order, then run:

```js
console.log("before");
Promise.resolve().then(() => console.log("promise continuation"));
console.log("after");
```

Next, deliberately send before channel open and handle the failure. Use `try/catch` around awaited APIs and observe where an event callback needs its own error handling. Remove/reinstall one listener and check that messages are not rendered twice.

**Resources:** [Using promises](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Using_promises), [RTCDataChannel](https://developer.mozilla.org/en-US/docs/Web/API/RTCDataChannel), V3. Consult current `send`/`readyState` docs for syntax, not the old talk.

**Teach-back:** Can WS be connected while WebRTC is still failing? Pass: demonstrate direct text and identify which connection carried it.

## Phase 6 — Files and raw bytes

**Before implementation:** `File` adds name/type metadata to a Blob-like byte sequence. `Blob` is immutable binary data. `ArrayBuffer` is a byte-storage allocation; typed arrays and DataView interpret it. A JS string is not a byte buffer. Object URLs reference a local Blob, not a server upload.

**Exercises:** Select a file, display only name and size, then read its first 16 bytes as hexadecimal. Read a slice of a Unicode text file and compare byte count with character count. Make a tiny Blob and an explicit download button, then release its URL after its lifecycle. Do not show local file content in logs.

Small example:

```js
const firstBytes = await selectedFile.slice(0, 16).arrayBuffer();
// Examine new Uint8Array(firstBytes) in a private local exercise.
// This reads a slice, not the whole file.
```

**Resources:** [File](https://developer.mozilla.org/en-US/docs/Web/API/File), [Blob](https://developer.mozilla.org/en-US/docs/Web/API/Blob), [ArrayBuffer](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/ArrayBuffer), [official file-transfer sample](https://webrtc.github.io/samples/src/content/datachannel/filetransfer/); V1 for verifying that no HTTP upload occurred. Read the sample for ideas, then implement your own consent/state rules.

**Teach-back:** What happens to memory if you store every received file before permitting any download? Pass: transfer a tiny binary fixture exactly and explain consent separately from transport setup.

## Phase 7 — Queue pressure, reassembly and integrity

**Before implementation:** Chunking divides a file into bounded messages; offsets locate bytes. Backpressure pauses a producer when its consumer cannot keep up. ACKs distinguish received bytes from queued bytes. Reliable ordered transport removes normal reordering work, but the app must still reject wrong sizes/state. A cryptographic digest is a compact integrity comparison, not encryption or peer identity proof.

**Exercises:** Split a 17-byte array into chunks of 8,8,1 and reassemble it; introduce one wrong offset and reject it. Write a fake send buffer that drains only when a test tells it to. Prove a sender pauses and aborts without an event leak. Hash two buffers differing in one byte and compare results. Calculate speed for ACKs at 0 s/0 bytes and 2 s/65536 bytes: 32 KiB/s; mark zero-time samples unavailable.

**Resources:** [bufferedAmount](https://developer.mozilla.org/en-US/docs/Web/API/RTCDataChannel/bufferedAmount), [DataView](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/DataView), [SubtleCrypto.digest](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/digest), [file sample source](https://github.com/webrtc/samples/tree/gh-pages/src/content/datachannel/filetransfer), V3 for data-path context. Use PROTOCOL for application limits, not sample code defaults.

**Teach-back:** Why is hashing all chunk hashes different from hashing the file? Why does `bufferedAmount === 0` not prove receipt? Pass: boundary-size fixtures, bounded send memory and verified completion in full MVP.

## Phase 8 — State machines, failure and threat boundaries

**Before implementation:** A state machine restricts which events are valid at each stage. Idempotent cleanup can run twice with the same safe result. Deadlines bound waiting, not merely UI text. Security includes authenticated membership, limits and consent, not only transport encryption.

**Exercises:** On paper process `offer → accept → chunk → cancel → complete`. Decide which terminal state wins. Repeat `cancel` twice. Model a lost completion ACK. Write `finish(reason)` pseudocode that aborts waits, drops chunks, clears timers/listeners and prevents subsequent state changes. Separate validation errors from internal errors; structured logs use fixed event/reason fields.

**Resources:** [AbortController](https://developer.mozilla.org/en-US/docs/Web/API/AbortController), [context](https://pkg.go.dev/context), [log/slog](https://pkg.go.dev/log/slog), [WebSocket origin options](https://pkg.go.dev/github.com/coder/websocket#AcceptOptions), V2. Review the threat table in DEPLOYMENT.

**Teach-back:** If an attacker knows a room ID, what prevents signaling injection? Pass: demonstrate forged-role rejection and no retained partial data after cancellation.

## Phase 9 — Usable frontend and QR pairing

**Before implementation:** Semantic HTML supplies built-in keyboard/form behavior. CSS flex/grid and media queries adapt layout. `textContent` displays data without parsing it as HTML. A QR code encodes an invitation; the original phase used no nearby discovery; the current radar uses server-assisted network hints, not a browser Wi-Fi scan.

**Exercises:** Build a labeled code form preserving `000123`; submit by Enter. Stack controls in a narrow viewport without horizontal scrolling. Render a filename containing `<img ...>` as harmless text. Encode a dummy fragment invite, parse it, clear it from the address bar and expire it. Implement drag/drop only after normal file input works.

**Resources:** [MDN forms](https://developer.mozilla.org/en-US/docs/Learn_web_development/Extensions/Forms), [responsive design](https://developer.mozilla.org/en-US/docs/Learn_web_development/Core/CSS_layout/Responsive_Design), [File drag and drop](https://developer.mozilla.org/en-US/docs/Web/API/HTML_Drag_and_Drop_API/File_drag_and_drop), [Nayuki QR encoder and JS release guidance](https://www.nayuki.io/page/qr-code-generator-library), V1. Vendor its reviewed precompiled JavaScript release with license instead of assuming TypeScript runs directly in the browser.

**Teach-back:** Why should the QR contain guest permission rather than host authority? Pass: phone pairing and download work with explicit user action; keyboard flow works without drag/drop.

## Phase 10 — Deploy and observe

**Before implementation:** An image packages the program; a container runs it. Compose connects a few services. DNS maps a name; TLS authenticates the web endpoint and encrypts HTTPS/WSS. Reverse proxies forward traffic; UDP relay ports are distinct from an HTTP route. CI checks changes; CD releases a previously checked version. Race detection observes exercised races, not a mathematical proof of correctness.

**Exercises:** Draw exposed versus internal ports. Explain the consequence of a Go restart with in-memory rooms. Deploy a local container first. Reject a malformed config at startup. Build a rollback plan using immutable image identifiers. Generate a fixed TURN credential test vector from a test secret, never the real secret. Explain that the browser sees short-lived TURN credentials but never the shared signing secret.

**Resources:** [Docker Windows installation](https://docs.docker.com/desktop/setup/install/windows-install/), [Compose getting started](https://docs.docker.com/compose/gettingstarted/), [Caddy automatic HTTPS](https://caddyserver.com/docs/automatic-https), [GitHub Actions for Go](https://docs.github.com/en/actions/tutorials/build-and-test-code/go), [Coturn manual](https://github.com/coturn/coturn/blob/master/man/man1/turnserver.1), [race detector](https://go.dev/doc/articles/race_detector), V2 and V4.

**Teach-back:** Why can HTTPS work while TURN fails? What can a public unauthenticated TURN server cost? Pass: forced-relay evidence, secret handling and rollback exercise.

## Phase 11 — Feedback and honest measurement

**Before implementation:** An outcome rate needs an explicit denominator. “Completed among accepted transfers” differs from “completed among pairing attempts.” Client reports can be missing or false. A sample from friends/devices is not a representative universal benchmark.

**Exercises:** Given 12 accepted files, 8 verified complete, 2 cancelled and 2 unknown, report 8/12 confirmed completion (66.7%) with all categories shown. Do not silently drop unknowns. Repeat a file on direct and forced-relay paths and record actual device, size, time and status privately. Explain why a browser says “ready to download” rather than “saved.”

**Resources:** [RTCStatsReport](https://developer.mozilla.org/en-US/docs/Web/API/RTCStatsReport), [Performance.now](https://developer.mozilla.org/en-US/docs/Web/API/Performance/now), V4 for reproducible diagnostic workflow. Aggregate only the approved schema in PROTOCOL; inspect raw candidate details locally without submitting them as analytics.

**Teach-back:** Which claim can your measurements support, and which still needs a real device/network test? Pass: release notes link real evidence and clearly name untested conditions.

## Debugging and mentor review loop

1. Name the layer: HTTP/page, WS, pairing authorization, SDP, ICE route, channel, transfer, or download.
2. State expected and observed behavior. Change one variable at a time: same tabs → separate machines → different networks → forced relay.
3. Inspect locally with sanitized messages, state and byte counters. Do not dump credentials or network addresses into logs.
4. Reduce to the smallest reproducible failing exercise, then ask for the next assistance level.
5. After a fix, explain the cause and run the relevant regression check. Mark progress only after both behavior and explanation pass.

| Symptom | First useful hypothesis/check |
|---|---|
| Page works; WS fails | Scheme, origin, path and upgrade proxy handling |
| WS open; no paired state | Code expiry, pending host confirmation, role/room checks |
| Offer received; channel never opens | Candidate delivery/order, ICE state and available routes |
| Works on LAN only | NAT traversal/TURN credentials, UDP/firewall, advertised public address |
| Small files pass; larger fail | Message size, backpressure, receiver cap, memory and digest allocation |
| Sender reaches 100%; receiver fails | Queued vs ACKed progress, length/digest, final ACK timeout |
| Phone stops when locked | OS/background suspension; expected foreground-only limitation |
| UI freezes | Whole-file synchronous work, giant loops, excessive per-chunk DOM updates |

After a milestone, request a review such as: “Phase 3, Level 2 review. Here is the diff and join-race test. I think the lock protects capacity and assignment together; I am unsure about expiry cleanup.” Assistance should gradually reduce as you can predict behavior independently, not according to an arbitrary calendar.
