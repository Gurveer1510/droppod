import { integer, LIMITS } from "./policy.js";
export const HEADER = 20;
export function encodeChunk(id, offset, payload) {
  const data = payload instanceof Uint8Array ? payload : new Uint8Array(payload);
  if (
    !integer(id, 0xffffffff, 1) ||
    !integer(offset) ||
    !integer(data.byteLength, LIMITS.chunk, 1)
  )
    throw new Error("Invalid chunk");
  const buffer = new ArrayBuffer(HEADER + data.byteLength),
    v = new DataView(buffer);
  v.setUint16(0, 0x4446);
  v.setUint8(2, 1);
  v.setUint8(3, 1);
  v.setUint32(4, id);
  v.setUint32(8, offset);
  v.setUint32(12, data.byteLength);
  v.setUint32(16, 0);
  new Uint8Array(buffer, HEADER).set(data);
  return buffer;
}
export function decodeChunk(buffer, id, offset, size, maxChunk = LIMITS.chunk) {
  if (!(buffer instanceof ArrayBuffer) || buffer.byteLength < HEADER)
    throw new Error("Invalid chunk frame");
  const v = new DataView(buffer),
    length = v.getUint32(12);
  if (
    v.getUint16(0) !== 0x4446 ||
    v.getUint8(2) !== 1 ||
    v.getUint8(3) !== 1 ||
    v.getUint32(16) !== 0 ||
    v.getUint32(4) !== id ||
    v.getUint32(8) !== offset ||
    !integer(length, maxChunk, 1) ||
    buffer.byteLength !== HEADER + length ||
    offset + length > size
  )
    throw new Error("Invalid chunk frame");
  return new Uint8Array(buffer, HEADER);
}
