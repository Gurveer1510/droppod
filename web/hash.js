import { sha256 } from "./vendor/noble/sha2.js";
export const createSHA256 = () => sha256.create();
export const hex = (data) =>
  Array.from(data, (b) => b.toString(16).padStart(2, "0")).join("");
// Reading one bounded slice at a time avoids a second whole-file hash buffer.
export async function digestBlob(blob, signal, onProgress = () => {}) {
  const hash = createSHA256();
  try {
    for (let offset = 0; offset < blob.size; offset += 1048576) {
      if (signal?.aborted) throw new Error("Hashing cancelled");
      const slice = await blob
        .slice(offset, Math.min(blob.size, offset + 1048576))
        .arrayBuffer();
      if (signal?.aborted) throw new Error("Hashing cancelled");
      hash.update(new Uint8Array(slice));
      onProgress(Math.min(blob.size, offset + slice.byteLength));
    }
    return hex(hash.digest());
  } finally {
    hash.destroy();
  }
}
