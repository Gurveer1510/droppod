export class Peer {
  constructor(
    signaling,
    role,
    { onChannel, onState, onFailure, relayOnly = false },
  ) {
    this.signal = signaling;
    this.role = role;
    this.onChannel = onChannel;
    this.onState = onState;
    this.onFailure = onFailure;
    this.relayOnly = relayOnly;
    this.pc = null;
    this.attempt = null;
    this.early = [];
    this.local = [];
    this.readyToSignal = false;
    this.closed = false;
    this.queue = Promise.resolve();
    this.listeners = [];
    for (const type of ["offer", "answer", "ice_candidate"]) {
      const fn = (e) => {
        this.queue = this.queue
          .then(() => this.receive(type, e.detail))
          .catch(() =>
            this.fail("Connection setup failed. Create a new room."),
          );
      };
      signaling.addEventListener(type, fn);
      this.listeners.push([type, fn]);
    }
  }
  async start(initialConfig) {
    const cfg = initialConfig ?? await this.signal.request("ice_config_request");
    if (this.closed) return;
    if (this.relayOnly && !cfg.relay_available)
      throw new Error("TURN is not configured on this server");
    this.onState(
      cfg.relay_available
        ? "Connecting devices…"
        : "Connecting directly · TURN is not configured",
    );
    const pc = (this.pc = new RTCPeerConnection({
      iceServers: cfg.ice_servers,
      iceTransportPolicy: this.relayOnly ? "relay" : "all",
    }));
    pc.onicecandidate = (e) => {
      const c = e.candidate?.toJSON() ?? null;
      if (!this.readyToSignal) this.local.push(c);
      else
        this.signal.send("ice_candidate", {
          attempt_id: this.attempt,
          candidate: c,
        });
    };
    pc.onconnectionstatechange = () => {
      if (pc.connectionState === "failed" || pc.connectionState === "closed")
        this.fail("Peer connection lost. Create a new room.");
      if (pc.connectionState === "disconnected") {
        clearTimeout(this.grace);
        this.grace = setTimeout(
          () => this.fail("Peer did not reconnect within 10 seconds."),
          10000,
        );
      }
      if (pc.connectionState === "connected") clearTimeout(this.grace);
    };
    pc.ondatachannel = (e) => {
      if (
        this.role !== "guest" ||
        this.channel ||
        e.channel.label !== "droppod-v1" ||
        e.channel.ordered !== true ||
        e.channel.maxRetransmits !== null ||
        e.channel.maxPacketLifeTime !== null
      ) {
        e.channel.close();
        return this.fail("Unexpected data channel");
      }
      this.attach(e.channel);
    };
    this.deadline = setTimeout(
      () =>
        this.fail(
          "Connection timed out. Try another network or configure TURN.",
        ),
      30000,
    );
    if (this.role === "host") {
      this.attempt = crypto.randomUUID();
      this.attach(pc.createDataChannel("droppod-v1", { ordered: true }));
      await pc.setLocalDescription(await pc.createOffer());
      if (this.closed) return;
      this.signal.send("offer", {
        attempt_id: this.attempt,
        description: { type: "offer", sdp: pc.localDescription.sdp },
      });
      this.flushLocal();
    }
  }
  attach(channel) {
    this.channel = channel;
    channel.binaryType = "arraybuffer";
    channel.addEventListener("open", () => {
      clearTimeout(this.deadline);
      this.onState("Connected · encrypted WebRTC");
      this.onChannel(channel, this.pc);
      this.signal.send("metrics_report", { event_kind: "channel_open" });
      this.route();
    });
    channel.addEventListener("close", () => {
      if (!this.closed) this.fail("Data connection closed. Create a new room.");
    });
    channel.addEventListener("error", () =>
      this.fail("Data connection failed. Create a new room."),
    );
  }
  flushLocal() {
    this.readyToSignal = true;
    for (const c of this.local)
      this.signal.send("ice_candidate", {
        attempt_id: this.attempt,
        candidate: c,
      });
    this.local = [];
  }
  async receive(type, p) {
    // A guest may receive the offer while its ICE configuration is still loading.
    await this.started;
    if (this.closed) return;
    if (type === "offer") {
      if (this.role !== "guest" || this.attempt)
        throw new Error("Unexpected offer");
      this.attempt = p.attempt_id;
      await this.pc.setRemoteDescription(p.description);
      await this.drain();
      await this.pc.setLocalDescription(await this.pc.createAnswer());
      this.signal.send("answer", {
        attempt_id: this.attempt,
        description: { type: "answer", sdp: this.pc.localDescription.sdp },
      });
      this.flushLocal();
    } else if (type === "answer") {
      if (
        this.role !== "host" ||
        p.attempt_id !== this.attempt ||
        this.pc.remoteDescription
      )
        throw new Error("Unexpected answer");
      await this.pc.setRemoteDescription(p.description);
      await this.drain();
    } else {
      if (this.attempt && p.attempt_id !== this.attempt) return;
      if (!this.pc.remoteDescription) {
        if (this.early.length >= 256) throw new Error("Too many candidates");
        this.early.push(p);
      } else await this.pc.addIceCandidate(p.candidate);
    }
  }
  async drain() {
    for (const p of this.early) {
      if (p.attempt_id === this.attempt)
        await this.pc.addIceCandidate(p.candidate);
    }
    this.early = [];
  }
  async route() {
    try {
      const stats = await this.pc.getStats();
      if (this.closed) return;
      let pair;
      stats.forEach((s) => {
        if (s.type === "transport" && s.selectedCandidatePairId)
          pair = stats.get(s.selectedCandidatePairId);
      });
      if (pair) {
        const local = stats.get(pair.localCandidateId),
          remote = stats.get(pair.remoteCandidateId);
        this.onState(
          local?.candidateType === "relay" || remote?.candidateType === "relay"
            ? "Connected · encrypted relay"
            : "Connected · direct WebRTC",
        );
      }
    } catch {
      /* Path is advisory. */
    }
  }
  fail(message) {
    if (this.closed) return;
    this.close();
    this.onFailure(message);
  }
  close() {
    if (this.closed) return;
    this.closed = true;
    clearTimeout(this.deadline);
    clearTimeout(this.grace);
    for (const [t, f] of this.listeners) this.signal.removeEventListener(t, f);
    this.channel?.close();
    this.pc?.close();
    this.early = [];
    this.local = [];
  }
}
