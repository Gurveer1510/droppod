import { test } from "node:test";
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { digestBlob, createSHA256, hex } from "../hash.js";
import { LIMITS } from "../policy.js";
test("incremental SHA-256 matches independent vectors and empty files", async () => {
  for (const text of ["", "abc", "Hello 🌏", "x".repeat(1048577)]) {
    const blob = new Blob([text]);
    assert.equal(
      await digestBlob(blob),
      createHash("sha256").update(text).digest("hex"),
    );
  }
  const h = createSHA256();
  h.update(new TextEncoder().encode("a"));
  h.update(new TextEncoder().encode("bc"));
  assert.equal(
    hex(h.digest()),
    "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
  );
});
test("100 MiB hashing reads bounded slices and cancels promptly", async () => {
  assert.equal(LIMITS.file, 104857600);
  assert.equal(LIMITS.batch, 524288000);
  assert.equal(LIMITS.files, 20);
  const chunk = new Uint8Array(1048576).fill(81),
    native = createHash("sha256");
  let maxRead = 0,
    reads = 0;
  // A generated source avoids allocating a second full 100 MiB test buffer.
  const source = {
    size: LIMITS.file,
    slice(start, end) {
      maxRead = Math.max(maxRead, end - start);
      reads++;
      return new Blob([chunk.subarray(0, end - start)]);
    },
  };
  for (let i = 0; i < 100; i++) native.update(chunk);
  assert.equal(await digestBlob(source), native.digest("hex"));
  assert.equal(maxRead, 1048576);
  assert.equal(reads, 100);
  const abort = new AbortController();
  let progress = 0;
  await assert.rejects(
    digestBlob(source, abort.signal, () => {
      progress++;
      abort.abort();
    }),
    /cancelled/,
  );
  assert.equal(progress, 1);
});
