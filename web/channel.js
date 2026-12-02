import { LIMITS } from "./policy.js";
// A threshold event can be missed before listener registration: check again after.
export function waitCapacity(channel, length, signal, timeout = 30000) {
  return new Promise((resolve, reject) => {
    let timer;
    const finish = (err) => {
      clearTimeout(timer);
      for (const name of ["bufferedamountlow", "close", "error"])
        channel.removeEventListener(name, check);
      signal?.removeEventListener("abort", check);
      err ? reject(err) : resolve();
    };
    const check = (event) => {
      if (event?.type === "error" || event?.type === "close")
        return finish(new Error("Connection closed"));
      if (signal?.aborted) return finish(new Error("Transfer cancelled"));
      if (channel.readyState !== "open")
        return finish(new Error("Connection closed"));
      if (channel.bufferedAmount + length <= LIMITS.high) finish();
    };
    if (length > LIMITS.high)
      return reject(new Error("Frame exceeds send buffer"));
    channel.bufferedAmountLowThreshold = LIMITS.low;
    for (const name of ["bufferedamountlow", "close", "error"])
      channel.addEventListener(name, check);
    signal?.addEventListener("abort", check, { once: true });
    timer = setTimeout(
      () => finish(new Error("Send buffer timed out")),
      timeout,
    );
    check();
  });
}
export class Progress {
  constructor(size) {
    this.size = size;
    this.received = 0;
    this.time = performance.now();
    this.rate = 0;
  }
  update(n, now = performance.now()) {
    if (!Number.isSafeInteger(n) || n < this.received || n > this.size)
      throw new Error("Invalid acknowledgement");
    const dt = (now - this.time) / 1000;
    if (dt > 0 && n > this.received) {
      const sample = (n - this.received) / dt;
      this.rate = this.rate ? this.rate * 0.6 + sample * 0.4 : sample;
      this.time = now;
    }
    this.received = n;
    return {
      received: n,
      size: this.size,
      rate: this.rate,
      eta: this.rate ? (this.size - n) / this.rate : null,
    };
  }
}
