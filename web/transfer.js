import {
  LIMITS,
  UUID,
  bytes,
  exact,
  integer,
  safeName,
  downloadName,
  chunkSize,
} from "./policy.js";
import { createSHA256, digestBlob, hex } from "./hash.js";
import { encodeChunk, decodeChunk } from "./codec.js";
import { waitCapacity, Progress } from "./channel.js";

const reasons = new Set([
  "user_cancelled",
  "rejected",
  "timeout",
  "invalid_chunk",
  "size_limit",
  "digest_mismatch",
  "invalid_state",
]);
export class Transfer {
  constructor(
    channel,
    pc,
    role,
    policy,
    { onUpdate, onOffer, onDownload, onQueue, onFatal, report },
  ) {
    Object.assign(this, {
      channel,
      pc,
      role,
      onUpdate,
      onOffer,
      onDownload,
      onQueue,
      onFatal,
      report,
    });
    this.policy = { ...LIMITS, ...policy };
    this.limits = null;
    this.current = null;
    this.queue = [];
    this.nextID = 0;
    this.lastID = 0;
    this.count = 0;
    this.total = 0;
    this.closed = false;
    this.url = null;
    this.serial = Promise.resolve();
    this.inbound = 0;
    this.capabilityTimer = setTimeout(
      () => this.fatal("Peer capabilities timed out. Create a new room."),
      10000,
    );
    this.message = (e) => {
      const length =
        e.data instanceof ArrayBuffer
          ? e.data.byteLength
          : typeof e.data === "string"
            ? new TextEncoder().encode(e.data).length
            : Infinity;
      if (
        length >
          (e.data instanceof ArrayBuffer
            ? LIMITS.chunk + 20
            : LIMITS.control) ||
        ++this.inbound > 64
      )
        return this.fatal("Peer exceeded the receive queue limit.");
      this.serial = this.serial
        .then(() => this.receive(e.data))
        .catch(() => this.fatal("Invalid transfer message. Create a new room."))
        .finally(() => {
          this.inbound--;
        });
    };
    channel.addEventListener("message", this.message);
    this.send("capabilities", 0, {
      protocol: 1,
      max_file_bytes: this.policy.file,
      max_batch_bytes: this.policy.batch,
      max_files: this.policy.files,
      max_chunk_payload: LIMITS.chunk,
      sha256: true,
    });
  }
  send(type, id, payload = {}) {
    if (this.closed || this.channel.readyState !== "open")
      throw new Error("Data connection closed");
    const text = JSON.stringify({ v: 1, type, transfer_id: id, payload });
    if (new TextEncoder().encode(text).length > LIMITS.control)
      throw new Error("Control message is too large");
    this.channel.send(text);
  }
  update(state, extra = {}) {
    const c = this.current;
    this.onUpdate({
      state,
      name: c?.name ?? "",
      size: c?.size ?? 0,
      received: c?.progress?.received ?? c?.received ?? 0,
      ...extra,
    });
  }
  arm(ms, reason = "timeout") {
    const c = this.current;
    clearTimeout(c?.timer);
    if (c)
      c.timer = setTimeout(() => {
        if (this.current === c)
          this.fatal(
            reason === "timeout"
              ? "Transfer timed out. Create a new room."
              : reason,
          );
      }, ms);
  }
  metric(kind, c, outcome) {
    this.report({
      event_kind: kind,
      event_id: c.event,
      transfer_id: c.id,
      ...(outcome ? { outcome } : {}),
    });
  }
  async addFiles(files) {
    if (this.role !== "host" || !this.limits)
      throw new Error("Wait for the receiving device to be ready");
    const list = Array.from(files);
    if (!list.length) return;
    if (this.count + this.queue.length + list.length > this.limits.files)
      throw new Error(`This room allows ${this.limits.files} file(s)`);
    if (
      list.some((f) => !safeName(f.name) || !integer(f.size, this.limits.file))
    )
      throw new Error(
        `Each file must be at most ${bytes(this.limits.file)} and have a valid name`,
      );
    const pending = this.queue.reduce((n, f) => n + f.size, 0);
    if (
      this.total + pending + list.reduce((n, f) => n + f.size, 0) >
      this.limits.batch
    )
      throw new Error(`Batch limit is ${bytes(this.limits.batch)}`);
    this.queue.push(...list);
    this.onQueue(this.queue.map((f) => ({ name: f.name, size: f.size })));
    await this.next();
  }
  async next() {
    if (this.closed || this.current || !this.queue.length) return;
    if (this.nextID === 0xffffffff)
      return this.fatal("Transfer ID limit reached");
    const file = this.queue.shift();
    this.onQueue(this.queue.map((f) => ({ name: f.name, size: f.size })));
    const c = (this.current = {
      id: ++this.nextID,
      name: file.name,
      size: file.size,
      file,
      event: crypto.randomUUID(),
      state: "hashing",
      abort: new AbortController(),
      progress: new Progress(file.size),
    });
    this.count++;
    this.total += file.size;
    this.update("Checking file…");
    try {
      let lastPaint = 0;
      c.hash = await digestBlob(file, c.abort.signal, (checked) => {
        if (this.current !== c || performance.now() - lastPaint < 100) return;
        lastPaint = performance.now();
        this.update("Checking file…", { checked });
      });
      if (this.closed || this.current !== c) return;
      c.state = "offered";
      this.send("file_offer", c.id, {
        name: c.name,
        size: c.size,
        mime: /^[\x20-\x7e]{0,128}$/.test(file.type) ? file.type : "",
        sha256: c.hash,
        event_id: c.event,
      });
      this.update("Waiting for receiver approval");
      this.arm(60000);
    } catch {
      if (this.current === c) this.fatal("Could not read the selected file");
    }
  }
  async receive(data) {
    if (this.closed) return;
    if (data instanceof ArrayBuffer) {
      const c = this.current;
      if (
        this.role !== "guest" ||
        !c ||
        !["receiving", "cancelling"].includes(c.state)
      )
        throw new Error("Bytes before consent");
      const chunk = decodeChunk(
        data,
        c.id,
        c.received,
        c.size,
        this.limits.chunk,
      );
      if (c.state === "cancelling") {
        c.received += chunk.byteLength;
        return;
      }
      c.parts.push(chunk);
      c.hasher.update(chunk);
      c.received += chunk.byteLength;
      this.arm(30000);
      const now = performance.now();
      if (now - c.lastAck >= 250 || c.received === c.size) {
        this.send("received", c.id, { received_bytes: c.received });
        c.lastAck = now;
        this.update("Receiving", c.progress.update(c.received));
      }
      return;
    }
    if (
      typeof data !== "string" ||
      new TextEncoder().encode(data).length > LIMITS.control
    )
      throw new Error("Invalid control");
    const m = JSON.parse(data);
    exact(m, ["v", "type", "transfer_id", "payload"]);
    if (m.v !== 1 || typeof m.type !== "string" || !integer(m.transfer_id))
      throw new Error("Invalid envelope");
    const p = m.payload;
    exact(p, Object.keys(p ?? {}));
    if (m.type === "capabilities") {
      exact(p, [
        "protocol",
        "max_file_bytes",
        "max_batch_bytes",
        "max_files",
        "max_chunk_payload",
        "sha256",
      ]);
      if (
        this.limits ||
        m.transfer_id !== 0 ||
        p.protocol !== 1 ||
        p.sha256 !== true ||
        !integer(p.max_file_bytes, LIMITS.file, 1) ||
        !integer(p.max_batch_bytes, LIMITS.batch, 1) ||
        !integer(p.max_files, LIMITS.files, 1) ||
        !integer(p.max_chunk_payload, LIMITS.chunk, 1)
      )
        throw new Error("Invalid capabilities");
      this.limits = {
        file: Math.min(this.policy.file, p.max_file_bytes),
        batch: Math.min(this.policy.batch, p.max_batch_bytes),
        files: Math.min(this.policy.files, p.max_files),
        chunk: Math.min(LIMITS.chunk, p.max_chunk_payload),
      };
      clearTimeout(this.capabilityTimer);
      this.update(this.role === "host" ? "Ready to send" : "Ready to receive");
      return;
    }
    if (!this.limits || m.transfer_id === 0)
      throw new Error("Capabilities required");
    if (m.type === "file_offer") {
      exact(p, ["name", "size", "mime", "sha256", "event_id"]);
      if (
        this.role !== "guest" ||
        this.current ||
        m.transfer_id <= this.lastID ||
        !safeName(p.name) ||
        !integer(p.size, this.limits.file) ||
        typeof p.mime !== "string" ||
        !/^[\x20-\x7e]{0,128}$/.test(p.mime) ||
        typeof p.sha256 !== "string" ||
        !/^[a-f0-9]{64}$/.test(p.sha256) ||
        !UUID.test(p.event_id) ||
        this.count >= this.limits.files ||
        this.total + p.size > this.limits.batch
      )
        throw new Error("Invalid offer");
      this.lastID = m.transfer_id;
      this.count++;
      this.total += p.size;
      this.current = {
        id: m.transfer_id,
        name: p.name,
        size: p.size,
        mime: p.mime,
        hash: p.sha256,
        event: p.event_id,
        state: "offered",
        abort: new AbortController(),
        parts: [],
        received: 0,
        lastAck: 0,
        progress: new Progress(p.size),
      };
      this.update("File needs your approval");
      this.onOffer({ name: p.name, size: p.size });
      this.arm(60000);
      return;
    }
    const c = this.current;
    if (!c || m.transfer_id !== c.id) {
      if (
        [
          "cancel",
          "cancel_ack",
          "accept",
          "reject",
          "received",
          "complete",
          "ready_next",
        ].includes(m.type) &&
        m.transfer_id <= Math.max(this.lastID, this.nextID)
      )
        return;
      throw new Error("Unknown transfer");
    }
    switch (m.type) {
      case "accept":
        exact(p, []);
        if (this.role !== "host" || c.state !== "offered")
          throw new Error("Unexpected acceptance");
        c.state = "sending";
        this.arm(30000);
        this.update("Sending");
        c.task = this.sendFile(c).catch(() => {
          if (this.current === c && !c.abort.signal.aborted)
            this.fatal("File sending failed. Create a new room.");
        });
        break;
      case "reject":
        exact(p, ["reason"]);
        if (
          this.role !== "host" ||
          c.state !== "offered" ||
          !reasons.has(p.reason)
        )
          throw new Error("Unexpected rejection");
        this.update("Receiver declined this file");
        this.clear();
        await this.next();
        break;
      case "received":
        exact(p, ["received_bytes"]);
        if (
          this.role !== "host" ||
          !["sending", "verifying"].includes(c.state) ||
          !integer(p.received_bytes, c.size) ||
          p.received_bytes < c.progress.received
        )
          throw new Error("Invalid progress");
        if (p.received_bytes > c.progress.received && c.state === "sending")
          this.arm(30000);
        this.update(
          c.state === "verifying" ? "Verifying receipt…" : "Sending",
          c.progress.update(p.received_bytes),
        );
        break;
      case "file_end":
        exact(p, ["total_bytes"]);
        if (
          this.role === "guest" &&
          c.state === "cancelling" &&
          p.total_bytes === c.size &&
          c.received === c.size
        )
          return;
        if (
          this.role !== "guest" ||
          c.state !== "receiving" ||
          p.total_bytes !== c.size ||
          c.received !== c.size
        )
          throw new Error("Incomplete file");
        c.state = "verifying";
        this.update("Verifying SHA-256…");
        this.arm(15000);
        {
          const blob = new Blob(c.parts, { type: "application/octet-stream" });
          const hash = hex(c.hasher.digest());
          c.hasher = null;
          if (this.current !== c || this.closed || c.abort.signal.aborted)
            return;
          if (hash !== c.hash)
            return this.fatal(
              "File checksum did not match. Create a new room.",
            );
          clearTimeout(c.timer);
          c.state = "completed";
          c.parts = [];
          this.send("complete", c.id, {
            received_bytes: c.size,
            verified: true,
            sha256: hash,
          });
          this.metric("file_terminal", c, "completed");
          this.url = URL.createObjectURL(blob);
          this.update("Verified · ready to download", { received: c.size });
          this.onDownload({ name: downloadName(c.name), url: this.url });
        }
        break;
      case "complete":
        exact(p, ["received_bytes", "verified", "sha256"]);
        if (
          this.role !== "host" ||
          c.state !== "verifying" ||
          p.received_bytes !== c.size ||
          p.verified !== true ||
          p.sha256 !== c.hash
        )
          throw new Error("Invalid completion");
        clearTimeout(c.timer);
        c.state = "completed";
        c.file = null;
        this.update("Verified by receiver · waiting for download decision", {
          ...c.progress.update(c.size),
          verified: true,
        });
        break;
      case "ready_next":
        exact(p, []);
        if (this.role !== "host" || c.state !== "completed")
          throw new Error("Unexpected release");
        this.update("Transfer complete", { received: c.size, verified: true });
        this.clear();
        await this.next();
        break;
      case "cancel":
      case "transfer_error":
        exact(p, [m.type === "cancel" ? "reason" : "code"]);
        if (!reasons.has(p.reason ?? p.code)) throw new Error("Invalid reason");
        if (c.state === "completed") return;
        if (m.type === "cancel" || this.role === "host")
          this.metric(
            "file_terminal",
            c,
            m.type === "cancel" ? "cancelled" : "failed",
          );
        this.update(
          m.type === "cancel" ? "Transfer cancelled" : "Transfer failed",
        );
        c.abort.abort();
        if (m.type === "cancel") {
          if (this.role === "host") {
            await c.task;
            this.queue = [];
            this.onQueue([]);
          }
          if (!this.closed) this.send("cancel_ack", c.id);
        }
        this.clear();
        if (m.type === "transfer_error")
          return this.fatal("Peer reported a transfer error");
        await this.next();
        break;
      case "cancel_ack":
        exact(p, []);
        if (c.state !== "cancelling")
          throw new Error("Unexpected cancellation acknowledgement");
        this.update("Transfer cancelled");
        this.clear();
        this.onOffer(null);
        break;
      default:
        throw new Error("Unexpected transfer message");
    }
  }
  accept() {
    const c = this.current;
    if (this.role !== "guest" || c?.state !== "offered") return;
    clearTimeout(c.timer);
    c.state = "receiving";
    c.hasher = createSHA256();
    this.send("accept", c.id);
    this.metric("file_accepted", c);
    this.update("Receiving");
    this.onOffer(null);
    this.arm(30000);
  }
  reject() {
    const c = this.current;
    if (this.role !== "guest" || c?.state !== "offered") return;
    this.send("reject", c.id, { reason: "rejected" });
    this.update("File declined");
    this.clear();
    this.onOffer(null);
  }
  cancel() {
    const c = this.current;
    this.queue = [];
    this.onQueue([]);
    if (!c || c.state === "completed") return;
    if (c.state === "cancelling") return;
    if (c.state === "hashing") {
      this.update("Transfer cancelled");
      this.clear();
      return;
    }
    c.abort.abort();
    this.send("cancel", c.id, { reason: "user_cancelled" });
    this.metric("file_terminal", c, "cancelled");
    this.update("Transfer cancelled");
    if (this.role === "guest") {
      c.state = "cancelling";
      c.parts = [];
      c.hasher?.destroy();
      c.hasher = null;
      this.arm(5000);
    } else this.clear();
    this.onOffer(null);
  }
  release() {
    const c = this.current;
    if (this.role !== "guest" || c?.state !== "completed") return;
    this.send("ready_next", c.id);
    this.clear();
    this.onDownload(null);
    this.update("Ready to receive");
  }
  async sendFile(c) {
    const length = chunkSize(this.pc.sctp?.maxMessageSize, this.limits.chunk);
    // Amortize disk reads without changing the negotiated wire frame size.
    const signal = c.abort.signal;
    const active = () => !this.closed && this.current === c && !signal.aborted;
    let burst = 0;
    for (let offset = 0; offset < c.size;) {
      const end = Math.min(offset + 512 * 1024, c.size);
      const block = await c.file.slice(offset, end).arrayBuffer();
      if (!active()) return;
      if (block.byteLength !== end - offset) throw new Error("Incomplete file read");
      const start = offset;
      while (offset < end) {
        const n = Math.min(length, end - offset);
        if (this.channel.bufferedAmount + n + 20 > LIMITS.high) {
          burst = 0;
          await waitCapacity(this.channel, n + 20, signal);
          if (!active()) return;
        }
        // Even a fast, empty channel must yield for cancellation and receive work.
        if (burst === 32) {
          await (globalThis.scheduler?.yield?.() ?? new Promise(resolve => setTimeout(resolve, 0)));
          if (!active()) return;
          burst = 0;
        }
        burst++;
        const payload = new Uint8Array(block, offset - start, n);
        this.channel.send(encodeChunk(c.id, offset, payload));
        offset += n;
      }
    }
    await waitCapacity(this.channel, 512, c.abort.signal);
    if (this.current !== c || c.abort.signal.aborted) return;
    c.state = "verifying";
    this.send("file_end", c.id, { total_bytes: c.size });
    this.update("Waiting for checksum confirmation…");
    this.arm(15000);
  }
  clear() {
    if (this.current) {
      clearTimeout(this.current.timer);
      this.current.abort.abort();
      this.current.parts = [];
      this.current.hasher?.destroy();
      this.current.hasher = null;
      this.current.file = null;
    }
    this.current = null;
    if (this.url) {
      URL.revokeObjectURL(this.url);
      this.url = null;
    }
  }
  fatal(message) {
    if (this.closed) return;
    const c = this.current;
    if (c && c.state !== "completed" && this.role === "host")
      this.metric("file_terminal", c, "failed");
    this.close();
    this.onFatal(message);
  }
  close() {
    if (this.closed) return;
    this.closed = true;
    clearTimeout(this.capabilityTimer);
    this.clear();
    this.queue = [];
    this.channel.removeEventListener("message", this.message);
    this.onQueue([]);
    this.onOffer(null);
    this.onDownload(null);
  }
}
