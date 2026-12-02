import { test } from "node:test";
import assert from "node:assert/strict";
import { Transfer } from "../transfer.js";
class Channel extends EventTarget {
  constructor() {
    super();
    this.readyState = "open";
    this.bufferedAmount = 0;
    this.sent = [];
  }
  send(data) {
    this.sent.push(data);
    queueMicrotask(() => {
      const event = new Event("message");
      event.data = data;
      this.peer.dispatchEvent(event);
    });
  }
}
async function until(fn) {
  for (let i = 0; i < 500; i++) {
    if (fn()) return;
    await new Promise((r) => setTimeout(r, 2));
  }
  throw new Error("Timed out");
}
async function pair() {
  const a = new Channel(),
    b = new Channel();
  a.peer = b;
  b.peer = a;
  const errors = [];
  const options = {
    onUpdate: () => {},
    onOffer: () => {},
    onDownload: () => {},
    onQueue: () => {},
    onFatal: (e) => errors.push(e),
    report: () => {},
  };
  const sender = new Transfer(
      a,
      {},
      "host",
      { file: 1048576, batch: 2097152, files: 4 },
      options,
    ),
    receiver = new Transfer(
      b,
      {},
      "guest",
      { file: 1048576, batch: 2097152, files: 4 },
      options,
    );
  await until(() => sender.limits && receiver.limits);
  return { a, b, sender, receiver, errors };
}
test("receiver cancellation aborts a pressure-paused writer and drains before reuse", async () => {
  const p = await pair();
  await p.sender.addFiles([new File([new Uint8Array(65536)], "first.bin")]);
  await until(() => p.receiver.current?.state === "offered");
  p.a.bufferedAmount = 262144;
  p.receiver.accept();
  await until(() => p.sender.current?.state === "sending");
  p.receiver.cancel();
  await until(() => !p.receiver.current && !p.sender.current);
  assert.deepEqual(p.errors, []);
  p.a.bufferedAmount = 0;
  await p.sender.addFiles([new File(["next"], "next.txt")]);
  await until(() => p.receiver.current?.name === "next.txt");
  p.receiver.accept();
  await until(() => p.sender.current?.state === "completed");
  assert.deepEqual(p.errors, []);
  p.sender.close();
  p.receiver.close();
});
test("sender cancellation before an offer does not send an unknown cancellation", async () => {
  const p = await pair();
  const pending = p.sender.addFiles([
    new File([new Uint8Array(1048576)], "hashing.bin"),
  ]);
  p.sender.cancel();
  await pending;
  await new Promise((r) => setTimeout(r, 5));
  assert(
    !p.a.sent.some(
      (d) => typeof d === "string" && JSON.parse(d).type === "cancel",
    ),
  );
  assert.equal(p.receiver.current, null);
  assert.deepEqual(p.errors, []);
  p.sender.close();
  p.receiver.close();
});
test("late complete after cancellation cannot resurrect a transfer", async () => {
  const p = await pair();
  await p.sender.addFiles([new File(["abc"], "cancel.txt")]);
  await until(() => p.receiver.current);
  const c = p.sender.current;
  p.sender.cancel();
  await until(() => !p.receiver.current);
  p.b.send(
    JSON.stringify({
      v: 1,
      type: "complete",
      transfer_id: c.id,
      payload: { received_bytes: 3, verified: true, sha256: c.hash },
    }),
  );
  await new Promise((r) => setTimeout(r, 5));
  assert.equal(p.sender.current, null);
  assert.deepEqual(p.errors, []);
  p.sender.close();
  p.receiver.close();
});
