# droppod architecture

This design now has an implementation. Current run instructions are in README.md and observed checks/remaining release gates in docs/verification.md. Release scope is in [ROADMAP.md](ROADMAP.md); protocol constants and coordination extensions are in [PROTOCOL.md](PROTOCOL.md). The proposed package layout below is conceptual: the implemented room/limit/TURN/metric logic is colocated in internal/signaling to keep one owner for atomic state transitions.

## One application, two communication paths

The Go process serves the frontend and manages temporary rooms. Browsers perform WebRTC and read/write local file data. Go does not need a WebRTC library: it relays connection descriptions, never terminates the file data channel.

```mermaid
flowchart LR
    A[Browser A] -->|HTTPS / WSS| C[Caddy]
    B[Browser B] -->|HTTPS / WSS| C
    C --> G[Go HTTP and signaling]
    G --> R[Mutex-protected in-memory rooms]
    A <-->|Preferred: encrypted WebRTC data| B
    A -.->|STUN address discovery| T[Coturn]
    B -.->|STUN address discovery| T
    A <-->|Encrypted data if relay selected| T
    T <-->|Encrypted data if relay selected| B
```

Signaling is like arranging a meeting: Go delivers the instructions. WebRTC is the conversation after the meeting starts. STUN helps find reachable addresses; TURN carries the conversation if a direct route cannot work. ICE evaluates candidate routes rather than guaranteeing that STUN always succeeds. See [WebRTC protocol overview](https://developer.mozilla.org/en-US/docs/Web/API/WebRTC_API/Protocols).

| Component | Owns | Must not own |
|---|---|---|
| Go HTTP server | Static files, health, WS upgrade, security headers | File upload/download endpoints |
| Signaling service | Validation, role checks, peer routing, deadlines, bounded queues | Arbitrary client-selected destinations |
| Room store | Code/invite indexes, membership, expiration | Socket writes while holding its mutex |
| Browser signaling module | WS connection and room UI state | File content |
| Browser peer module | RTCPeerConnection, SDP/ICE, one data channel | Server session policy |
| Transfer module | Consent, codec, chunks, checksums, ACKs, cleanup | Unbounded whole-batch buffering |
| Coturn | STUN and authenticated relay allocations with quotas | Persistent application file storage |
| Aggregate metrics | Coarse counts/outcomes and fixed-label histograms | Filenames, bytes of file content, peer histories |

## Lifecycle and communication

```mermaid
sequenceDiagram
    participant H as Host browser
    participant S as Go signaling
    participant J as Joining browser
    H->>S: create_room
    S-->>H: room_created + six-digit code
    J->>S: join_room(code)
    S-->>H: join_requested(pending ID)
    H->>S: confirm_join(pending ID)
    S-->>H: paired, role=host
    S-->>J: paired, role=guest
    H->>S: offer + attempt ID
    S->>J: offer
    J->>S: answer
    S->>H: answer
    H->>S: ICE candidates
    S->>J: ICE candidates
    J->>S: ICE candidates
    S->>H: ICE candidates
    Note over H,J: ICE selects direct or TURN relay route
    H->>J: Data channel file_offer
    J->>H: accept
    H->>J: Binary chunks + file_end
    J->>H: received ACK + verified complete
    Note over H,J: Download still requires receiver action
```

Signaling and file messages are different protocols on different transports. SDP and candidates travel through WSS; names, file metadata, digests and payload travel through the encrypted data channel. Both directions exchange ICE. A host is the fixed offerer and initial file sender; full MVP queues that host's multiple files sequentially. Reversing roles requires a new room initially.

## Proposed repository shape

Create folders only when their milestone needs them. No empty package scaffolding is required on Day 1.

```text
cmd/droppod/main.go
internal/
  httpserver/       health, static files, headers, routing
  signaling/       handler, connection lifecycle, envelopes, validation
  rooms/           room store, secure codes, expiry, unit tests
  limits/          bounded rate-limit buckets and cleanup
  turn/            temporary credentials (full MVP)
  metrics/         aggregate counters (full MVP)
web/
  index.html  styles.css  app.js  ui.js
  signaling.js  peer.js  channel.js
  transfer.js  transfer-state.js  codec.js  progress.js  download.js
  pairing.js  vendor/  tests/
deploy/Caddyfile
deploy/turnserver.conf.example
.github/workflows/ci.yml
.github/workflows/release.yml
Dockerfile  .dockerignore  compose.yaml  .env.example
docs/measurements.md  docs/feedback.md  docs/release-checklist.md
ROADMAP.md  ARCHITECTURE.md  LEARNING_GUIDE.md
PROTOCOL.md  TESTING.md  DEPLOYMENT.md  PROGRESS.md
```

An import-free frontend module such as the binary codec is easy to test with Node's test runner; DOM/WebRTC code needs browser tests. Node is a development test tool, not a production server or frontend framework.

## Ownership and concurrency

Use one room store mutex to protect all related indexes and membership transitions. Checking capacity, assigning a guest and removing a code form one atomic operation. Return immutable snapshots or copies so callers cannot mutate store state after unlocking.

Each client has one read loop, a bounded outbound queue, a write loop and one cancellation owner. The read loop decodes and validates; store operations return intended deliveries; enqueue them after releasing the mutex. A full queue triggers slow-client cleanup. Never launch an unbounded goroutine per incoming message. One sweep goroutine handles expiry; it stops with application context cancellation.

On shutdown: stop admitting rooms → cancel sweep and clients → close tracked upgraded sockets → wait for client goroutines with a deadline → shut down HTTP → flush aggregate counters if configured. Explicit socket tracking is required; an HTTP listener's shutdown is not a complete upgraded-connection lifecycle strategy.

Suggested test seams, introduced only when needed:

```go
type Clock interface { Now() time.Time }
// Consider a concrete Store and injected now/random source before more interfaces.
func (s *Store) RequestJoin(code, clientID string, now time.Time) (RoomSnapshot, error)
func (s *Store) Sweep(now time.Time) []ExpiredRoom
```

The room deadline is refreshed by authenticated application activity, not every ping. WebRTC progress does not automatically reach Go: browsers send a bounded `room_activity` message while a transfer is active. The absolute lifetime still ends the room. These are intentional resource bounds, even if an exceptionally slow transfer is interrupted.

## Trust and pairing

A six-digit code has only one million possibilities. Generate it securely, expire it, limit guesses and require host confirmation before pairing. A room's opaque random ID is not permission to join. Route messages from the server's connection-bound role; ignore claimed sender IDs. There is no refresh/resume token in the initial design: reload means a new room.

Full-MVP QR links use a separate random guest invite of at least 128 bits in the URL fragment. The host's authority remains attached to its WS connection and is never encoded. Read then remove the fragment with `history.replaceState`. Fragments avoid ordinary HTTP request leakage, but page scripts/extensions and screenshots can still expose them. Invalidate the invite when pairing completes or the room expires. Host confirmation applies to both join methods.

The UI should ask the host to confirm the intended join and show a matching random confirmation phrase to both devices. Comparing that phrase out of band reduces accidental pairing; it is not cryptographic identity verification against a compromised signaling service. Codes/QR are for users communicating through a trusted channel. A sophisticated malicious signaling server or malicious frontend can compromise endpoint trust; do not market this as independently authenticated secure messaging.

WebRTC data channels use encrypted transport. TURN forwards encrypted traffic and can observe addresses, timing and traffic volume. The Go app sees room events and signaling, including network metadata, even without seeing files. No promise of anonymity or zero metadata is justified. See [data channel security and behavior](https://developer.mozilla.org/en-US/docs/Web/API/WebRTC_API/Using_data_channels).

## File memory and browser boundaries

Send using bounded `File.slice` reads. Receive into Blob parts only within the declared cap and actual byte budget. In-memory Blob construction is not a universal disk stream. Full-file `SubtleCrypto.digest` requires input in memory. This build instead uses vendored incremental SHA-256 with a single evolving hash state; it does not concatenate chunk digests. See [digest limitations](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/digest).

Current user-requested defaults: 100 MiB/file, 500 MiB/room and 20 files. Incremental sender/receiver SHA-256 avoids another whole-file hash buffer; physical-device memory validation remains outstanding. The receiver holds one file at a time and does not accept the next until the previous download is saved/dismissed and resources released. A malicious peer cannot be trusted to enforce the advertised cap; receiver counters and frame checks enforce it again.

| Feature | Cross-browser approach | Limitation and fallback |
|---|---|---|
| File selection | `<input type="file">` | Mobile selection UX differs; avoid assuming filesystem paths |
| File receipt | Blob and explicit download action | Memory cap needed; receiving cannot prove saving to disk |
| Direct disk write | Optional later enhancement | Do not require `showSaveFilePicker`; support/permissions vary |
| QR pairing | Render invite; scan with native camera | No in-app camera permission required |
| Background transfers | Foreground only | Mobile OS/tab suspension can interrupt; document clearly |
| Network transitions | Fail and start a new room | No transparent resume in MVP |

Check individual APIs and actual devices rather than treating the entire [File System API](https://developer.mozilla.org/en-US/docs/Web/API/File_System_API) as universally available. A localhost secure-context exception on one computer does not apply to a phone opening `http://192.168.x.x`.

## Decisions and alternatives

| Decision | Reason | Revisit when |
|---|---|---|
| Standard `net/http` | Fewer concepts and dependencies | Chi genuinely simplifies growing routes |
| In-memory state | Rooms are temporary, one instance | Multiple instances justified by measured load or uptime requirement |
| No Redis initially | It adds failure modes without current benefit | Need shared room state **and** cross-node socket delivery; Redis alone does not route WS messages |
| One reliable ordered channel | Simple ordering and one active file | Independent control/data scheduling is demonstrably needed |
| No auto reconnect/resume | Avoid stale identity and partial state | Users show frequent recoverable failure and protocol can safely resume |
| Caddy + one Go container | Same origin and simple deployment | Operational evidence requires a split |
| Coturn separate service on same VM initially | UDP support and clear resource boundaries | Relay load/cost or TURN TLS 443 needs a separate IP/host |
| Sequential file queue | Bounds receiver memory and consent complexity | Parallelism is measured to help without hurting mobile reliability |

No server file fallback is planned. A failed peer connection produces an honest error and retry path, not a silent upload.
