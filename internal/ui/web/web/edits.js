// Every change is saved as it is made, and can be taken back. S.draft is what the page shows and
// S.sent what Go has: save() sends Go what differs between them and keeps it as one step.
import { send } from "./bridge.js";
import { S, activeProfile, boardLayout, clampIndex, clone, deviceById, devices, jobsOf, kindOf } from "./state.js";

const BOARD = ["name", "enabled", "port", "baudRate", "speed", "faderCurve", "knobCurve", "lights", "nextProfile", "previousProfile", "layout", "profile", "profiles"];
const APP = ["hideTrayIcon", "showProfileList", "updateEvery", "installUpdates"];

// What Go changes by itself too, so a step only takes back what is still as it left it.
const SHARED = ["profile", "lights", "updateEvery"];

const MOST = 50;

const flat = (v) => JSON.stringify(v ?? "");

function put(to, field, v) {
  if (v === undefined || v === null) delete to[field];
  else to[field] = clone(v);
}

let done = [];
let undone = [];
// The field being typed in, whose letters all belong to one step.
let typing = "";

// A board as Go is told of it. An action still waiting for its app, address or keys isn't one yet,
// and a board being renamed keeps its name until it has a new one.
function settled(d, was) {
  const now = clone(d);
  if (was && !now.name.trim()) now.name = was.name;
  for (const p of now.profiles) {
    if (!p.shortcut) delete p.shortcut;
    p.jobs ||= [];
    d.controls.forEach((_, k) => (p.jobs[k] ||= []));
    for (const key in p.buttons) {
      p.buttons[key] = p.buttons[key].filter((a) => !/^(open|close|url|keys):$/.test(a));
      if (!p.buttons[key].length) delete p.buttons[key];
    }
  }
  return now;
}

export function load(settings) {
  S.draft = clone(settings);
  S.draft.devices ||= [];
  S.sent = { ...clone(S.draft), devices: S.draft.devices.map((d) => settled(d)) };
  done = [];
  undone = [];
  typing = "";
}

function differences(now, was, fields, id) {
  const parts = fields.filter((f) => flat(now[f]) !== flat(was[f])).map((f) => ({ id, f, before: clone(was[f] ?? null), after: clone(now[f] ?? null) }));
  // Which profile is in use goes by its place, so it belongs to the same step as the list.
  const list = parts.find((p) => p.f === "profiles");
  if (list && list.before.length !== list.after.length) {
    if (!parts.some((p) => p.f === "profile")) parts.push({ id, f: "profile", before: was.profile, after: now.profile });
  } else if (list) list.at = now.profile;
  return parts;
}

// Saves what changed. key names the field being typed in, and step is false for what isn't worth
// taking back, such as which profile is in use.
export function save(key = "", step = true) {
  const parts = [];
  for (const d of devices()) {
    const was = deviceById(d.id, S.sent);
    if (!was) continue;
    const now = settled(d, was);
    const own = differences(now, was, BOARD, d.id);
    if (!own.length) continue;
    for (const p of own) put(was, p.f, p.after);
    parts.push(...own);
    send({ type: "setDevice", device: now, fields: own.map((p) => p.f) });
  }
  const own = differences(S.draft, S.sent, APP, "");
  if (own.length) {
    for (const p of own) put(S.sent, p.f, p.after);
    parts.push(...own);
    send({ type: "setApp", ...Object.fromEntries(own.map((p) => [p.f, p.after])) });
  }
  if (step && parts.length) record(key, parts);
  typing = key;
}

function record(key, parts) {
  undone = [];
  const last = done[done.length - 1];
  if (!key || typing !== key || !last || last.key !== key) {
    done = [...done, { key, parts }].slice(-MOST);
    return;
  }
  for (const p of parts) {
    const same = last.parts.find((q) => q.id === p.id && q.f === p.f);
    if (same) same.after = p.after;
    else last.parts.push(p);
  }
}

// Leaving a field ends its step.
export const seal = () => {
  typing = "";
};

export const canUndo = () => done.length > 0;
export const canRedo = () => undone.length > 0;

// Both return the step they turned, so the window can show where it was.
export const undo = () => turn(done, undone, true);
export const redo = () => turn(undone, done, false);

function turn(from, to, back) {
  const step = from.pop();
  if (!step) return null;
  to.push(step);
  typing = "";
  if (step.board) {
    if (back) putBack(step);
    else takeOut(step);
    return step;
  }
  for (const p of step.parts) {
    const it = p.id ? deviceById(p.id) : S.draft;
    const [now, next] = back ? [p.after, p.before] : [p.before, p.after];
    if (it && !(SHARED.includes(p.f) && flat(it[p.f]) !== flat(now))) put(it, p.f, next);
    // Taking back what was done in another profile shows that one again.
    if (it && p.at !== undefined) it.profile = p.at;
  }
  for (const d of devices()) d.profile = clampIndex(d.profile, d.profiles.length);
  save("", false);
  return step;
}

export function removeBoard(id) {
  const step = { board: { id } };
  undone = [];
  typing = "";
  done = [...done, step].slice(-MOST);
  takeOut(step);
}

function takeOut(step) {
  const { id } = step.board;
  step.at = devices().findIndex((d) => d.id === id);
  step.board = settled(devices()[step.at], deviceById(id, S.sent));
  forget(id);
  send({ type: "removeDevice", device: id });
}

function putBack({ board, at }) {
  for (const s of [S.draft, S.sent]) s.devices.splice(at, 0, clone(board));
  send({ type: "restoreDevice", device: board, at });
}

export function forget(id) {
  for (const s of [S.draft, S.sent]) s.devices = devices(s).filter((d) => d.id !== id);
}

// What Go changed by itself, and has already saved: a board's fields, or the app's when id is "".
export function fromGo(id, fields) {
  for (const s of [S.draft, S.sent]) {
    const it = id ? deviceById(id, s) : s;
    if (it) for (const f in fields) put(it, f, fields[f]);
  }
}

export function added(dev) {
  forget(dev.id);
  for (const s of [S.draft, S.sent]) s.devices.push(clone(dev));
}

// --- What a drag or the arrow keys change ----------------------------------------------------------

// The controls of k's kind, in the board's own order: jobs move among these.
export const likeControls = (d, k) => d.controls.map((_, i) => i).filter((i) => kindOf(d, i) === kindOf(d, k));

// Moves what one control does to another of its kind, and the jobs between along by one.
export function moveJobs(d, from, to) {
  const controls = likeControls(d, from);
  const start = controls.indexOf(from);
  const end = controls.indexOf(to);
  if (from === to || start < 0 || end < 0) return;
  const jobs = controls.map((k) => jobsOf(d, k));
  jobs.splice(end, 0, ...jobs.splice(start, 1));
  controls.forEach((k, i) => (activeProfile(d).jobs[k] = jobs[i]));
}

export function canMove(d, k, dir) {
  const layout = boardLayout(d);
  const r = layout.findIndex((row) => row.includes(k));
  if (r < 0) return false;
  const i = layout[r].indexOf(k);
  if (dir === "left") return i > 0;
  if (dir === "right") return i < layout[r].length - 1;
  // Moving past the first or last row starts a new one, unless the control is alone in its row.
  return layout[r].length > 1 || (dir === "up" ? r > 0 : r < layout.length - 1);
}

export function moveControl(d, k, dir) {
  if (!canMove(d, k, dir)) return;
  const layout = boardLayout(d);
  const r = layout.findIndex((row) => row.includes(k));
  const i = layout[r].indexOf(k);
  if (dir === "left") return placeControl(d, k, r, i - 1);
  if (dir === "right") return placeControl(d, k, r, i + 2);
  const to = dir === "up" ? r - 1 : r + 1;
  if (layout[to]) placeControl(d, k, to, Math.min(i, layout[to].length));
  else placeControl(d, k, Math.max(to, 0), 0, true);
}

// Puts a control before place i of row r of the drawing, or in a new row there.
export function placeControl(d, k, r, i, fresh = false) {
  const layout = boardLayout(d);
  // The place is held by a null until the control has left its own, so none shifts meanwhile.
  if (fresh) layout.splice(r, 0, [null]);
  else layout[r].splice(i, 0, null);
  d.layout = layout.map((row) => row.filter((c) => c !== k).map((c) => c ?? k)).filter((row) => row.length);
}
