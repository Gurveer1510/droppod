export const LIMITS = Object.freeze({
  file: 100 * 1048576,
  batch: 500 * 1048576,
  files: 20,
  chunk: 16384,
  high: 262144,
  low: 65536,
  control: 8192,
});
export const UUID =
  /^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$/i;
export const bytes = (n) =>
  n < 1024
    ? `${n} B`
    : n < 1048576
      ? `${(n / 1024).toFixed(1)} KiB`
      : `${(n / 1048576).toFixed(1)} MiB`;
export function integer(n, max = 0xffffffff, min = 0) {
  return Number.isSafeInteger(n) && n >= min && n <= max;
}
export function exact(value, keys) {
  if (
    !value ||
    typeof value !== "object" ||
    Array.isArray(value) ||
    Object.keys(value).some((k) => !keys.includes(k))
  )
    throw new Error("Invalid message fields");
}
export function safeName(name) {
  return (
    typeof name === "string" &&
    name.length > 0 &&
    new TextEncoder().encode(name).length <= 255 &&
    !/[\\/\x00-\x1f\x7f]/.test(name) &&
    name !== "." &&
    name !== ".."
  );
}
export function downloadName(name) {
  return name.replace(/[<>:"|?*]/g, "_").replace(/[. ]+$/g, "") || "download";
}
export function chunkSize(maxMessageSize, peerLimit = LIMITS.chunk) {
  const n =
    Number.isFinite(maxMessageSize) && maxMessageSize > 0
      ? Math.min(LIMITS.chunk, peerLimit, maxMessageSize - 20)
      : Math.min(LIMITS.chunk, peerLimit);
  if (!integer(n, LIMITS.chunk, 1))
    throw new Error("Connection message size is too small");
  return n;
}
export async function digest(buffer) {
  const hash = await crypto.subtle.digest("SHA-256", buffer);
  return Array.from(new Uint8Array(hash), (b) =>
    b.toString(16).padStart(2, "0"),
  ).join("");
}
