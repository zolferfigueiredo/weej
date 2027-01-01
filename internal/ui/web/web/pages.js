// The pages beside the board's own: button lights, board settings, General, About, the first
// start, and what stands in the panel's place while a board is calibrated or arranged.
import { currentLang, t } from "./bridge.js";
import { STRIP_ROWS } from "./device.js";
import { canMove } from "./edits.js";
import { icon } from "./icons.js";
import { btn, field, group, iconBtn, keysSet, recorderNote, row, select, stop, toggle } from "./kit.js";
import { S, alsoUsedBy, boardName, controlName, devices, esc, escAttr, isSMC, pickedOf, statusOf } from "./state.js";

const LAMPS = [...Array(32).keys()];

// --- Button lights -------------------------------------------------------------------------------

export function lightsPage(d) {
  const now = d.lights || "off";
  const lit = new Set(S.init.lightSamples[now]);
  const lamps = STRIP_ROWS.map(([, letter], r) =>
    [...Array(8).keys()].map((i) => `<span class="lamp${lit.has(r * 8 + i) ? " lit" : ""}">${letter || `<i class="sq"></i>`}</span>`).join("")
  );
  const dots = (p) => {
    const on = new Set(S.init.lightSamples[p]);
    return `<svg class="dots" width="50" height="26" viewBox="0 0 50 26" aria-hidden="true">${LAMPS.map((i) => `<circle cx="${3 + (i % 8) * 6.25}" cy="${3 + (i >> 3) * 6.6}" r="2.2"${on.has(i) ? ` class="on"` : ""}/>`).join("")}</svg>`;
  };
  const patterns = S.init.lightPatterns;
  const tab = stop(patterns, (p) => p === now);
  const tiles = patterns.map((p, n) => {
    const on = p === now;
    return `<button type="button" class="tile pattern${on ? " on" : ""}" role="radio" aria-checked="${on}" data-action="lights" data-pattern="${p}"${tab(n)}>${p === "random" ? `<span class="dots">${icon("shuffle", 24)}</span>` : dots(p)}<span class="tile-words"><span>${esc(t(`lights.${p}`))}</span></span>${on ? `<i class="tick-badge">${icon("check", 12)}</i>` : ""}</button>`;
  });
  const sound = now.startsWith("eq") ? ` ${t("lights.sound_note")}` : "";
  return `<section class="plate lights-plate"><div class="lights-words"><h2>${esc(t(`lights.${now}`))}</h2><p>${esc(t("lights_note") + sound)}</p></div><div class="lamps" aria-hidden="true">${lamps.join("")}</div></section>
    <div class="patterns" role="radiogroup" aria-label="${escAttr(t("lights"))}">${tiles.join("")}</div>`;
}

// --- Board settings ------------------------------------------------------------------------------

const status = (kind, text) => `<span class="status ${kind}">${kind === "busy" ? icon("warn", 14) : "<i></i>"}${esc(text)}</span>`;

export function statusWords(d) {
  const s = statusOf(d.id);
  if (!d.enabled) return ["off", t("status.off")];
  if (s.busy) return ["busy", t("port_in_use")];
  if (s.connected) return ["good", t("status.connected")];
  return ["away", t("status.disconnected")];
}

export const statusHTML = (d) => status(...statusWords(d));

function fullStatus(d) {
  const s = statusOf(d.id);
  if (d.enabled && s.connected && s.port !== d.name) return status("good", t("connected", { port: s.port }));
  if (d.enabled && s.busy) return status("busy", t("port_busy", { port: s.port }));
  return statusHTML(d);
}

// WEEJ_PORT sets the port of the first DIY board only.
const forcedPort = (d) => (d.type === "diy" && devices().find((b) => b.type === "diy") === d ? S.init.forcedPort : "");

// The ports a board of a type can be on, [[value, text], …]. One that another board uses says so.
export function portOptions(type, value, id) {
  const named = (port, text) => {
    const other = devices().find((d) => d.id !== id && d.port && d.port === port);
    return [port, other ? t("device.used_by", { port: text, board: boardName(other) }) : text];
  };
  const list = type === "diy" ? (S.ports || []).map((p) => named(p.name, p.product ? `${p.name} (${p.product})` : p.name)) : S.midiInputs.map((name) => named(name, name));
  if (type !== "midi") list.unshift(["", t("port_auto")]);
  else if (!value) list.unshift(["", t("device.pick_input")]);
  if (value && !list.some(([v]) => v === value)) list.push([value, value]);
  return list;
}

export function baudOptions(value) {
  const rates = S.init.baudRates.includes(value) ? S.init.baudRates : [...S.init.baudRates, value];
  return rates.map((r) => [String(r), String(r)]);
}

function countsOf(d) {
  const n = (kind) => d.controls.filter((c) => c.kind === kind).length;
  return [["knob", "knobs"], ["fader", "list.faders"], ["button", "list.buttons"]]
    .filter(([kind]) => n(kind))
    .map(([kind, key]) => `${t(key)}: ${n(kind)}`)
    .join(", ");
}

export function boardPage(d) {
  const smc = isSMC(d);
  const forced = forcedPort(d);
  const port = forced
    ? row(t("port"), `<span class="plain-value">${esc(forced)}</span>`, t("port_forced", { port: forced }))
    : row(t("port"), select("board-port", portOptions(d.type, d.port, d.id), d.port, t("port"), 210) + iconBtn("refresh", t("refresh"), { cls: "boxed", action: "refresh-ports" }), t(d.type === "midi" ? "mixer_port_note" : "port_note"));
  const link = [row(t("status"), `${fullStatus(d)}${btn(t("reconnect"), { off: !d.enabled, action: "reconnect" })}`), port];
  if (d.type === "diy") {
    const baud = d.baudRate || 9600;
    link.push(row(t("baud_rate"), select("board-baud", baudOptions(baud), String(baud), t("baud_rate"), 120), t("baud_note")));
    link.push(row(t("speed"), select("board-speed", ["slow", "medium", "fast", "superFast"].map((v) => [v, t(`speed.${v}`)]), d.speed, t("speed"), 200), t("speed_note")));
  }
  const step = (key, name, keys) => {
    const said = recorderNote(name, d.id);
    const also = alsoUsedBy(keys, d.id);
    return row(t(key), keysSet(name, keys, d.id), said ? said.text : also.length ? t("shortcut.also_used", { names: also.join(", ") }) : "", said && said.warn);
  };
  const board = [
    row(t("name"), field("board-name", d.name, t("name"), { w: 210 })),
    row(t("device.type"), `<span class="plain-value">${esc(t(`device.type.${d.type}`))}</span>`),
    row(t("board.use"), toggle("enabled", d.enabled, t("board.use")), t("board.use_note")),
  ];
  const controls = smc
    ? [row(t("lights"), btn(t(`lights.${d.lights || "off"}`), { action: "page", page: "lights" }), t("lights_note"))]
    : [row(countsOf(d) || t("board.empty"), btn(t("calibrate"), { action: "calibrate-board", off: !d.controls.length }), t("board.controls_note"))];
  // Only for the kinds the board has, the note under the first.
  const curves = [["fader", "list.faders", d.faderCurve], ["knob", "knobs", d.knobCurve]]
    .filter(([kind]) => d.controls.some((c) => c.kind === kind))
    .map(([kind, key, curve]) => row(t(key), select(`board-${kind}-curve`, ["linear", "logarithmic"].map((v) => [v, t(`curve.${v}`)]), curve, `${t("curve")}: ${t(key)}`, 200)));
  return `<div class="page two"><div>${group(t("board"), board)}${group(t("connection"), link)}</div>
    <div>${group(smc ? t("lights") : t("page.controls"), controls)}${curves.length ? group(t("curve"), curves, t("curve_note")) : ""}${group(t("switch_profile"), [step("next_profile", "next", d.nextProfile), step("previous_profile", "previous", d.previousProfile)])}${group(t("remove_board"), [row(t("device.remove_info"), btn(`${t("device.remove")}…`, { cls: "danger", action: "remove-board" }))])}</div></div>`;
}

// --- General and About ---------------------------------------------------------------------------

export function generalPage() {
  const g = S.draft;
  const every = String(g.updateEvery);
  const often = [["86400", "daily"], ["604800", "weekly"]];
  if (S.init.offersHourly) often.unshift(["3600", "hourly"]);
  const name = often.find(([seconds]) => seconds === every)?.[1];
  const app = [
    row(t("language"), select("language-select", S.init.languages.map((l) => [l.code, l.name]), currentLang(), t("language"), 190)),
    row(t("login"), toggle("login", S.init.login, t("login"), !S.init.loginAvailable)),
    row(t("auto"), select("update-every", [...often, ["0", "never"]].map(([seconds, key]) => [seconds, t(key)]), every, t("auto"), 190), name ? t(`general.auto_update_${name}`) : ""),
    row(t("general.auto_install"), toggle("installUpdates", g.installUpdates, t("general.auto_install"), every === "0"), t("general.auto_install_note")),
    row(t("usage_data"), toggle("usageData", S.init.usageData, t("usage_data")), t("usage_data_note")),
  ];
  if (S.init.beta) app.push(row(t("change_log"), btn(t("change_log.open"), { cls: "quiet", action: "open-change-folder" }) + toggle("changeLog", S.init.changeLog, t("change_log")), t("change_log.note")));
  const shown = !g.hideTrayIcon;
  const tray = [
    row(t("show_icon"), toggle("showIcon", shown, t("show_icon")), t("hide_icon_note")),
    row(t("profile_list"), toggle("showProfileList", g.showProfileList && shown, t("profile_list"), !shown), t("profile_list_note")),
  ];
  return `<div class="page one">${group(t("general.app"), app)}${group(t("general.tray"), tray)}</div>`;
}

const link = (text, url) => `<a href="#" class="link" data-action="open-url" data-url="${escAttr(url)}">${esc(text)}</a>`;

export function aboutPage() {
  const i = S.init;
  const update = i.update
    ? `<p class="about-new">${esc(t("update_available"))}</p>${btn(t("install_now", { version: i.update }), { cls: "accent", action: "install-update", off: i.updateBusy })}`
    : btn(t("check"), { action: "check-updates", off: i.updateBusy });
  // The switch is there from the first beta that ran on this PC on, in every later version.
  const betas = i.checkBetas === null ? "" : `<div class="about-beta"><span>${esc(t("check_betas"))}</span>${toggle("checkBetas", i.checkBetas, t("check_betas"))}</div>`;
  return `<div class="page about"><img class="about-icon" src="${escAttr(i.icon)}" width="112" height="112" alt="" /><h1>WeeJ</h1><p>${esc(t("made_by"))} ${link("Zolfer Figueiredo", i.madeBy)}</p><p class="note">${esc(t("version", { version: i.version }))}</p>
    <div class="about-update">${update}${betas}</div>
    <p>${link(t("website"), i.website)}</p><p>${esc(t("liked"))} ${link(t("coffee"), i.coffee)}</p><p>${esc(t("on_macos"))} ${link("TheeJ", i.theej)}</p><p class="note">${esc(t("inspired_by"))} ${link("deej", i.deej)}</p></div>`;
}

// --- First start ---------------------------------------------------------------------------------

export function languagePage() {
  const all = S.init.languages;
  const now = currentLang();
  const tab = stop(all, (l) => l.code === now);
  const tiles = all.map((l, n) => {
    const on = l.code === now;
    return `<button type="button" class="lang${on ? " on" : ""}" role="radio" aria-checked="${on}" lang="${l.code}" data-action="set-language" data-code="${l.code}"${tab(n)}>${esc(l.name)}${on ? `<i class="tick-badge">${icon("check", 12)}</i>` : ""}</button>`;
  });
  return `<div class="first"><img src="${escAttr(S.init.icon)}" width="72" height="72" alt="" /><h1>${esc(t("choose_language"))}</h1><p>${esc(t("language_note"))}</p><div class="langs" role="radiogroup" aria-label="${escAttr(t("choose_language"))}">${tiles.join("")}</div>${btn(t("continue"), { cls: "accent wide", action: "first-continue" })}</div>`;
}

export function countPage() {
  const counts = [1, 2, 3, 4].map((n) => `<button type="button" class="count" data-action="setup-count" data-count="${n}">${n}</button>`);
  return `<div class="first"><h1>${esc(t("setup.title"))}</h1><p>${esc(t("setup.note"))}</p><div class="counts">${counts.join("")}</div></div>`;
}

// --- Calibration, on the board itself ------------------------------------------------------------

// What to do now, and the note or warning under it.
export function wizardWords(d) {
  const w = S.wizard;
  const name = w.control >= 0 ? controlName(d, w.control) : "";
  if (w.starting) return { title: t("wizard.title", { name: boardName(d) }), note: t("wizard.starting"), warn: "" };
  let title = "";
  let note = "";
  if (w.done) [title, note] = [t("wizard.done"), t("wizard.done_note")];
  else if (w.stage === "zero") [title, note] = [t("wizard.zero"), t("wizard.zero_note")];
  else if (w.stage === "full") [title, note] = [t("wizard.full"), t("wizard.full_note")];
  else [title, note] = [t(w.stage === "press" ? "wizard.press" : "wizard.find", { name }), t("wizard.step", { i: w.index + 1, n: w.total })];
  if (!statusOf(d.id).connected) return { title, note: t("wizard.waiting", { name: boardName(d) }), warn: "" };
  const warns = {
    wrong: () => t("wizard.wrong", { other: controlName(d, w.other), name }),
    mismatch: () => t("wizard.mismatch", { name }),
    nothing: () => t("wizard.nothing"),
    unswept: () => t("wizard.unswept"),
  };
  return { title, note, warn: w.warning ? warns[w.warning]() : "" };
}

export function wizardPanel(d) {
  const w = S.wizard;
  const { title, note, warn } = wizardWords(d);
  const op = (text, name, cls = "", off = false) => btn(text, { cls, off, action: "wizard-op", op: name });
  const finding = !w.starting && !w.done && w.control >= 0;
  const reading = w.stage === "zero" || w.stage === "full";
  let count = "";
  if (finding && w.stage === "press") count = `<span class="presses">${[...Array(w.need).keys()].map((i) => `<i class="${i < w.count ? "on" : ""}"></i>`).join("")}</span><span>${esc(t("wizard.count", { n: w.count, of: w.need }))}</span>`;
  const bars = [...Array(w.total || 0).keys()].map((i) => `<i class="${w.done || (finding && i < w.index) ? "done" : finding && i === w.index ? "now" : ""}"></i>`).join("");
  let next = "";
  if (w.done) next = op(t("wizard.finish"), "finish", "accent");
  else if (reading) next = op(t("wizard.next"), "next", "accent", !statusOf(d.id).connected);
  let start = "";
  if (w.skipAll) start = btn(t("wizard.skip_all"), { tip: t("wizard.skip_all_tip"), action: "wizard-op", op: "skipAll" });
  else if (!w.starting && !w.done && w.stage !== "zero") start = op(t("wizard.redo"), "redo");
  return `<section class="panel wizard"><div class="bars">${bars}</div><h2>${esc(title)}</h2>${warn ? `<p class="wizard-warn">${icon("warn", 20)}<span>${esc(warn)}</span></p>` : `<p>${esc(note)}</p>`}${count ? `<p class="wizard-count">${count}</p>` : ""}
    <footer>${start}${finding ? op(t("wizard.skip"), "skip") : ""}<span class="grow"></span>${next}${op(t("cancel"), "cancel")}</footer></section>`;
}

// --- Arranging the drawing -----------------------------------------------------------------------

export function arrangePanel(d) {
  const k = pickedOf(d);
  const arrows = ["left", "up", "down", "right"].map((a) => `<button type="button" class="arrow" data-action="move-control" data-dir="${a}" aria-label="${escAttr(t(`board.${a}`))}" title="${escAttr(t(`board.${a}`))}"${canMove(d, k, a) ? "" : " disabled"}>${icon(a === "down" ? "dn" : a, 20)}</button>`);
  return `<section class="panel arranging"><div><h2>${esc(t("arrange.title", { name: controlName(d, k) }))}</h2><p>${esc(t("arrange.note"))}</p></div><div class="arrows">${arrows.join("")}</div>${btn(t("done"), { cls: "accent", action: "arrange" })}</section>`;
}
