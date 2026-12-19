# Proposed droppod v1 protocol

This is the design contract used by the implementation. JSON control messages and binary chunk framing are intentionally separate. All fields, transitions and limits are validated on receipt, even if our own sender generates them correctly. The implementation notes below document the additional coordination needed for cancellation and download release.

## Implemented v1 coordination extensions

- `ready_next`: receiver → sender, matching `transfer_id`, empty payload. Sent only after a completed file's download has started and the user explicitly releases it, or explicitly discards it. The sender waits after `complete`; it must not send the next offer before this event. Downloads cannot be silently revoked to make room for the next file.
- `cancel_ack`: peer → cancelling peer, matching `transfer_id`, empty payload. When a receiver cancels, it drops retained parts, drains already-in-flight validated chunks without storing them, and waits at most five seconds for the sender to stop its producer and acknowledge on the same ordered channel. Only then is the receiver idle. Sender-originated cancellation is already ordered after its chunks. This handles independent transport directions without letting late bytes contaminate a new transfer.
- Capabilities always require SHA-256 in this build. There is no silent downgrade. The user raised defaults and maximums to 100 MiB/file, 500 MiB/room and 20 files. Lower environment overrides are supported. Incremental hashing avoids another whole-file hash allocation; physical-device memory validation remains outstanding.
- Canceled/rejected offers consume declared budgets. A peer cancellation also clears the sender's queued files; users can select another file after cleanup if room budgets permit.

## Common limits and lifetimes

All sizes are byte counts; KiB = 1024 bytes, MiB = 1048576 bytes. These are starting policy choices, not measured optimums.

| Item | Proposed policy |
|---|---|
| Room membership | One host, one pending or confirmed guest |
| Room lifetime | 10 min idle, 60 min absolute; 30 s pending-join confirmation |
| Room activity | Authenticated client report at most once/30 s while active; accepted at most once/15 s; WS ping does not renew idle TTL |
| Room budget | 100 rooms and 200 connections per instance initially; fail closed at cap |
| Signal message | 64 KiB maximum UTF-8 envelope; SDP max 48 KiB; one SDP per role per attempt |
| ICE | 256 messages per attempt; candidate string max 2 KiB; bounded early-candidate queue |
| WS outbound queue | 32 messages/client; close on overflow; 5 s write deadline |
| Signaling rates | 20 messages/s burst 40 per connection, plus room creation/join limits |
| Create/join | 3 creates/min/IP burst 3; 5 joins/min/IP burst 5; 20 joins/room/min; 10 connections/IP |
| Limiter memory | At most 10,000 IP buckets, expire after 15 min idle; reject new buckets at cap |
| JSON data-channel control | 8 KiB max; name max 255 UTF-8 bytes; MIME max 128 ASCII bytes |
| File/batch | Current defaults/maxima: 20 files, 100 MiB each, 500 MiB total; one current receiver file retained |
| Binary payload | Up to 16 KiB, additionally limited by negotiated SCTP maxMessageSize minus header |
| Send queue | High water 256 KiB; low water 64 KiB, frame-inclusive |
| Deadlines | Negotiation 30 s; file consent 60 s; no received-byte progress 30 s; final completion ACK 15 s |
| Recovery | 10 s grace for ICE disconnected; immediate abort for failed/channel close; fresh room after terminal loss |

NAT-shared IPs can cause false-positive limits; record aggregate limit hits and adjust after measurement. IP limits are not identity. Also bound global attempts, connections and TURN allocations. Configure these constants centrally rather than scattering magic values.

## Implemented nearby discovery

Discovery is a network hint, not LAN identity proof. Only configured trusted proxies supply original addresses. Canonical ngrok origins auto-trust loopback and use the final XFF element; other origins retain explicit trusted-hop configuration. No client-supplied network identifier is accepted. Private IPv4 /24, public IPv4 exact NAT address and IPv6 /64 define ephemeral groups. Loopback is grouped locally. No raw address is included in discovery events.

| Message | Payload / authorization |
|---|---|
| `set_presence` | `name` (optional anonymous default; max 32 Unicode letters/digits/spaces/dashes/underscores and 80 UTF-8 bytes), `kind` (`computer`, `phone`, `tablet`), `visible` boolean |
| `discover_devices` | Empty; refresh presence and return a list |
| `device_list` | Server response/push: `self`, `devices` (max 24), `visible`, `truncated`; devices contain only `device_id`, `name`, `kind` |
| `connect_device` | `device_id`; both devices must be active, visible, available and in the same server-derived group |
| `connection_requested` | Response to requester with `device_name` |
| `connection_request` | Event to receiver with `pending_id`, `device_name` |
| `accept_device` / `reject_device` | Exact `pending_id`; only that pending receiver, within 30 seconds |

A request atomically reserves a room and both devices. Acceptance assigns requester as host/file sender and receiver as guest, then uses the existing paired/SDP/ICE protocol. Manual `confirm_join` cannot approve discovery requests. Reject, timeout, cancellation or disconnect clears them. Busy/hidden devices are excluded. Presence refreshes every 15 seconds, expires after 45 seconds, and bounded lists are diffed once per second. IDs expire with the connection. Existing room/rate/queue limits apply. The metric ledger now caps at 20 file events.

## Signaling transport

Use same-origin `/ws` over WSS publicly (WS on localhost only). Validate the browser origin against a configured canonical origin; do not build policy from untrusted Host or forwarded headers. Initial identity is a random server-issued connection ID, held in memory and not reusable after disconnect. Code, room ID or client-supplied `from` cannot authorize a relay.

Envelope:

```json
{"v":1,"type":"join_room","request_id":"request-7","payload":{"code":"004281"}}
```

`v` must equal 1. `type` is an allowlisted string. `request_id` is a bounded correlation string (1–64 ASCII characters), not authorization or a uniqueness guarantee. Reject malformed JSON, trailing values, wrong field types, unknown fields and oversize frames. Server responses echo request IDs for direct requests; unsolicited events can omit them. Avoid arbitrary echo of user-provided error text.

| Message | Direction | Payload and rules |
|---|---|---|
| `hello` | Server → client | `client_id`, policy version; no room authority implied |
| `create_room` | Host → server | Empty payload; only when client has no room |
| `room_created` | Server → host | `room_id`, six-digit string `code`, `expires_at`; MVP also `invite_token` |
| `join_room` | Guest → server | Exactly one of `code` or `invite_token`; neither logged |
| `join_pending` | Server → guest | Pending deadline; generic status, no room member details |
| `join_requested` | Server → host | Server-generated `pending_id`; no untrusted identity claim |
| `confirm_join` / `reject_join` | Host → server | Exact `pending_id`, verify host owns this room and pending slot |
| `paired` | Server → both | `room_id`, assigned `role`, random matching confirmation phrase; invalidate code/invite atomically. Clients connecting to `/ws?ice=inline` receive their own `ice_config` here after approval. This counts as the first issuance. Older clients still request it separately. |
| `ice_config_request` | Either paired client → server | Empty payload; full MVP only; bound per-client issuance |
| `ice_config` | Server → requesting client | STUN/TURN URLs, short-lived username/credential and expiry; never shared static secret |
| `offer` | Host → other via server | `attempt_id`, `description:{type:"offer",sdp}`; only once per attempt |
| `answer` | Guest → host via server | Same `attempt_id`, `description:{type:"answer",sdp}`; only after offer |
| `ice_candidate` | Either → other via server | `attempt_id`, `candidate` object from `toJSON()`, or null end marker |
| `room_activity` | Either paired client → server | Empty payload; throttled refresh within absolute lifetime |
| `leave_room` | Either → server | Empty; close room and notify peer |
| `peer_left` / `room_expired` | Server → remaining members | Fixed reason enum; close browser peer/transfer |
| `metrics_report` | Paired client → server | Full MVP: channel-open, accepted-file and terminal-file observations; schema below; bounded/deduplicated |
| `error` | Server → client | Fixed `code`, safe display message, related request ID if present |

Suggested safe errors: `invalid_message`, `room_unavailable`, `not_authorized`, `rate_limited`, `capacity_reached`, `invalid_state`, `unsupported_version`. Wrong, expired, consumed or full codes all return `room_unavailable`. Codes remain strings to preserve zeros. Never disclose a list of valid rooms.

Host generates a random attempt ID (UUID string, 36 characters), server binds it on first valid offer, and subsequent answer/candidates must match. Initial MVP allows one attempt per room; failure creates a new room. A null candidate marks end-of-candidates for that attempt. Candidate queues drain only after `setRemoteDescription` resolves, and stale attempts are discarded. This avoids a common [addIceCandidate ordering failure](https://developer.mozilla.org/en-US/docs/Web/API/RTCPeerConnection/addIceCandidate).

No server `send_to` arbitrary ID field exists. Server determines the destination from room membership and stamps events with trusted context. Clients cannot pretend to be another member by choosing an ID in JSON.

## Data channel transport

One channel named `droppod-v1`, reliable and ordered: do not set `maxRetransmits` or `maxPacketLifeTime`. Set `binaryType = "arraybuffer"`. JSON messages are strings; binary messages are ArrayBuffers. Reliability gives transport delivery ordering while alive; an application ACK still tells us whether the receiver accepted and verified the file.

Control envelope:

```json
{"v":1,"type":"file_offer","transfer_id":1,"payload":{"name":"notes.pdf","size":48221,"mime":"application/pdf","sha256":"64 lowercase hex characters in full MVP"}}
```

The digest shown above is an illustrative placeholder, not a valid digest value. Preview omits `sha256`; full-MVP capability negotiation makes SHA-256 required for that release. Full-MVP offers additionally carry `event_id`, a fresh random UUID shared with the receiver solely for ephemeral metric deduplication. Never quietly accept an absent digest when integrity checking was negotiated.

| Message | Sender | Meaning |
|---|---|---|
| `capabilities` | Both, first | `protocol:1`, `max_file_bytes`, `max_batch_bytes`, `max_files`, `max_chunk_payload`, `sha256:boolean`; negotiate minima and agreed digest mode |
| `text` | Either, phase 5 exercise | UTF-8 text ≤1 KiB; may remove from launch UI |
| `file_offer` | Host | Fresh positive `transfer_id`, filename, byte size, MIME, optional/required digest as negotiated |
| `accept` / `reject` | Receiver | Matching ID; reason from fixed list; accept only after user action |
| `received` | Receiver | Monotonic cumulative `received_bytes` (≤size); at most 4/s plus final progress |
| `file_end` | Sender | Matching ID and `total_bytes`; queued only after all chunks |
| `complete` | Receiver | Exact `received_bytes`, `verified` boolean, digest if negotiated; only after end, exact length and digest check |
| `cancel` | Either | Matching ID; fixed `reason` such as `user_cancelled`; idempotent |
| `transfer_error` | Either | Matching ID; `code` such as `invalid_chunk`, `size_limit`, `digest_mismatch`, `timeout` |

The host increments transfer IDs monotonically (uint32, never zero, never reuse within connection; exhaustion ends room). One outstanding offer/transfer per channel. MVP multiple files use repeated offers with separate user acceptance; no extra batch wire message is required. Both peers track accepted/offered count and declared batch bytes locally; proposed batch limits are enforced before accepting each offer. A fresh room resets batch budgets. This is not a relay bandwidth quota.

Receiving metadata is allowed before approval; receiving binary content is not. While awaiting consent, reject any binary frame as protocol violation. Reject NaN, fractional, negative or non-safe-integer byte counts, invalid IDs, overlong filenames and path separators/control characters in suggested download names. Show harmless sanitized names as text; do not insert names into HTML or execute their content. MIME is advisory.

## Binary chunk frame

All integers are unsigned, big-endian. Every data-channel binary message is exactly one complete frame; the receiver does not reconstruct WebSocket/TCP-style stream boundaries. Header is 20 bytes:

| Byte range | Width | Field |
|---|---|---|
| 0–1 | 2 | Magic bytes `0x44 0x46` (DF) |
| 2 | 1 | Frame version 1 |
| 3 | 1 | Kind 1 = file chunk |
| 4–7 | 4 | Transfer ID uint32 |
| 8–11 | 4 | Byte offset uint32 |
| 12–15 | 4 | Payload length uint32 |
| 16–19 | 4 | Reserved, must be zero |
| 20 onward | declared length | Raw bytes |

Uint32 offsets intentionally limit this protocol to files under 4 GiB; current caps are far smaller. A future large-file version must change or explicitly constrain framing. Validate total frame length before allocating/copying; transfer ID must be active, offset must equal expected offset, payload length must be positive and within limits, and offset+length cannot exceed approved size. Any violation fails the active transfer and closes the channel for hostile/desynchronized framing. Zero-byte files send no binary frames, only `file_end`.

Use a DataView for header encoding and a Uint8Array for payload copying. Never treat binary as Unicode or base64 it. A reliable ordered channel makes duplicate/out-of-order chunks a protocol error, not a reason to grow an arbitrary reorder map.

## Chunking and backpressure pseudocode

`maxMessageSize` is the negotiated message limit, not an ideal chunk size. For a finite positive limit use `min(16384, maxMessageSize - 20)`; zero can mean no negotiated limit, so retain the conservative 16 KiB policy. If the limit cannot fit a header plus payload, stop with an unsupported-connection error. Handle unavailable SCTP details conservatively and catch send errors. See [data-channel message-size guidance](https://developer.mozilla.org/en-US/docs/Web/API/WebRTC_API/Using_data_channels).

```text
require channel open, receiver accepted, and no other sender loop
while offset < approved size:
    check not cancelled and deadline not exceeded
    choose payload length within negotiated and policy bounds
    await capacity for (20 + payload length), cancellably
    read just this file slice
    recheck cancellation, channel open, and capacity
    encode header + bytes and send
    increment offset only after successful enqueue
send file_end after final chunk on same ordered channel
await complete; do not report success merely because queue drained
```

Capacity wait: set `bufferedAmountLowThreshold` before waiting; install `bufferedamountlow`, `close`, `error`, abort and deadline handlers; immediately recheck capacity after registration; remove every listener/timer when settled. The event is a threshold crossing, so never assume a future event will arrive if the buffer is already low. Enforce `bufferedAmount + nextFrameLength <= highWater` in the single producer. Browser queue accounting does not represent receiver memory or all network buffering. See [bufferedAmount](https://developer.mozilla.org/en-US/docs/Web/API/RTCDataChannel/bufferedAmount).

The sender incrementally hashes 1 MiB file slices before offering. After approval it reads up to 512 KiB at a time, framing each block at the negotiated payload size and checking channel capacity before every send. The receiver incrementally hashes approved chunks and compares the final digest before `complete`. Preview checks exact length and uses external fixture hashes during testing; it must not claim application-level digest verification.

## Transfer state machine

```mermaid
stateDiagram-v2
    [*] --> Idle
    Idle --> AwaitingConsent: valid offer
    AwaitingConsent --> Transferring: user accepts
    AwaitingConsent --> Rejected: user rejects
    AwaitingConsent --> Failed: consent timeout
    Transferring --> Verifying: file_end and exact bytes
    Verifying --> Completed: verification passes and complete sent/received
    Verifying --> Failed: mismatch
    AwaitingConsent --> Cancelled: cancel
    Transferring --> Cancelled: cancel
    Verifying --> Cancelled: cancel before terminal commit
    Transferring --> Failed: timeout or peer loss
    Verifying --> Failed: ACK timeout or peer loss
    Completed --> Idle: download released and next file allowed
    Rejected --> Idle: next offer
    Cancelled --> Idle: channel usable and cleanup complete
    Failed --> [*]: new room required
```

The receiver's Verifying state performs the digest; the sender's corresponding state waits for the completion ACK. Track role-specific substates if helpful. Receiver `Completed` means bytes verified and available for download, not saved to disk. If receiver sent complete but sender never received it, receiver may know success while sender reports unconfirmed failure; distributed systems cannot guarantee both saw the last message. Avoid claiming perfectly synchronized success.

Only one terminal outcome wins per transfer. A cancel after completion is ignored; a completion after cancellation cannot resurrect the transfer. Ignore duplicate cancel safely, but reject unexpected content. Closing the room cancels all active waits and frees partial resources. Do not start the next transfer until cleanup and any pending download-release decision finish.

## Progress and measurement

Sender UI may show bytes queued separately. Main progress and success use cumulative receiver ACKs. Compute `rate = deltaReceivedBytes / deltaMonotonicSeconds`, then smooth over several samples; ETA is `(size - receivedBytes) / rate`. Show “calculating” for zero samples, “stalled” when progress stops, and no divide-by-zero/infinite ETA for empty files. Report throughput in KiB/s or MiB/s with consistent byte units. Reaching 100% bytes can still be “verifying.”

Full-MVP `metrics_report` uses `event_kind` from `channel_open`, `file_accepted`, `file_terminal`. File observations contain the offer's random `event_id` and `transfer_id`; channel-open observations omit them and deduplicate once per room. File-terminal observations contain `outcome` from `completed`, `cancelled`, `failed`; optional fixed coarse `duration_bucket`, `size_bucket`, and `path` (`direct`, `relay`, `unknown`) apply as appropriate. The server derives role from membership, never from a claimed payload role. No filename, MIME, hash, byte buffer, IP, user agent, SDP or ICE is permitted.

The receiver reports `file_accepted` immediately after user approval, then `file_terminal:completed` only after digest verification. Either member can report cancellation; the host can report failures. Keep a bounded per-room ledger of accepted IDs and observed terminal outcomes until expiry. Increment accepted once; receiver-confirmed completion has precedence over an earlier unconfirmed sender failure. Finalize exactly one outcome per accepted event when the room closes, then discard its identifiers, retaining only aggregates. Until finalization, expose pending counts separately. An accepted event with no terminal report finalizes as `unknown`. Reports are untrusted; cap ledger entries at batch count, bound report frequency and validate state/roles. A completely missing acceptance observation is unobservable and can bias the denominator; disclose that limitation. See TESTING for denominators and DEPLOYMENT for retention.
