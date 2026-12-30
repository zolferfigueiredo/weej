// What every part of the window shares: the settings being edited, the boards' live state, what the
// window shows, and small helpers. The settings are the file's own shape (core.EncodeSettings):
// devices, each with its controls and profiles, and the app's own keys.
import { t } from "./bridge.js";
import { smcControlName } from "./device.js";

export const S = {
  init: null,
  draft: null,
  // sent is the settings as Go was last told of them, so edits.js sends only what differs.
  sent: null,
  labels: {},
  // board is the ID of the open board; selected is each board's picked control.
  board: null,
  selected: {},
  dialog: null,
  // recording is { field, device, rejected } while a shortcut is being pressed.
  recording: null,
  status: {},
  live: {},
  // Per board, the controls a button muted.
  muted: {},
  ports: null,
  midiInputs: [],
  wizard: null,
  // note is { text, kind } with what an import or export had to say, until it is closed.
  note: null,
  saveFailed: false,
  // setup is { total, done } while boards are set up one after another, from the first start.
  setup: null,
  // The names and icons of the apps buttons open and close, by what follows "open:" or "close:".
  appNames: {},
  appPics: {},
  // apps is { list, open, playing } once Go has sent the apps to choose from: open and playing are
  // the exes in use. appIcons is their icons, by id.
  apps: null,
  appIcons: {},
};

// What the window shows, beside the settings themselves.
export const V = {
  // controls, lights or settings of the open board, general or about, and at the first start
  // language, then count.
  page: "controls",
  // The first start: the window holds one question at a time and nothing else.
  first: false,
  wide: localStorage.getItem("side") !== "thin",
  // The group of choices picked in the panel, and what is typed in its search.
  group: "",
  find: "",
  arrange: false,
  // The controls touched on the board a moment ago, as "board:control".
  lit: new Set(),
  // While a control is dragged: { from, to, src, isApp, name } for its jobs, to being the control
  // they would go to, or { from, r, i, fresh } for its place in the drawing.
  drag: null,
  // Whether the card of the profile in use is open, and whether that profile was just added.
  card: false,
  cardNew: false,
};

export function clone(v) {
  return JSON.parse(JSON.stringify(v));
}

export function esc(s) {
  return String(s == null ? "" : s).replace(
    /[&<>"']/g,
    (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c])
  );
}
export const escAttr = esc;

// A to Z, then A2 to Z2, A3 and so on, as core.Letter names them.
export function letterFor(i) {
  return String.fromCharCode(65 + (i % 26)) + (i >= 26 ? String(Math.floor(i / 26) + 1) : "");
}

export function clampIndex(i, len) {
  if (len <= 0 || i < 0 || i >= len) return 0;
  return i;
}

export function devices(from = S.draft) {
  return (from && from.devices) || [];
}

export function deviceById(id, from = S.draft) {
  return devices(from).find((d) => d.id === id) || null;
}

// The open board: the one picked, else the first connected one, else the first.
export function currentBoard() {
  const all = devices();
  return all.find((d) => d.id === S.board) || all.find((d) => statusOf(d.id).connected) || all[0] || null;
}

export function boardName(d) {
  return d.name.trim() || t("device.type." + d.type);
}

// The open board's picked control, or null.
export function pickedOf(d) {
  const k = S.selected[d.id];
  return k === undefined || (!isSMC(d) && k >= d.controls.length) ? null : k;
}

export function isSMC(d) {
  return d && d.type === "smc";
}

export function activeProfile(d) {
  return d.profiles[clampIndex(d.profile, d.profiles.length)];
}

export function profileLabel(d, i) {
  const p = d.profiles[i];
  return p && p.name.trim() ? p.name : t("profile_n", { n: String(i + 1) });
}

// name, or when names has it already, the next number after it that is free: "Default 2".
export function freeName(names, name) {
  if (!names.includes(name)) return name;
  const [, base, number] = /^(.*\S) (\d+)$/.exec(name) || [null, name, "1"];
  let n = Number(number) + 1;
  while (names.includes(`${base} ${n}`)) n++;
  return `${base} ${n}`;
}

// The rows a DIY or Other MIDI board is drawn in, every control in one of them.
export function boardLayout(d) {
  const n = d.controls.length;
  const seen = new Set();
  const rows = (d.layout || [])
    .map((row) => row.filter((i) => i >= 0 && i < n && !seen.has(i) && seen.add(i)))
    .filter((row) => row.length);
  const missing = [...Array(n).keys()].filter((i) => !seen.has(i));
  if (missing.length) {
    if (!rows.length) rows.push([]);
    rows[rows.length - 1].push(...missing);
  }
  return rows;
}

export function statusOf(id) {
  return S.status[id] || { connected: false, busy: false, port: "" };
}

export function kindOf(d, k) {
  return (d.controls[k] || {}).kind || "knob";
}

// What a board's control is called: an SMC-Mixer's by its place, any other's by kind and letter.
export function controlName(d, k) {
  if (isSMC(d)) return smcControlName(k, t);
  const letter = letterFor(k);
  if (kindOf(d, k) === "fader") return t("board.fader", { letter });
  if (kindOf(d, k) === "button") return t("board.button", { letter });
  return t("knob", { letter });
}

// Whether a picked control is a button: an SMC-Mixer's ids from 128, any other's by kind.
export function isButton(d, k) {
  return isSMC(d) ? k >= 16 : kindOf(d, k) === "button";
}

// How a board's profiles key a button, as core.DeviceProfile does: a DIY board's by control, a
// MIDI board's by the id it sends.
export function buttonKey(d, k) {
  if (isSMC(d) || d.type === "diy") return k;
  return (d.controls[k] || {}).input;
}

// The control a button key belongs to, the other way round.
export function controlOfKey(d, key) {
  if (isSMC(d) || d.type === "diy") return key;
  return d.controls.findIndex((c) => c.kind === "button" && c.input === key);
}

export function jobsOf(d, k) {
  const p = activeProfile(d);
  if (!p.jobs) p.jobs = [];
  while (p.jobs.length < d.controls.length) p.jobs.push([]);
  return p.jobs[k] || (p.jobs[k] = []);
}

export function actionsOf(d, key) {
  const p = activeProfile(d);
  return ((p.buttons || {})[key]) || [];
}

export function setActions(d, key, actions) {
  const p = activeProfile(d);
  p.buttons = p.buttons || {};
  if (actions.length) p.buttons[key] = actions;
  else delete p.buttons[key];
}

export function valueAt(d, k) {
  const v = (S.live[d.id] || [])[k];
  return v === undefined || v === null ? -1 : v;
}

export function shortcutKeyJSON(s) {
  if (!s) return null;
  // Field order must match Go's json.Marshal of core.Shortcut{VK,Mods,Key}, since that encoded
  // string is the literal key into labels.
  return JSON.stringify({ vk: s.vk, mods: s.mods, key: s.key });
}

export function shortcutLabel(s) {
  if (!s) return null;
  return S.labels[shortcutKeyJSON(s)] || s.key || "";
}

// Lower case, with no accents or signs such as ®.
export function plain(s) {
  return s.normalize("NFD").replace(/[\p{M}®™©]/gu, "").toLowerCase();
}

export function wordsIn(s) {
  return s.match(/[\p{L}\p{N}]+/gu) || [];
}

// The other boards a shortcut also switches, by name.
export function alsoUsedBy(s, deviceId) {
  if (!s) return [];
  const same = (o) => o && o.vk === s.vk && o.mods === s.mods;
  return devices()
    .filter((d) => d.id !== deviceId && d.enabled)
    .filter((d) => same(d.nextProfile) || same(d.previousProfile) || d.profiles.some((p) => same(p.shortcut)))
    .map(boardName);
}
