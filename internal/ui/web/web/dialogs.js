// What floats over the page: a profile's card, and the dialogs, laid out as Windows lays out its
// own.
import { appsDialog } from "./apps.js";
import { t } from "./bridge.js";
import { icon } from "./icons.js";
import { btn, field, iconBtn, keysSet, recorderNote, select, stop } from "./kit.js";
import { baudOptions, portOptions } from "./pages.js";
import { mini } from "./stage.js";
import { S, V, alsoUsedBy, boardName, deviceById, esc, escAttr } from "./state.js";

export function profileCard(d) {
  const i = d.profile;
  const p = d.profiles[i];
  const name = `profile:${i}`;
  const said = recorderNote(name, d.id);
  const also = alsoUsedBy(p.shortcut, d.id);
  const note = said ? said.text : also.length ? t("shortcut.also_used", { names: also.join(", ") }) : t("profile.switch_note");
  return `<div class="flyout" id="card" role="dialog" aria-label="${escAttr(t("profile"))}"><div class="pair"><label for="profile-name">${esc(t("name"))}</label>${field("profile-name", p.name, t("name"), { hint: t("profile_n", { n: i + 1 }) })}</div>
    <div class="pair"><span>${esc(t("shortcut"))}</span>${keysSet(name, p.shortcut, d.id)}</div><p class="note${said && said.warn ? " warn-text" : ""}">${esc(note)}</p>
    <footer>${V.cardNew ? btn(t("profile.import"), { action: "import-profile" }) : btn(t("profile.export"), { action: "export-profile" })}<span class="grow"></span>${btn(t("remove_profile"), { cls: "danger", off: d.profiles.length < 2, action: "remove-profile" })}</footer></div>`;
}

const scrim = (html) => `<div class="scrim">${html}</div>`;

export const newBoard = () => ({ kind: "add", name: "", type: "diy", port: "", baud: 9600, knobs: 4, faders: 0, buttons: 0 });

export function addReady(a) {
  return a.name.trim() !== "" && (a.type !== "midi" || a.port !== "") && (a.type === "smc" || a.knobs + a.faders + a.buttons > 0);
}

function stepper(label, kind, n) {
  const step = (by, sign, off) => `<button type="button" data-action="step-count" data-kind="${kind}" data-by="${by}" aria-label="${escAttr(label)} ${by < 0 ? "-" : "+"}"${off ? " disabled" : ""}>${icon(sign, 12)}</button>`;
  return `<div class="stepper"><span>${esc(label)}</span><span class="step-box">${step(-1, "minus", n === 0)}<input id="add-${kind}" type="text" inputmode="numeric" value="${n}" aria-label="${escAttr(label)}" autocomplete="off" />${step(1, "plus", n === 64)}</span></div>`;
}

const many = (s) => [...s].map((c) => ({ kind: { k: "knob", f: "fader", b: "button" }[c] }));
const TYPES = [
  { type: "diy", controls: many("kkkkkbbbb"), layout: [[0, 1, 2, 3, 4], [5, 6, 7, 8]] },
  { type: "smc", controls: [] },
  { type: "midi", controls: many("kkkkffffbbbb"), layout: [[0, 1, 2, 3], [4, 5, 6, 7], [8, 9, 10, 11]] },
];

function addDialog(a) {
  const counts = a.type !== "smc";
  const title = S.setup ? t("setup.board", { n: S.setup.done + 1, of: S.setup.total }) : t("add.title");
  const tab = stop(TYPES, (s) => s.type === a.type);
  const types = TYPES.map((s, n) => {
    const on = s.type === a.type;
    return `<button type="button" class="type${on ? " on" : ""}" role="radio" aria-checked="${on}" data-action="add-type" data-type="${s.type}"${tab(n)}>${mini(s)}<span>${esc(t(`device.type.${s.type}`))}</span>${on ? `<i class="tick-badge">${icon("check", 12)}</i>` : ""}</button>`;
  });
  const baud = a.type === "diy" ? `<div class="pair"><span>${esc(t("baud_rate"))}</span><span class="set">${select("add-baud", baudOptions(a.baud), String(a.baud), t("baud_rate"))}</span><p class="note">${esc(t("baud_note"))}</p></div>` : "";
  const steppers = counts ? `<div class="steppers">${stepper(t("knobs"), "knobs", a.knobs)}${stepper(t("list.faders"), "faders", a.faders)}${stepper(t("list.buttons"), "buttons", a.buttons)}</div>` : "";
  return scrim(`<div class="dialog dialog-add" role="dialog" aria-modal="true" aria-label="${escAttr(title)}"><div class="dialog-title">${esc(title)}</div>
    <div class="types" role="radiogroup" aria-label="${escAttr(t("device.type"))}">${types.join("")}</div>
    <p class="note type-note">${esc(t(`add.type_note.${a.type}`))}</p>
    <div class="add-form"><div class="add-fields"><div class="pair"><label for="add-name">${esc(t("name"))}</label>${field("add-name", a.name, t("name"), { hint: t("add.name_hint") })}</div>
      <div class="pair"><span>${esc(t("port"))}</span><span class="set">${select("add-port", portOptions(a.type, a.port, ""), a.port, t("port"))}${iconBtn("refresh", t("refresh"), { cls: "boxed", action: "refresh-ports" })}</span><p class="note">${esc(t(a.type === "midi" ? "mixer_port_note" : "port_note"))}</p></div>
      ${baud}</div>
      <div class="add-look"><div class="plate look" id="look" aria-hidden="true"></div>${steppers}</div></div>
    <div class="dialog-actions">${btn(t(counts ? "add.next" : "add.add"), { cls: "accent", off: !addReady(a), action: "add-confirm" })}${btn(t("cancel"), { action: "cancel-dialog" })}</div></div>`);
}

// The board the add dialog is about to make, drawn as the counts change.
export function lookOf(a) {
  const controls = [];
  const layout = [];
  for (const [kind, n] of a.type === "smc" ? [] : [["knob", a.knobs], ["fader", a.faders], ["button", a.buttons]]) {
    if (n) layout.push([...Array(n).keys()].map((i) => i + controls.length));
    for (let i = 0; i < n; i++) controls.push({ kind, input: 0 });
  }
  return { id: "look", name: "", type: a.type, controls, layout, profile: 0, profiles: [{ name: "", jobs: [], buttons: {} }] };
}

function removeDialog(dlg) {
  const d = deviceById(dlg.id);
  const board = dlg.kind === "remove-board";
  const name = board ? boardName(d) : d.profiles[d.profile].name;
  const title = name ? t("remove_named", { name }) : t("remove_this_profile");
  return scrim(`<div class="dialog dialog-ask" role="alertdialog" aria-modal="true" aria-label="${escAttr(title)}" aria-describedby="ask-note"><div class="dialog-title">${esc(title)}</div><p id="ask-note">${esc(t(board ? "device.remove_info" : "remove_profile_info"))}</p><div class="dialog-actions">${btn(t("remove"), { cls: "danger-fill", action: "confirm-dialog" })}${btn(t("cancel"), { action: "cancel-dialog" })}</div></div>`);
}

export function dialogs() {
  const dlg = S.dialog;
  // "adding" is a board on its way from Go.
  if (!dlg || dlg.kind === "adding") return "";
  if (dlg.kind === "add") return addDialog(dlg);
  if (dlg.kind === "apps") return scrim(appsDialog(dlg));
  return removeDialog(dlg);
}
