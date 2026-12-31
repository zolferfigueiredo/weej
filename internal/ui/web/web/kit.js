// The few pieces every page is built from.
import { t } from "./bridge.js";
import { icon } from "./icons.js";
import { shortcutControl } from "./pickers.js";
import { S, esc, escAttr } from "./state.js";

const attrs = (data) => Object.entries(data).map(([k, v]) => ` data-${k}="${escAttr(v)}"`).join("");

export const btn = (text, { cls = "", lead = "", off = false, tip = "", ...data } = {}) =>
  `<button type="button" class="btn ${cls}"${attrs(data)}${tip ? ` title="${escAttr(tip)}"` : ""}${off ? " disabled" : ""}>${lead ? icon(lead) : ""}<span>${esc(text)}</span></button>`;

export const iconBtn = (name, text, { cls = "", off = false, px = 16, id = "", ...data } = {}) =>
  `<button type="button" class="icon-btn ${cls}"${id ? ` id="${id}"` : ""}${attrs(data)} aria-label="${escAttr(text)}" title="${escAttr(text)}"${off ? " disabled" : ""}>${icon(name, px)}</button>`;

export const toggle = (name, on, label, off = false) =>
  `<button type="button" class="toggle" role="switch" data-action="toggle" data-name="${name}" aria-checked="${!!on}" aria-label="${escAttr(label)}"${off ? " disabled" : ""}><i></i></button>`;

// options is [[value, text], …].
export const optionsHTML = (options, chosen) => options.map(([v, text]) => `<option value="${escAttr(v)}"${v === chosen ? " selected" : ""}>${esc(text)}</option>`).join("");

export const select = (id, options, chosen, label, w = 0) =>
  `<span class="sel"${w ? ` data-style="width:${w}px"` : ""}><select id="${id}" aria-label="${escAttr(label)}">${optionsHTML(options, chosen)}</select>${icon("down", 12)}</span>`;

export const field = (id, value, label, { hint = "", w = 0 } = {}) =>
  `<input class="input" id="${id}" type="text" aria-label="${escAttr(label)}" value="${escAttr(value)}" placeholder="${escAttr(hint)}" spellcheck="false" autocomplete="off"${w ? ` data-style="width:${w}px"` : ""} />`;

const recordingAt = (name, device) => S.recording && S.recording.field === name && S.recording.device === device;

export const keysSet = (name, shortcut, device) => `<span class="keys-set${recordingAt(name, device) ? " rec" : ""}">${shortcutControl(name, shortcut, device)}</span>`;

// Why the keys just pressed were refused, or how to record while it does.
export function recorderNote(name, device) {
  if (!recordingAt(name, device)) return null;
  const why = S.recording.rejected;
  return { text: t({ taken: "shortcut.taken", clash: "shortcut.clash" }[why] || "shortcut_tip"), warn: !!why };
}

// A setting: its name and note on the left, what sets it on the right.
export const row = (title, control = "", note = "", warn = false) =>
  `<div class="row"><div class="row-words"><div class="row-title">${esc(title)}</div>${note ? `<div class="note${warn ? " warn-text" : ""}">${esc(note)}</div>` : ""}</div><div class="row-set">${control}</div></div>`;

// The note is about every row. One about a single row goes in it.
export const group = (title, rows, note = "") => `<section class="group"><h2>${esc(title)}</h2>${note ? `<p class="note">${esc(note)}</p>` : ""}<div class="card">${rows.join("")}</div></section>`;

// Where Tab stops in a set the arrow keys walk: on what is picked, else on the first.
export const stop = (list, isOn) => {
  const at = Math.max(0, list.findIndex(isOn));
  return (i) => ` tabindex="${i === at ? 0 : -1}"`;
};
