import { test } from "node:test";
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { Transfer } from "../transfer.js";
import { LIMITS } from "../policy.js";
class Channel extends EventTarget {
  constructor() {
    super();
    this.readyState = "open";
    this.bufferedAmount = 0;
    this.binaryBytes = 0;
  }
  send(data) {
    const bytes =
      data instanceof ArrayBuffer
        ? data.byteLength
        : new TextEncoder().encode(data).length;
    if (data instanceof ArrayBuffer) this.binaryBytes += bytes;
    this.bufferedAmount += bytes;
    setImmediate(() => {
      const previous = this.bufferedAmount;
      this.bufferedAmount -= bytes;
      const e = new Event("message");
      e.data = data;
      this.peer.dispatchEvent(e);
      if (
        previous > this.bufferedAmountLowThreshold &&
        this.bufferedAmount <= this.bufferedAmountLowThreshold
      )
        this.dispatchEvent(new Event("bufferedamountlow"));
    });
  }
}
async function until(fn) {
  const end = Date.now() + 30000;
  while (Date.now() < end) {
    if (fn()) return;
    await new Promise((r) => setTimeout(r, 2));
  }
  throw new Error("Transfer timed out");
}
test(
  "100 MiB transfer verifies and produces an independently identical download",
  { timeout: 40000 },
  async () => {
    const a = new Channel(),
      b = new Channel();
    a.peer = b;
    b.peer = a;
    const errors = [];
    let download;
    const options = {
      onUpdate: () => {},
      onOffer: () => {},
      onQueue: () => {},
      onDownload: (v) => {
        if (v) download = v;
      },
      onFatal: (e) => errors.push(e),
      report: () => {},
    };
    const sender = new Transfer(a, {}, "host", LIMITS, options),
      receiver = new Transfer(b, {}, "guest", LIMITS, options);
    try {
      await until(() => sender.limits && receiver.limits);
      const block = new Uint8Array(1048576).fill(47),
        expected = createHash("sha256");
      for (let i = 0; i < 100; i++) expected.update(block);
      const file = new File(Array(100).fill(block), "100-mib.bin");
      assert.equal(file.size, LIMITS.file);
      await sender.addFiles([file]);
      await until(() => receiver.current?.state === "offered");
      assert.equal(a.binaryBytes, 0);
      receiver.accept();
      await until(() => sender.current?.state === "completed" || errors.length);
      assert.deepEqual(errors, []);
      assert(download);
      const response = await fetch(download.url),
        actual = createHash("sha256");
      let total = 0;
      for await (const chunk of response.body) {
        actual.update(chunk);
        total += chunk.byteLength;
      }
      assert.equal(total, LIMITS.file);
      assert.equal(actual.digest("hex"), expected.digest("hex"));
      receiver.release();
      await until(() => sender.current === null);
      await assert.rejects(
        sender.addFiles([{ name: "too-large.bin", size: LIMITS.file + 1 }]),
        /at most/,
      );
      await assert.rejects(
        sender.addFiles(
          Array.from({ length: 21 }, (_, i) => ({ name: `${i}.txt`, size: 0 })),
        ),
        /20 file/,
      );
      await assert.rejects(
        sender.addFiles(
          Array.from({ length: 5 }, (_, i) => ({
            name: `batch-${i}.bin`,
            size: LIMITS.file,
          })),
        ),
        /Batch limit/,
      );
    } finally {
      sender.close();
      receiver.close();
    }
  },
);
