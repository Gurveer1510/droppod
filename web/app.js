import { Signaling } from "./signaling.js";
import { Peer } from "./peer.js";
import { Transfer } from "./transfer.js";
import { bytes } from "./policy.js";
const $ = (id) => document.getElementById(id),
  show = (id, visible = true) => {
    $(id).hidden = !visible;
  };
const signal = new Signaling();
let peer = null,
  transfer = null,
  policy = null,
  role = null,
  pending = null,
  pendingMode = null,
  invite = null,
  expiryTimer = null,
  roomOpen = false,
  connected = false,
  self = null,
  nearby = [],
  presenceTimer = null,
  activityTimer = null;
const kind = /iPad|Tablet/i.test(navigator.userAgent)
  ? "tablet"
  : /Mobile|iPhone|Android/i.test(navigator.userAgent)
    ? "phone"
    : "computer";
$("self-use").setAttribute("href", `#icon-${kind}`);
const status = (text) => {
  $("connection").textContent = text;
};
const error = (message) => {
  $("error").textContent = message;
  show("error");
};
const attempt = (fn) => async (e) => {
  e?.preventDefault();
  show("error", false);
  try {
    await fn(e);
  } catch (err) {
    error(err.message);
  }
};
function remember(key, value) {
  try {
    localStorage.setItem(key, value);
  } catch {}
}
function recalled(key) {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}
const reducedMotion = matchMedia("(prefers-reduced-motion: reduce)");
const savedMotion = recalled("dropfile-radar-motion");
let motionChoice = savedMotion === null ? null : savedMotion === "on";
function updateRadarMotion() {
  const moving = motionChoice ?? !reducedMotion.matches;
  $("radar").dataset.motion = moving ? "on" : "off";
  $("radar-motion").textContent = moving ? "Pause sweep" : "Start sweep";
  $("radar-motion").setAttribute(
    "aria-label",
    moving ? "Pause radar animation" : "Start radar animation",
  );
  $("radar-motion").setAttribute("aria-pressed", String(moving));
  show("radar-motion");
}
$("radar-motion").onclick = () => {
  motionChoice = $("radar").dataset.motion !== "on";
  remember("dropfile-radar-motion", motionChoice ? "on" : "off");
  updateRadarMotion();
};
reducedMotion.addEventListener("change", updateRadarMotion);
updateRadarMotion();
const utilityPanels = [$("manual"), document.querySelector(".about"), $("additional-devices")];
for (const panel of utilityPanels) {
  panel.addEventListener("toggle", () => {
    if (panel.open)
      for (const other of utilityPanels)
        if (other !== panel) other.open = false;
  });
}
document.addEventListener("click", (event) => {
  for (const panel of utilityPanels)
    if (!panel.contains(event.target)) panel.open = false;
});
document.addEventListener("keydown", (event) => {
  if (event.key !== "Escape") return;
  for (const panel of utilityPanels)
    if (panel.open) {
      panel.open = false;
      panel.querySelector("summary").focus();
    }
});
function renderDevices(list) {
  self = list.self;
  nearby = list.devices ?? [];
  if (self?.name && document.activeElement !== $("device-name"))
    $("device-name").value = self.name;
  const visible = list.visible;
  $("nearby-title").textContent = !visible
    ? "You’re hidden"
    : nearby.length
      ? `${nearby.length}${list.truncated ? "+" : ""} device${nearby.length === 1 ? "" : "s"} nearby`
      : "Send a file";
  $("discovery-hint").textContent = !visible
    ? "Turn on Visible to find and be found."
    : nearby.length
      ? "Choose who to send files to."
      : "Open Drift on the other device to see it here.";
  const buttons = nearby.map((device, index) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = index < 6 ? `device-node pos-${index}` : "extra-device";
    button.setAttribute("aria-label", `Connect to ${device.name}`);
    button.dataset.deviceId = device.device_id;
    if (index < 6) {
      const icon = document.createElement("span");
      icon.className = "device-icon";
      const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
      svg.setAttribute("aria-hidden", "true");
      const use = document.createElementNS(svg.namespaceURI, "use");
      use.setAttribute(
        "href",
        `#icon-${["computer", "phone", "tablet"].includes(device.kind) ? device.kind : "computer"}`,
      );
      svg.append(use);
      icon.append(svg);
      button.append(icon);
    }
    const label = document.createElement("span");
    label.className = "device-label";
    label.textContent = device.name;
    button.append(label);
    button.disabled = roomOpen;
    button.onclick = attempt(async () => {
      button.disabled = true;
      const response = await signal.request("connect_device", {
        device_id: device.device_id,
      });
      waiting(
        `Waiting for ${response.device_name}`,
        "Accept the connection on that device.",
      );
    });
    return button;
  });
  $("devices").replaceChildren(...buttons.slice(0, 6));
  $("more-devices").replaceChildren(...buttons.slice(6));
  show("more-devices", buttons.length > 6);
  show("additional-devices", buttons.length > 6);
  $("more-title").textContent = `+${Math.max(0, buttons.length - 6)} more devices`;
  if (buttons.length <= 6) $("additional-devices").open = false;
}
function roomView() {
  roomOpen = true;
  document.body.classList.add("room-open");
  $("manual").open = false;
  document.querySelector(".about").open = false;
  $("additional-devices").open = false;
  show("pairing", false);
  show("room");
  show("leave");
  for (const id of ["invite", "waiting", "confirmation", "paired"])
    show(id, false);
}
function waiting(title, note) {
  roomView();
  $("waiting-title").textContent = title;
  $("waiting-note").textContent = note;
  show("waiting");
  status("Waiting for approval");
}
function reset(message = "Ready on this network") {
  clearInterval(expiryTimer);
  clearInterval(activityTimer);
  peer?.close();
  transfer?.close();
  peer = null;
  transfer = null;
  role = null;
  pending = null;
  pendingMode = null;
  invite = null;
  roomOpen = false;
  document.body.classList.remove("room-open");
  for (const id of [
    "room",
    "leave",
    "invite",
    "waiting",
    "confirmation",
    "paired",
    "transfer",
    "offer",
    "download",
  ])
    show(id, false);
  show("pairing");
  $("files").disabled = true;
  $("files").value = "";
  $("qr").replaceChildren();
  $("room-code").textContent = "";
  $("manual").open = false;
  status(message);
  if (connected)
    try {
      signal.send("discover_devices");
    } catch {}
}
function end(message) {
  if (roomOpen)
    try {
      signal.send("leave_room");
    } catch {}
  reset(message);
  error(message);
}
function updateTransfer(v) {
  $("files").disabled = !transfer?.limits;
  if (transfer?.limits) {
    $("peer-stage").textContent = role === "host" ? "SENDING TO" : "RECEIVING FROM";
    show("sender", role === "host");
    show("receiver", role === "guest" && !transfer.current);
  }
  show("transfer", !!v.name);
  $("transfer-name").textContent = v.name;
  $("transfer-state").textContent = v.state;
  $("progress").max = v.size || 1;
  $("progress").value = v.checked ?? (v.size ? v.received : v.verified ? 1 : 0);
  $("progress").setAttribute("aria-label", v.checked == null ? "Received bytes" : "Checked bytes");
  $("received").textContent = `${bytes(v.checked ?? v.received ?? 0)} / ${bytes(v.size)}`;
  $("speed").textContent = v.rate
    ? `${bytes(Math.round(v.rate))}/s${v.eta ? " · " + Math.ceil(v.eta) + "s left" : ""}`
    : "";
  show("cancel", !!transfer?.current && transfer.current.state !== "completed");
}
function renderQR(url) {
  const lib = globalThis.qrcodegen;
  if (!lib) return;
  const qr = lib.QrCode.encodeText(url, lib.QrCode.Ecc.MEDIUM),
    size = qr.size + 8;
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("viewBox", `0 0 ${size} ${size}`);
  svg.setAttribute("shape-rendering", "crispEdges");
  const bg = document.createElementNS(svg.namespaceURI, "rect");
  bg.setAttribute("width", String(size));
  bg.setAttribute("height", String(size));
  bg.setAttribute("fill", "white");
  svg.append(bg);
  let path = "";
  for (let y = 0; y < qr.size; y++)
    for (let x = 0; x < qr.size; x++)
      if (qr.getModule(x, y)) path += `M${x + 4},${y + 4}h1v1h-1z`;
  const ink = document.createElementNS(svg.namespaceURI, "path");
  ink.setAttribute("d", path);
  ink.setAttribute("fill", "#183b30");
  svg.append(ink);
  $("qr").replaceChildren(svg);
}
signal.addEventListener("device_list", (e) => renderDevices(e.detail));
signal.addEventListener("connection_request", (e) => {
  pending = e.detail.pending_id;
  pendingMode = "discovery";
  roomView();
  $("request-name").textContent = `${e.detail.device_name} wants to connect`;
  show("confirmation");
  status("Connection request");
});
signal.addEventListener("join_requested", (e) => {
  pending = e.detail.pending_id;
  pendingMode = "code";
  show("invite", false);
  status("Connection request");
  $("request-name").textContent = "A device wants to join your room";
  show("confirmation");
});
signal.addEventListener("join_cancelled", () => {
  pending = null;
  show("confirmation", false);
  show("invite", !!invite);
  status("Waiting for another device");
});
signal.addEventListener("paired", (e) => {
  const data = e.detail;
  roomView();
  role = data.role;
  pending = null;
  pendingMode = null;
  invite = null;
  clearInterval(expiryTimer);
  $("qr").replaceChildren();
  $("room-code").textContent = "";
  show("paired");
  $("peer-name").textContent = data.peer_name ?? "Your other device";
  $("phrase").textContent = data.phrase;
  $("peer-stage").textContent = "CONNECTING";
  show("sender", false);
  show("receiver", false);
  peer = new Peer(signal, role, {
    relayOnly: $("relay-only").checked,
    onState: status,
    onFailure: end,
    onChannel: (channel, pc) => {
      transfer = new Transfer(channel, pc, role, policy, {
        onUpdate: updateTransfer,
        onOffer: (offer) => {
          show("offer", !!offer);
          show("receiver", role === "guest" && !offer && !transfer.current);
          if (offer) {
            $("offer-name").textContent = offer.name;
            $("offer-size").textContent = bytes(offer.size);
          }
        },
        onDownload: (item) => {
          show("download", !!item);
          if (item) {
            $("download-link").href = item.url;
            $("download-link").download = item.name;
            show("download-done", false);
          }
        },
        onQueue: (files) => {
          $("queue").replaceChildren(
            ...files.map((file) => {
              const li = document.createElement("li");
              li.textContent = `${file.name} · ${bytes(file.size)}`;
              return li;
            }),
          );
        },
        onFatal: end,
        report: (report) => {
          try {
            signal.send("metrics_report", report);
          } catch {}
        },
      });
    },
  });
  peer.started = peer.start(data.ice_config);
  peer.started.catch((err) => end(err.message));
  activityTimer = setInterval(() => {
    if (transfer?.current && transfer.current.state !== "completed")
      try {
        signal.send("room_activity");
      } catch {}
  }, 30000);
});
for (const type of ["peer_left", "room_expired"])
  signal.addEventListener(type, (e) => {
    if (roomOpen)
      reset(
        type === "room_expired"
          ? "Room expired"
          : e.detail.reason === "rejected"
            ? "Connection declined"
            : "Disconnected · choose a device",
      );
  });
signal.addEventListener("error", (e) => error(e.detail.message));
signal.addEventListener("disconnected", () => {
  connected = false;
  clearInterval(presenceTimer);
  reset("Offline · reload to reconnect");
  for (const id of ["create", "join", "visible", "device-name"])
    $(id).disabled = true;
  $("status-dot").classList.remove("connected");
  $("devices").replaceChildren();
  $("more-devices").replaceChildren();
  show("additional-devices", false);
  $("nearby-title").textContent = "You’re offline";
  $("discovery-hint").textContent = "Reload to reconnect to Drift.";
});
$("approve").onclick = attempt(async () => {
  if (!pending || $("approve").disabled) return;
  $("approve").disabled = true;
  $("approve").textContent = "Connecting…";
  try {
    await signal.request(
      pendingMode === "discovery" ? "accept_device" : "confirm_join",
      { pending_id: pending },
    );
  } finally {
    $("approve").disabled = false;
    $("approve").textContent = "Accept connection";
  }
});
$("deny").onclick = attempt(() => {
  if (pending)
    signal.send(pendingMode === "discovery" ? "reject_device" : "reject_join", {
      pending_id: pending,
    });
  if (pendingMode === "code") {
    pending = null;
    show("confirmation", false);
    show("invite", !!invite);
    status("Waiting for another device");
  }
});
function leave() {
  if (roomOpen) signal.send("leave_room");
  reset();
}
$("leave").onclick = attempt(leave);
$("cancel-request").onclick = attempt(leave);
$("create").onclick = attempt(async () => {
  $("create").disabled = true;
  try {
    const room = await signal.request("create_room");
    roomView();
    show("invite");
    $("room-code").textContent = room.code;
    invite = `${location.origin}/#invite=${room.invite_token}`;
    renderQR(invite);
    const tick = () => {
      const seconds = Math.max(
        0,
        room.expires_at - Math.floor(Date.now() / 1000),
      );
      $("expiry").textContent =
        `Expires in ${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;
    };
    tick();
    expiryTimer = setInterval(tick, 1000);
    status("Waiting for another device");
  } finally {
    $("create").disabled = !connected;
  }
});
async function join(payload) {
  await signal.request("join_room", payload);
  waiting(
    "Waiting for host approval",
    "Approve this request on the sending device.",
  );
}
$("code-input").addEventListener("paste", (event) => {
  const digits = event.clipboardData?.getData("text").replace(/[\s-]/g, "");
  if (/^\d{6}$/.test(digits)) {
    event.preventDefault();
    $("code-input").value = digits;
  }
});
$("join-form").onsubmit = attempt(async () => {
  if ($("join").disabled) return;
  const code = $("code-input").value;
  if (!/^[0-9]{6}$/.test(code)) throw new Error("Enter all six digits");
  $("join").disabled = true;
  $("join").textContent = "Joining…";
  try {
    await join({ code });
  } finally {
    $("join").disabled = !connected;
    $("join").textContent = "Join";
  }
});
for (const [id, value, label] of [
  ["copy-code", () => $("room-code").textContent, "Copy code"],
  ["copy-link", () => invite, "Copy invite link"],
])
  $(id).onclick = attempt(async () => {
    await navigator.clipboard.writeText(value());
    $(id).textContent = "Copied";
    setTimeout(() => ($(id).textContent = label), 1500);
  });
$("files").onchange = attempt(async () => {
  if (!transfer?.limits) throw new Error("Wait for the data connection");
  await transfer.addFiles($("files").files);
  $("files").value = "";
});
const drop = $("dropzone");
drop.ondragover = (e) => {
  e.preventDefault();
  drop.classList.add("dragging");
};
drop.ondragleave = () => drop.classList.remove("dragging");
drop.ondrop = attempt(async (e) => {
  drop.classList.remove("dragging");
  if (!transfer?.limits) throw new Error("Wait for the data connection");
  await transfer.addFiles(e.dataTransfer.files);
});
$("accept").onclick = attempt(() => transfer?.accept());
$("reject").onclick = attempt(() => transfer?.reject());
$("cancel").onclick = attempt(() => transfer?.cancel());
$("discard").onclick = attempt(() => transfer?.release());
$("download-link").onclick = () => show("download-done");
$("download-done").onclick = attempt(() => transfer?.release());
async function presence() {
  const name = $("device-name").value.trim();
  await signal.request("set_presence", {
    name,
    kind,
    visible: $("visible").checked,
  });
  remember("dropfile-name", name);
  remember("dropfile-visible", String($("visible").checked));
}
$("device-name").onchange = attempt(presence);
$("device-name").onkeydown = (e) => {
  if (e.key === "Enter") $("device-name").blur();
};
$("visible").onchange = attempt(presence);
async function consumeInvite(token) {
  if (!/^[a-f0-9]{32}$/.test(token)) throw new Error("Invalid invite link");
  if (roomOpen) throw new Error("Disconnect before using another invite");
  await join({ invite_token: token });
}
const token = new URLSearchParams(location.hash.slice(1)).get("invite");
if (location.hash)
  history.replaceState(null, "", location.pathname + location.search);
window.addEventListener(
  "hashchange",
  attempt(async () => {
    const token = new URLSearchParams(location.hash.slice(1)).get("invite");
    history.replaceState(null, "", location.pathname + location.search);
    if (token) await consumeInvite(token);
  }),
);
window.addEventListener("pagehide", () => {
  clearInterval(presenceTimer);
  clearInterval(activityTimer);
  peer?.close();
  transfer?.close();
  signal.close();
});
try {
  if (!isSecureContext || !crypto.subtle || !globalThis.RTCPeerConnection)
    throw new Error(
      "Open Drift over HTTPS or localhost in a WebRTC browser",
    );
  const [response] = await Promise.all([
    fetch("/config.json", { cache: "no-store" }),
    signal.connect(),
  ]);
  if (!response.ok) throw new Error("Cannot load sharing limits");
  policy = await response.json();
  $("file-limits").textContent =
    `${bytes(policy.file)} per file · ${bytes(policy.batch)} per room · ${policy.files} files`;
  $("device-name").value = recalled("dropfile-name") ?? "";
  $("visible").checked = recalled("dropfile-visible") !== "false";
  if (signal.socket?.readyState !== WebSocket.OPEN) throw new Error("Signaling disconnected");
  connected = true;
  status("Ready on this network");
  $("status-dot").classList.add("connected");
  for (const id of ["create", "join", "device-name", "visible"])
    $(id).disabled = false;
  await presence();
  presenceTimer = setInterval(() => {
    try {
      signal.send("discover_devices");
    } catch {}
  }, 15000);
  if (token) await consumeInvite(token);
} catch (err) {
  if (!connected) {
    signal.close();
    status("Unable to connect");
  }
  error(err.message);
}
