"use strict";

const $ = (id) => document.getElementById(id);

const els = {
  statusDot: $("statusDot"),
  statusText: $("statusText"),
  banner: $("banner"),
  bannerText: $("bannerText"),
  scanBtn: $("scanBtn"),
  stopBtn: $("stopBtn"),
  scanHint: $("scanHint"),
  scanList: $("scanList"),
  disconnectBtn: $("disconnectBtn"),
  refreshBtn: $("refreshBtn"),
  deviceMeta: $("deviceMeta"),
  batteryGrid: $("batteryGrid"),
  versions: $("versions"),
  ancGroup: $("ancGroup"),
  ancBadge: $("ancBadge"),
  ancScene: $("ancScene"),
  ancLevel: $("ancLevel"),
  ancLevelOut: $("ancLevelOut"),
  ancDepth: $("ancDepth"),
  ancDepthOut: $("ancDepthOut"),
  ancApply: $("ancApply"),
  latencyToggle: $("latencyToggle"),
  volLeft: $("volLeft"),
  volLeftOut: $("volLeftOut"),
  volRight: $("volRight"),
  volRightOut: $("volRightOut"),
  volumeSend: $("volumeSend"),
  renameInput: $("renameInput"),
  renameBtn: $("renameBtn"),
  resetBtn: $("resetBtn"),
  resetDialog: $("resetDialog"),
  eventLog: $("eventLog"),
  logCount: $("logCount"),
  toast: $("toast"),
};

const STATUS_LABELS = {
  idle: "Idle",
  scanning: "Scanning",
  connecting: "Connecting",
  connected: "Connected",
  disconnecting: "Disconnecting",
  error: "Error",
};

const ANC_LABELS = {
  off: "Off",
  anc: "ANC",
  outdoor: "Outdoor",
  transparency: "Transparency",
};

let state = null;
let scanData = { scanning: false, devices: [] };
let scanSignature = "";
let latencyOn = false;
let ancMode = "";
let lastDeviceAddr = "";
let toastTimer = null;
let eventSource = null;

async function api(path, options = {}) {
  const opts = Object.assign({ headers: { "Content-Type": "application/json" } }, options);
  const res = await fetch(path, opts);
  let data = null;
  try {
    data = await res.json();
  } catch (_) {
    /* non-JSON error body */
  }
  if (!res.ok) {
    throw new Error((data && data.error) || res.status + " " + res.statusText);
  }
  return data;
}

function el(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined && text !== null) node.textContent = String(text);
  return node;
}

function toast(message, isError) {
  els.toast.textContent = message;
  els.toast.hidden = false;
  els.toast.classList.toggle("error", !!isError);
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => {
    els.toast.hidden = true;
  }, 4500);
}

function setBanner(message) {
  if (!message) {
    els.banner.hidden = true;
    els.bannerText.textContent = "";
    return;
  }
  if (/adapter|permission|not permitted|not authorized|bluetooth/i.test(message)) {
    message = "Bluetooth unavailable (no adapter or permission): " + message;
  }
  els.bannerText.textContent = message;
  els.banner.hidden = false;
}

function formatTime(iso) {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso || "";
  const pad = (n, w) => String(n).padStart(w || 2, "0");
  return pad(d.getHours()) + ":" + pad(d.getMinutes()) + ":" + pad(d.getSeconds()) +
    "." + pad(d.getMilliseconds(), 3);
}

function batteryCard(label, level) {
  const card = el("div", "battery-card");
  card.appendChild(el("span", "label", label));
  const pct = el("div", "pct");
  if (level && typeof level.level === "number") {
    pct.appendChild(document.createTextNode(String(level.level)));
    pct.appendChild(el("small", null, "%"));
    if (level.charging) {
      card.classList.add("charging");
      card.appendChild(el("span", "charging-tag", "⚡ Charging"));
    }
  } else {
    pct.appendChild(document.createTextNode("—"));
  }
  card.appendChild(pct);
  const bar = el("div", "battery-bar");
  const fill = el("div", "battery-fill");
  const value = level && typeof level.level === "number" ? Math.max(0, Math.min(100, level.level)) : 0;
  fill.style.width = value + "%";
  bar.appendChild(fill);
  card.appendChild(bar);
  return card;
}

function renderBattery(battery) {
  const frag = document.createDocumentFragment();
  frag.appendChild(batteryCard("Left", battery && battery.left));
  frag.appendChild(batteryCard("Right", battery && battery.right));
  frag.appendChild(batteryCard("Case", battery && battery.case));
  els.batteryGrid.replaceChildren(frag);
}

function renderDevice() {
  const dev = state && state.device;
  if (!dev) {
    els.deviceMeta.replaceChildren(el("p", "empty", "No device connected."));
    return;
  }
  const frag = document.createDocumentFragment();
  frag.appendChild(el("div", "name", dev.name || "Unnamed device"));
  const sub = [];
  if (dev.model) sub.push(dev.model);
  if (dev.productSubtitle) sub.push(dev.productSubtitle);
  if (dev.vendor) sub.push("vendor: " + dev.vendor);
  if (sub.length) frag.appendChild(el("div", "sub", sub.join(" · ")));
  if (dev.address) frag.appendChild(el("div", "addr", dev.address));
  els.deviceMeta.replaceChildren(frag);
}

function renderVersions(version) {
  const frag = document.createDocumentFragment();
  if (!version || (!version.left && !version.right)) {
    frag.appendChild(el("p", "empty", "Firmware versions not read yet."));
    els.versions.replaceChildren(frag);
    return;
  }
  const row = (label, value) => {
    const r = el("div", "row");
    r.appendChild(el("span", null, label));
    r.appendChild(el("span", "val", value));
    return r;
  };
  if (version.left) frag.appendChild(row("Left firmware", version.left));
  if (version.right) frag.appendChild(row("Right firmware", version.right));
  els.versions.replaceChildren(frag);
}

function renderStatus() {
  const st = state ? state.status : "idle";
  els.statusDot.dataset.status = st || "idle";
  let label = STATUS_LABELS[st] || st || "Idle";
  const dev = state && state.device;
  if (state && state.connected && dev && dev.name) {
    label += " · " + dev.name;
  }
  els.statusText.textContent = label;

  const busy = !state || state.connecting || state.disconnecting;
  const connected = !!(state && state.connected);
  setControlAvailability(connected, busy);

  els.scanBtn.disabled = !!(state && (state.scanning || state.connecting));
  els.stopBtn.hidden = !(state && state.scanning);
  els.scanHint.textContent = state && state.scanning
    ? "Scanning for nearby QCY devices…"
    : "Start a scan to find nearby QCY earbuds.";
}

function setControlAvailability(connected, busy) {
  els.disconnectBtn.disabled = busy || (!connected && !state.connecting);
  els.refreshBtn.disabled = !connected || busy;

  const controls = [
    ...els.ancGroup.querySelectorAll("button"),
    els.ancApply,
    els.ancScene,
    els.ancLevel,
    els.ancDepth,
    els.latencyToggle,
    els.volLeft,
    els.volRight,
    els.volumeSend,
    els.renameInput,
    els.renameBtn,
    els.resetBtn,
  ];
  for (const node of controls) node.disabled = !connected || busy;
}

function eventItem(entry) {
  const li = el("li");
  li.appendChild(el("span", "t", formatTime(entry.time)));
  li.appendChild(el("span", "src " + (entry.source === "device" ? "device" : ""), entry.source || "app"));
  li.appendChild(el("span", "type", entry.type || ""));
  const detail = el("span", "detail");
  if (entry.error) {
    detail.appendChild(el("span", "err", "error: " + entry.error));
  } else {
    if (entry.message) detail.appendChild(el("span", "msg", entry.message));
    if (entry.raw) detail.appendChild(el("span", null, (entry.message ? " · " : "") + "hex " + entry.raw));
    if (entry.characteristic) {
      const prefix = detail.childNodes.length ? " · " : "";
      detail.appendChild(el("span", "char", prefix + "char " + entry.characteristic));
    }
    if (entry.parsed && !entry.message) detail.appendChild(el("span", null, entry.parsed));
  }
  li.appendChild(detail);
  return li;
}

function renderEvents() {
  const events = (state && state.events) || [];
  els.logCount.textContent = String(events.length);
  if (!events.length) {
    els.eventLog.replaceChildren(el("li", "empty", "No events yet."));
    return;
  }
  const frag = document.createDocumentFragment();
  for (let i = events.length - 1; i >= 0; i--) {
    frag.appendChild(eventItem(events[i]));
  }
  els.eventLog.replaceChildren(frag);
}

function renderState() {
  if (!state) return;
  renderStatus();
  setBanner(state.lastError || "");
  renderDevice();
  renderBattery(state.battery);
  renderVersions(state.version);

  if (state.device && state.device.address !== lastDeviceAddr) {
    lastDeviceAddr = state.device.address;
    if (document.activeElement !== els.renameInput) {
      els.renameInput.value = state.device.name || "";
    }
  }
  if (!state.device) {
    lastDeviceAddr = "";
  }
  renderEvents();
}

function deviceSignature() {
  return JSON.stringify([scanData.scanning, scanData.devices]);
}

function connectDevice(dev) {
  api("/api/connect", {
    method: "POST",
    body: JSON.stringify({ address: dev.address, vendor: dev.vendor }),
  })
    .then(() => {
      toast("Connecting to " + (dev.name || dev.address) + "…");
      return refreshState();
    })
    .catch((err) => toast(err.message, true));
}

function renderScan() {
  const sig = deviceSignature();
  if (sig === scanSignature) return;
  scanSignature = sig;

  if (!scanData.devices.length) {
    const text = scanData.scanning
      ? "Scanning…"
      : "No QCY devices found. Put the earbuds in pairing mode and try again.";
    els.scanList.replaceChildren(el("li", "empty", text));
    return;
  }

  const frag = document.createDocumentFragment();
  for (const dev of scanData.devices) {
    frag.appendChild(scanItem(dev));
  }
  els.scanList.replaceChildren(frag);
}

function scanItem(dev) {
  const li = el("li");
  const btn = el("button", "device-btn");
  btn.type = "button";
  btn.setAttribute("aria-label", "Connect to " + (dev.name || dev.address));
  const connected = state && state.device && state.device.address === dev.address;
  btn.setAttribute("aria-current", connected ? "true" : "false");
  btn.disabled = !!(state && (state.connected || state.connecting));

  const top = el("div", "device-top");
  top.appendChild(el("span", "device-name", dev.name || "Unnamed device"));
  top.appendChild(el("span", "device-rssi", dev.rssi + " dBm"));
  btn.appendChild(top);
  btn.appendChild(el("span", "device-addr", dev.address));

  const tags = el("div", "device-tags");
  if (dev.model) tags.appendChild(el("span", "tag", dev.model));
  if (dev.vendor && dev.vendor !== "standard" && dev.vendor !== "unknown") {
    tags.appendChild(el("span", "tag", dev.vendor));
  }
  if (dev.battery) {
    const battery = dev.battery;
    tags.appendChild(el("span", "tag battery",
      "L " + battery.left.level + "% · R " + battery.right.level + "% · Case " + battery.case.level + "%"));
  }
  btn.appendChild(tags);
  btn.addEventListener("click", () => connectDevice(dev));
  li.appendChild(btn);
  return li;
}

async function refreshState() {
  try {
    state = await api("/api/state");
    renderState();
  } catch (err) {
    setBanner("Cannot reach the Quicky server: " + err.message);
  }
}

async function refreshScan() {
  try {
    scanData = await api("/api/scan/results");
    renderScan();
  } catch (_) {
    /* state polling reports connectivity problems */
  }
}

function setAncMode(mode) {
  ancMode = mode;
  els.ancBadge.textContent = ANC_LABELS[mode] || mode || "—";
  for (const btn of els.ancGroup.querySelectorAll("button")) {
    btn.setAttribute("aria-pressed", btn.dataset.mode === mode ? "true" : "false");
  }
}

function setLatency(on) {
  latencyOn = on;
  els.latencyToggle.setAttribute("aria-checked", on ? "true" : "false");
}

async function runCommand(name, args) {
  try {
    await api("/api/command", {
      method: "POST",
      body: JSON.stringify({ name: name, args: args || [] }),
    });
    toast("Sent " + name + " command");
    await refreshState();
    return true;
  } catch (err) {
    toast(err.message, true);
    setBanner(err.message);
    return false;
  }
}

// Mirrors the server's level ranges; Go remains the validation authority.
function syncAncScene() {
  const transparency = els.ancScene.value === "transparency";
  els.ancLevel.max = transparency ? "7" : "3";
  if (Number(els.ancLevel.value) > Number(els.ancLevel.max)) {
    els.ancLevel.value = els.ancLevel.max;
  }
  els.ancLevelOut.textContent = els.ancLevel.value;
}

function bindEvents() {
  bindScanControls();
  bindConnectionControls();
  bindNoiseControls();
  bindVolumeControls();
  bindDeviceControls();
}

async function startScan() {
  try {
    await api("/api/scan/start", { method: "POST", body: "{}" });
    await refreshState();
    await refreshScan();
  } catch (err) {
    toast(err.message, true);
  }
}

async function stopScan() {
  try {
    await api("/api/scan/stop", { method: "POST", body: "{}" });
    await refreshState();
  } catch (err) {
    toast(err.message, true);
  }
}

function bindScanControls() {
  els.scanBtn.addEventListener("click", startScan);
  els.stopBtn.addEventListener("click", stopScan);
}

async function disconnectDevice() {
  try {
    await api("/api/disconnect", { method: "POST", body: "{}" });
    toast("Disconnected");
    await refreshState();
  } catch (err) {
    toast(err.message, true);
  }
}

function bindConnectionControls() {
  els.disconnectBtn.addEventListener("click", disconnectDevice);
  els.refreshBtn.addEventListener("click", () => runCommand("refresh", []));
}

function bindNoiseControls() {
  for (const btn of els.ancGroup.querySelectorAll("button")) {
    btn.addEventListener("click", async () => {
      if (await runCommand("anc", [btn.dataset.mode])) {
        setAncMode(btn.dataset.mode);
      }
    });
  }

  els.ancScene.addEventListener("change", syncAncScene);
  els.ancLevel.addEventListener("input", () => {
    els.ancLevelOut.textContent = els.ancLevel.value;
  });
  els.ancDepth.addEventListener("input", () => {
    els.ancDepthOut.textContent = els.ancDepth.value;
  });
  els.ancApply.addEventListener("click", () => {
    runCommand("anc-custom", [els.ancScene.value, els.ancLevel.value, els.ancDepth.value]);
  });

  els.latencyToggle.addEventListener("click", async () => {
    const next = !latencyOn;
    if (await runCommand("latency", [next ? "on" : "off"])) {
      setLatency(next);
    }
  });
}

function updateVolumeLabels() {
  els.volLeftOut.textContent = els.volLeft.value;
  els.volRightOut.textContent = els.volRight.value;
}

function sendVolume() {
  return runCommand("volume", [els.volLeft.value, els.volRight.value]);
}

function bindVolumeControls() {
  els.volLeft.addEventListener("input", updateVolumeLabels);
  els.volRight.addEventListener("input", updateVolumeLabels);
  els.volLeft.addEventListener("change", sendVolume);
  els.volRight.addEventListener("change", sendVolume);
  els.volumeSend.addEventListener("click", sendVolume);
}

function renameDevice() {
  runCommand("rename", [els.renameInput.value.trim()]);
}

function bindDeviceControls() {
  els.renameBtn.addEventListener("click", renameDevice);
  els.renameInput.addEventListener("keydown", (ev) => {
    if (ev.key === "Enter") {
      ev.preventDefault();
      renameDevice();
    }
  });

  els.resetBtn.addEventListener("click", () => {
    if (typeof els.resetDialog.showModal === "function") {
      els.resetDialog.returnValue = "cancel";
      els.resetDialog.showModal();
    } else if (window.confirm("Reset the earbuds to defaults?")) {
      runCommand("reset", []);
    }
  });
  els.resetDialog.addEventListener("close", () => {
    if (els.resetDialog.returnValue === "confirm") {
      runCommand("reset", []);
    }
  });

  document.addEventListener("visibilitychange", () => {
    if (!document.hidden) {
      refreshState();
      refreshScan();
    }
  });
}

function startEvents() {
  if (!window.EventSource) return;
  if (eventSource) eventSource.close();
  eventSource = new EventSource("/api/events/stream");
  eventSource.addEventListener("state", (ev) => {
    try {
      state = JSON.parse(ev.data);
      renderState();
    } catch (_) {
      /* ignore malformed frame */
    }
  });
  eventSource.onerror = () => {
    /* polling remains active as a fallback */
  };
}

function init() {
  bindEvents();
  syncAncScene();
  updateVolumeLabels();
  startEvents();
  refreshState();
  refreshScan();
  setInterval(refreshState, 2500);
  setInterval(refreshScan, 1500);
}

document.addEventListener("DOMContentLoaded", init);
