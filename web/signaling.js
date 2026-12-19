export class Signaling extends EventTarget {
  constructor() {
    super();
    this.socket = null;
    this.sequence = 0;
    this.pending = new Map();
    this.chain = Promise.resolve();
  }
  async connect() {
    if (this.socket?.readyState === WebSocket.OPEN) return;
    const url = new URL("/ws?ice=inline", location.href);
    url.protocol = location.protocol === "https:" ? "wss:" : "ws:";
    const socket = (this.socket = new WebSocket(url));
    socket.addEventListener("message", (event) => {
      if (
        typeof event.data !== "string" ||
        new TextEncoder().encode(event.data).length > 65536
      )
        return socket.close();
      let m;
      try {
        m = JSON.parse(event.data);
        if (m.v !== 1 || typeof m.type !== "string") throw new Error();
      } catch {
        return socket.close();
      }
      const p = this.pending.get(m.request_id);
      if (p) {
        clearTimeout(p.timer);
        this.pending.delete(m.request_id);
        m.type === "error"
          ? p.reject(new Error(m.payload.message))
          : p.resolve(m.payload);
      }
      this.dispatchEvent(new CustomEvent(m.type, { detail: m.payload }));
    });
    socket.addEventListener("close", () => {
      for (const p of this.pending.values()) {
        clearTimeout(p.timer);
        p.reject(new Error("Signaling disconnected"));
      }
      this.pending.clear();
      this.dispatchEvent(new Event("disconnected"));
    });
    await new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        socket.close();
        reject(new Error("Signaling timed out"));
      }, 10000);
      socket.addEventListener(
        "open",
        () => {
          clearTimeout(timer);
          resolve();
        },
        { once: true },
      );
      socket.addEventListener(
        "error",
        () => {
          clearTimeout(timer);
          reject(new Error("Cannot reach the signaling server"));
        },
        { once: true },
      );
    });
  }
  send(type, payload = {}) {
    if (this.socket?.readyState !== WebSocket.OPEN)
      throw new Error("Signaling is disconnected");
    const id = `r${++this.sequence}`;
    this.socket.send(JSON.stringify({ v: 1, type, request_id: id, payload }));
    return id;
  }
  request(type, payload = {}) {
    return new Promise((resolve, reject) => {
      try {
        const id = this.send(type, payload);
        const timer = setTimeout(() => {
          this.pending.delete(id);
          reject(new Error("Request timed out"));
        }, 10000);
        this.pending.set(id, { resolve, reject, timer });
      } catch (e) {
        reject(e);
      }
    });
  }
  close() {
    this.socket?.close();
  }
}
