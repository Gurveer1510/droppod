import { test } from "node:test";
import assert from "node:assert/strict";
import { encodeChunk, decodeChunk } from "../codec.js";
import { safeName, chunkSize, digest } from "../policy.js";
import { waitCapacity, Progress } from "../channel.js";
import { Transfer } from "../transfer.js";

class Channel extends EventTarget {
  constructor() {
    super();
    this.readyState = "open";
    this.bufferedAmount = 0;
    this.bufferedAmountLowThreshold = 0;
    this.sent = [];
  }
  send(data) {
    this.sent.push(data);
    queueMicrotask(() => {
      if (this.peer?.readyState === "open") {
        const event = new Event("message");
        event.data = data;
        this.peer.dispatchEvent(event);
      }
    });
  }
}
async function until(fn) {
  for (let i = 0; i < 500; i++) {
    if (fn()) return;
    await new Promise((r) => setTimeout(r, 2));
  }
  throw new Error("Condition timed out");
}
async function pair(policy = { file: 1048576, batch: 2097152, files: 10 }) {
  const a = new Channel(),
    b = new Channel();
  a.peer = b;
  b.peer = a;
  const errors = [],
    updates = [],
    downloads = [];
  let offered;
  const options = {
    onUpdate: (v) => updates.push(v),
    onOffer: (v) => {
      offered = v;
    },
    onDownload: (v) => downloads.push(v),
    onQueue: () => {},
    onFatal: (e) => errors.push(e),
    report: () => {},
  };
  const sender = new Transfer(
      a,
      { sctp: { maxMessageSize: 65536 } },
      "host",
      policy,
      options,
    ),
    receiver = new Transfer(
      b,
      { sctp: { maxMessageSize: 65536 } },
      "guest",
      policy,
      options,
    );
  await until(() => sender.limits && receiver.limits);
  return {
    a,
    b,
    sender,
    receiver,
    errors,
    updates,
    downloads,
    get offered() {
      return offered;
    },
  };
}
test("chunk framing preserves raw bytes and rejects corruption", () => {
  const bytes = Uint8Array.from([0, 128, 255, 1]);
  const frame = encodeChunk(7, 0, bytes);
  assert.deepEqual(decodeChunk(frame, 7, 0, 4), bytes);
  for (const change of [
    (v) => v.setUint16(0, 0),
    (v) => v.setUint8(2, 2),
    (v) => v.setUint8(3, 2),
    (v) => v.setUint32(4, 8),
    (v) => v.setUint32(8, 1),
    (v) => v.setUint32(12, 100),
    (v) => v.setUint32(16, 1),
  ]) {
    const bad = frame.slice(0);
    change(new DataView(bad));
    assert.throws(() => decodeChunk(bad, 7, 0, 4));
  }
  assert.throws(() => decodeChunk(new ArrayBuffer(2), 7, 0, 4));
  assert.throws(() => decodeChunk(frame, 7, 0, 3));
  assert.throws(() => encodeChunk(0, 0, bytes));
  assert.throws(() => encodeChunk(1, 0, new Uint8Array(16385)));
});
test("names, chunk negotiation and progress boundaries", () => {
  assert(safeName("<img onerror=alert(1)>.txt"));
  for (const name of [
    "../x",
    "a/b",
    "a\\b",
    "\u0000bad",
    "..",
    "x".repeat(256),
  ])
    assert(!safeName(name));
  assert.equal(chunkSize(1024), 1004);
  assert.equal(chunkSize(0), 16384);
  assert.throws(() => chunkSize(20));
  const p = new Progress(100);
  p.time = 1000;
  assert.equal(p.update(50, 2000).rate, 50);
  assert.equal(p.update(100, 3000).eta, 0);
  assert.throws(() => p.update(99));
  assert.throws(() => p.update(101));
  assert.equal(new Progress(0).update(0).eta, null);
});
test("send capacity waits, rechecks, cancels and times out", async () => {
  const c = new Channel();
  c.bufferedAmount = 262144;
  let resolved = false;
  const abort = new AbortController();
  const waiting = waitCapacity(c, 50, abort.signal).then(() => {
    resolved = true;
  });
  await Promise.resolve();
  assert(!resolved);
  c.bufferedAmount = 0;
  c.dispatchEvent(new Event("bufferedamountlow"));
  await waiting;
  c.bufferedAmount = 262144;
  const cancelled = waitCapacity(c, 50, abort.signal);
  abort.abort();
  await assert.rejects(cancelled, /cancelled/);
  await assert.rejects(waitCapacity(c, 50, null, 5), /timed out/);
  c.readyState = "closed";
  await assert.rejects(waitCapacity(c, 50), /closed/);
});
for (const length of [0, 1, 16383, 16384, 16385, 1048576])
  test(`approved ${length}-byte file has an identical digest`, async () => {
    const p = await pair();
    const original = Uint8Array.from({ length }, (_, i) => (i * 31) % 256);
    await p.sender.addFiles([new File([original], `fixture-${length}.bin`)]);
    await until(() => p.receiver.current?.state === "offered");
    assert.equal(p.receiver.current.received, 0);
    assert(!p.a.sent.some((d) => d instanceof ArrayBuffer));
    p.receiver.accept();
    await until(
      () => p.sender.current?.state === "completed" || p.errors.length,
    );
    assert.deepEqual(p.errors, []);
    const download = p.downloads.find(Boolean);
    assert(download);
    const arrived = await (await fetch(download.url)).arrayBuffer();
    assert.equal(await digest(arrived), await digest(original));
    p.receiver.release();
    await until(() => p.sender.current === null);
    p.sender.close();
    p.receiver.close();
  });
test("sequential queue waits for download release and enforces batch budgets", async () => {
  const p = await pair({ file: 100, batch: 150, files: 3 });
  await p.sender.addFiles([
    new File(["hello"], "first.txt"),
    new File(["world"], "second.txt"),
  ]);
  await until(() => p.receiver.current);
  p.receiver.accept();
  await until(() => p.sender.current?.state === "completed");
  assert.equal(p.sender.queue.length, 1);
  assert.equal(p.receiver.current.name, "first.txt");
  p.receiver.release();
  await until(() => p.receiver.current?.name === "second.txt");
  p.receiver.reject();
  await until(() => p.sender.current === null);
  await assert.rejects(
    p.sender.addFiles([new File([new Uint8Array(101)], "big.bin")]),
    /at most/,
  );
  p.sender.close();
  p.receiver.close();
});
test("bytes before consent, digest mismatch, replay and invalid controls fail closed", async () => {
  {
    const p = await pair();
    await p.sender.addFiles([new File(["hello"], "a.txt")]);
    await until(() => p.receiver.current);
    p.a.send(encodeChunk(1, 0, new Uint8Array([1])));
    await until(() => p.errors.length);
    assert.match(p.errors[0], /Invalid/);
    p.sender.close();
    p.receiver.close();
  }
  {
    const p = await pair();
    const send = p.a.send.bind(p.a);
    p.a.send = (d) => {
      if (d instanceof ArrayBuffer) {
        d = d.slice(0);
        new Uint8Array(d)[20] ^= 255;
      }
      send(d);
    };
    await p.sender.addFiles([new File(["hello"], "a.txt")]);
    await until(() => p.receiver.current);
    p.receiver.accept();
    await until(() => p.errors.length);
    assert.match(p.errors[0], /checksum/);
    assert(!p.downloads.some(Boolean));
    p.sender.close();
    p.receiver.close();
  }
  {
    const p = await pair();
    p.a.send(
      JSON.stringify({
        v: 1,
        type: "capabilities",
        transfer_id: 0,
        payload: {},
      }),
    );
    await until(() => p.errors.length);
    p.sender.close();
    p.receiver.close();
  }
});
test("cancel releases partial state and does not resurrect completion", async () => {
  const p = await pair();
  await p.sender.addFiles([new File(["hello"], "a.txt")]);
  await until(() => p.receiver.current);
  p.receiver.cancel();
  await until(() => p.sender.current === null);
  assert.equal(p.receiver.current, null);
  assert.equal(p.receiver.url, null);
  assert.deepEqual(p.errors, []);
  p.sender.close();
  p.receiver.close();
});

test("bounded file reads preserve a short final frame and negotiated message limits", async () => {
  const p = await pair();
  const n = 512 * 1024 + 77;
  const file = new File([new Uint8Array(n)], "batch.bin");
  const reads = [];
  const slice = file.slice.bind(file);
  file.slice = (start, end) => {
    reads.push([start, end]);
    return slice(start, end);
  };
  try {
    p.sender.pc.sctp.maxMessageSize = 8020;
    await p.sender.addFiles([file]);
    await until(() => p.receiver.current?.state === "offered");
    reads.length = 0;
    p.receiver.accept();
    await until(() => p.sender.current?.state === "completed" || p.errors.length);
    assert.deepEqual(p.errors, []);
    assert.deepEqual(reads, [[0, 524288], [524288, n]]);
    const frames = p.a.sent.filter(d => d instanceof ArrayBuffer);
    assert(frames.every(d => d.byteLength <= 8020));
    assert.equal(frames.at(-1).byteLength, 97);
  } finally {
    p.sender.close();
    p.receiver.close();
  }
});
