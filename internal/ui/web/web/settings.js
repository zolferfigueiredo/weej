// WeeJ's window: the header with the boards, the sidebar with the profiles of the open one, and the
// board itself with its panel, or one of the pages. Its parts are drawn from S and V, and only a part
// that changed is drawn again.
import { appById, onAppIcons, onAppSearch, onApps, onAppsKey, openApps } from "./apps.js";
import { applyDataStyles, connect, plural, send, t } from "./bridge.js";
import { addReady, dialogs, lookOf, newBoard, profileCard } from "./dialogs.js";
import { added, canRedo, canUndo, forget, fromGo, likeControls, load, moveControl, moveJobs, placeControl, redo, removeBoard, save, seal, undo } from "./edits.js";
import { icon, picture } from "./icons.js";
import { btn, iconBtn } from "./kit.js";
import { aboutPage, arrangePanel, boardPage, countPage, generalPage, languagePage, lightsPage, statusHTML, statusWords, wizardPanel, wizardWords } from "./pages.js";
import { levelOf, panel, shownGroup } from "./panel.js";
import { actionKind, actionLabel, jobKey, replaceKind, toggleAction, toggleJob } from "./pickers.js";
import { faceOf, mini, redrawControl, relabelControl, stage, wordsOf } from "./stage.js";
import {
  S,
  V,
  actionsOf,
  activeProfile,
  boardLayout,
  boardName,
  buttonKey,
  clampIndex,
  controlName,
  controlOfKey,
  currentBoard,
  deviceById,
  devices,
  esc,
  escAttr,
  freeName,
  isButton,
  isSMC,
  jobsOf,
  pickedOf,
  profileLabel,
  setActions,
  shortcutLabel,
  statusOf,
} from "./state.js";

const at = (id) => document.getElementById(id);
const root = at("root");
const head = at("head");
const side = at("side");
const main = at("main");
const float = at("float");

const away = () => V.page === "general" || V.page === "about";

// Below this there is no room for the wide sidebar.
const roomy = () => innerWidth >= 1000;
const isWide = () => V.wide && roomy();

// --- Header --------------------------------------------------------------------------------------

const sideBtn = (off = false) =>
  `<button type="button" class="icon-btn side-btn" id="side-btn" data-action="side" aria-expanded="${isWide()}" aria-label="${escAttr(t(isWide() ? "side.narrow" : "side.widen"))}" title="${escAttr(t(isWide() ? "side.narrow" : "side.widen"))}"${off || !roomy() ? " disabled" : ""}>${icon("sidebar", 20)}</button>`;

function boardButton(d, open, tab) {
  const says = `${boardName(d)}, ${statusWords(d)[1]}`;
  return `<button type="button" class="board${!open ? "" : away() ? " behind" : " inv"}" role="tab" aria-selected="${open && !away()}" tabindex="${tab ? 0 : -1}" aria-label="${escAttr(says)}" title="${escAttr(says)}" data-action="board" data-board="${escAttr(d.id)}">${mini(d)}<span class="board-words"><b>${esc(boardName(d))}</b>${statusHTML(d)}</span></button>`;
}

function pages(d) {
  const all = [["controls", "page.controls"], ...(isSMC(d) && !away() ? [["lights", "page.lights"]] : []), ["settings", "settings"]];
  return `<div class="segments" role="tablist">${all
    .map(([id, key], n) => {
      const on = V.page === id;
      return `<button type="button" class="segment${on ? " inv" : ""}" role="tab" aria-selected="${on}" tabindex="${on || (away() && !n) ? 0 : -1}" title="${escAttr(t(key))}" data-action="page" data-page="${id}">${icon(id)}<span>${esc(t(key))}</span></button>`;
    })
    .join("")}</div>`;
}

const history = () =>
  `<div class="history">${iconBtn("undo", `${t("undo")} (Ctrl+Z)`, { off: !canUndo(), px: 18, action: "undo" })}${iconBtn("redo", `${t("redo")} (Ctrl+Y)`, { off: !canRedo(), px: 18, action: "redo" })}</div>`;

function header(d) {
  if (S.wizard)
    return `<header class="head">${sideBtn(true)}<div class="boards"><div class="board title-card">${mini(d)}<span class="board-words"><b>${esc(t("wizard.title", { name: boardName(d) }))}</b>${statusHTML(d)}</span></div></div></header>`;
  const boards = d ? `<div class="boards" role="tablist" aria-label="${escAttr(t("boards.title"))}">${devices().map((b) => boardButton(b, b === d, b === d)).join("")}<span class="board more" hidden></span></div>` : "";
  const arrange =
    d && V.page === "controls" && !isSMC(d) && d.controls.length
      ? `<button type="button" class="btn arrange-btn${V.arrange ? " inv" : ""}" aria-pressed="${V.arrange}" title="${escAttr(t("board.arrange"))}" data-action="arrange">${icon("arrange")}<span>${esc(t("arrange"))}</span></button>`
      : "";
  return `<header class="head">${sideBtn()}${boards}
    <button type="button" class="btn subtle add-board" title="${escAttr(t("boards.add"))}" data-action="add-board">${icon("plus")}<span>${esc(t("boards.add"))}</span></button><span class="grow"></span>
    ${arrange}${d ? pages(d) : ""}${history()}</header>`;
}

// The header gives way in steps until everything fits: words go before boards do.
function fit() {
  const bar = head.querySelector(".head");
  const boards = bar && bar.querySelector(".boards");
  if (!boards) return;
  const over = () => bar.scrollWidth > bar.clientWidth + 0.5 || boards.scrollWidth > boards.clientWidth + 0.5;
  for (let step = 0; step <= 5; step++) {
    bar.dataset.fit = step;
    if (!over()) return;
  }
  const more = boards.querySelector(".more");
  if (!more) return;
  const cards = [...boards.querySelectorAll(".board[data-board]")];
  const hidden = [];
  more.hidden = false;
  while (over() && cards.length > 1) {
    const last = cards.filter((c) => !c.matches(".inv, .behind")).pop();
    cards.splice(cards.indexOf(last), 1);
    last.hidden = true;
    hidden.unshift(last.dataset.board);
    const title = t("more", { n: hidden.length });
    const trouble = hidden.some((id) => statusOf(id).busy);
    more.innerHTML = `<span class="board-words"><b>${esc(title)}</b>${trouble ? `<span class="status busy">${icon("warn", 14)}${esc(t("port_in_use"))}</span>` : ""}</span>${icon("down", 12)}<select id="more-boards" aria-label="${escAttr(title)}"><option value="" selected disabled hidden></option>${hidden.map((id) => `<option value="${escAttr(id)}">${esc(boardName(deviceById(id)))}</option>`).join("")}</select>`;
  }
}

// --- Sidebar -------------------------------------------------------------------------------------

// One letter per profile. Two that start the same take the first letter they differ in as well, and
// a number counts as one letter.
export function initials(names) {
  const split = names.map((n) => n.trim().match(/\d+|\p{L}\p{M}*|[^\s]/gu) || ["?"]);
  return split.map((own, i) => {
    const first = own[0].toLocaleUpperCase();
    const same = split.filter((o, j) => j !== i && o[0].toLocaleUpperCase() === first);
    if (!same.length) return first;
    for (let n = 1; n < own.length; n++) if (same.every((o) => (o[n] || "").toLocaleLowerCase() !== own[n].toLocaleLowerCase())) return first + own[n].toLocaleLowerCase();
    return first + (own[1] || "");
  });
}

function sidebar(d) {
  const wide = isWide();
  const names = d ? d.profiles.map((_, i) => profileLabel(d, i)) : [];
  const short = initials(names);
  const title = d && devices().length > 1 ? t("profiles_for", { name: boardName(d) }) : t("profiles");
  const row = (p, i) => {
    const on = p === activeProfile(d);
    const keys = p.shortcut ? shortcutLabel(p.shortcut) : "";
    const says = names[i] + (keys ? `, ${keys}` : "");
    return `<div class="profile${on ? (away() ? " outlined" : " inv") : ""}${on && V.card ? " carded" : ""}"><button type="button" class="profile-main" aria-pressed="${on}" aria-label="${escAttr(says)}" title="${escAttr(says)}" data-action="profile" data-profile="${i}">${wide ? `<b>${esc(names[i])}</b>${keys ? `<small>${esc(keys)}</small>` : ""}` : `<b>${esc(short[i])}</b>`}</button>${on && wide ? iconBtn("pencil", t("profile.edit"), { cls: "small", id: "pencil", action: "edit-profile" }) : ""}</div>`;
  };
  const nav = (cls, name, key, more = "") =>
    `<button type="button" class="nav${cls}" aria-label="${escAttr(t(key))}" title="${escAttr(t(key))}"${more}><span class="nav-icon">${name}</span><span class="nav-words">${esc(t(key))}</span></button>`;
  const foot = (id, key, dot) => nav(V.page === id ? " inv" : "", icon(id === "general" ? "settings" : "info", 18) + (dot ? `<i class="has"></i>` : ""), key, ` data-action="page" data-page="${id}"${V.page === id ? ` aria-current="page"` : ""}`);
  const profiles = d ? `<h2 title="${escAttr(title)}">${esc(wide ? title : t("profiles"))}</h2><div class="profiles" data-keep="profiles">${d.profiles.map(row).join("")}${nav(" add-profile", icon("plus", 18), "add_profile", ` data-action="add-profile"`)}</div>` : `<div class="profiles"></div>`;
  return `<nav class="side" aria-label="${escAttr(title)}">${profiles}<div class="foot">${foot("general", "tab.general")}${foot("about", "tab.about", !!S.init.update)}</div></nav>`;
}

// --- Main ----------------------------------------------------------------------------------------

// What the window has to say about the board or the last change, one thing at a time.
function noticeOf(d) {
  if (S.wizard) return null;
  if (S.saveFailed) return { kind: "warn", text: t("save_failed") };
  if (S.note) return { ...S.note, button: iconBtn("cross", t("close"), { cls: "small", px: 14, action: "close-notice" }) };
  if (!d || away()) return null;
  const name = boardName(d);
  const s = statusOf(d.id);
  if (!d.enabled) return { text: t("notice.off", { name }), button: btn(t("board.use"), { action: "use-board" }) };
  if (s.busy) return { kind: "warn", text: t("notice.busy", { port: s.port || name }), button: btn(t("reconnect"), { action: "reconnect" }) };
  const bare = isSMC(d) ? 0 : d.controls.filter((c) => c.input == null || c.input < 0).length;
  if (bare) return { kind: "warn", text: plural("notice.calibrate", bare), button: btn(t("calibrate"), { cls: "accent", action: "calibrate-board" }) };
  return s.connected ? null : { text: t("notice.unplugged", { name }) };
}

function noticeHTML(n) {
  if (!n) return "";
  return `<div class="notice ${n.kind || ""}">${icon(n.kind === "warn" ? "warn" : "info", 18)}<span>${esc(n.text)}</span>${n.button || ""}</div>`;
}

function mainHTML(d, notice) {
  if (V.page === "language") return languagePage();
  if (V.page === "general") return notice + generalPage();
  if (V.page === "about") return notice + aboutPage();
  if (V.page === "count" || !d) return notice + countPage();
  if (V.page === "settings") return notice + boardPage(d);
  if (V.page === "lights") return `<div class="fill">${notice}${lightsPage(d)}</div>`;
  return `<div class="fill">${notice}<section class="plate${V.arrange ? " arrange" : ""}" id="plate" aria-label="${escAttr(boardName(d))}"></section><div class="slot" id="under" data-slot></div></div>`;
}

function underHTML(d) {
  if (S.wizard) return wizardPanel(d);
  return V.arrange ? arrangePanel(d) : panel(d);
}

// --- Drawing -------------------------------------------------------------------------------------

// Where the focus is, in words that find the same place in what is drawn anew.
function focusKey(el) {
  if (!el || el === document.body) return "";
  if (el.id) return `#${CSS.escape(el.id)}`;
  const data = [...el.attributes].filter((a) => a.name.startsWith("data-") && a.name !== "data-style");
  return data.map((a) => `[${a.name}="${CSS.escape(a.value)}"]`).join("");
}

function paint(el, html) {
  if (!el || el.painted === html) return false;
  el.innerHTML = html;
  el.painted = html;
  applyDataStyles(el);
  return true;
}

let composing = false;
let shown = "";

// Draws what changed. typed is the field being typed in: the part it is in stays as it is.
function render(typed = null) {
  // Drawing a field again while an input method is putting a word together would end the word, and
  // a control being dragged has to stay under the pointer. Both draw everything once they end.
  if (!S.init || composing || V.drag) return;
  const d = currentBoard();
  if (V.page === "lights" && !(d && isSMC(d))) V.page = "controls";
  if (V.arrange && (!d || V.page !== "controls" || pickedOf(d) === null)) V.arrange = false;

  const had = document.activeElement;
  const key = focusKey(had);
  const caret = had && typeof had.selectionStart === "number" ? [had.selectionStart, had.selectionEnd] : null;
  const scrolled = new Map([...root.querySelectorAll("[data-keep]")].map((el) => [el.dataset.keep, el.scrollTop]));
  const skip = typed && typed.closest("[data-slot]");
  const draw = (el, html) => {
    if (el !== skip) return paint(el, html);
    el.painted = null;
    return false;
  };

  root.className = V.first ? "desk first-run" : `desk ${isWide() ? "wide" : "thin"}${S.wizard ? " calibrating" : ""}`;
  if (draw(head, V.first ? "" : header(d))) fit();
  draw(side, V.first ? "" : sidebar(d));
  const notice = noticeOf(d);
  draw(main, mainHTML(d, noticeHTML(notice)));
  if (at("under")) draw(at("under"), underHTML(d));
  drawPlate(d);
  draw(float, (V.card && d ? profileCard(d) : "") + dialogs());
  drawLook();
  placeCard();

  const page = `${V.page} ${d && !away() ? d.id : ""}`;
  if (page !== shown) main.scrollTop = 0;
  shown = page;
  for (const el of root.querySelectorAll("[data-keep]")) if (scrolled.get(el.dataset.keep)) el.scrollTop = scrolled.get(el.dataset.keep);
  const blocked = !!S.dialog && S.dialog.kind !== "adding";
  head.inert = main.inert = blocked;
  side.inert = blocked || !!S.wizard;

  if (key && document.activeElement !== had) {
    const next = root.querySelector(key);
    if (next) {
      next.focus({ preventScroll: true });
      if (caret && typeof next.selectionStart === "number") next.setSelectionRange(...caret);
    }
  }
  // So Enter goes on to the next step of a calibration, and finishes it.
  const next = S.wizard && document.activeElement === document.body && main.querySelector(".wizard .btn.accent");
  if (next) next.focus({ preventScroll: true });
  say(d, notice);
}

// Narrator hears a notice or a calibration step once, as it changes.
function say(d, notice) {
  let words = notice ? notice.text : "";
  if (S.wizard) {
    const w = wizardWords(d);
    words = `${w.title} ${w.warn || w.note}`;
  }
  if (at("live").textContent !== words) at("live").textContent = words;
}

function drawPlate(d) {
  const plate = at("plate");
  if (plate) paint(plate, stage(d, plate.clientWidth, plate.clientHeight));
}

function drawLook() {
  const look = at("look");
  if (!look) return;
  const wide = 1000;
  const tall = 460;
  paint(look, `<div class="shrink" data-style="width:${wide}px;height:${tall}px;transform:scale(${look.clientWidth / wide})">${stage(lookOf(S.dialog), wide, tall)}</div>`);
}

function placeCard() {
  const card = at("card");
  const by = side.querySelector(".carded");
  if (!card || !by) return;
  const r = by.getBoundingClientRect();
  card.style.left = `${r.right + 12}px`;
  card.style.top = `${Math.min(Math.max(r.top - 12, 76), innerHeight - card.offsetHeight - 12)}px`;
}

// --- Moving about --------------------------------------------------------------------------------

function closeCard() {
  V.card = false;
  V.cardNew = false;
}

function show(page, board = S.board) {
  closeCard();
  S.board = board;
  V.page = page;
  V.first = false;
  V.arrange = false;
  V.group = "";
  V.find = "";
  if (page === "settings") send({ type: "listPorts" });
}

function openBoard(id) {
  const page = V.page === "controls" || V.page === "settings" || (V.page === "lights" && isSMC(deviceById(id))) ? V.page : "controls";
  show(page, id);
}

function pick(d, k) {
  if (S.selected[d.id] !== k) {
    V.group = "";
    V.find = "";
  }
  S.selected[d.id] = k;
  render();
  // In a low window the panel is below the edge.
  const panelEl = at("under") && at("under").firstElementChild;
  if (panelEl && main.scrollHeight > main.clientHeight) panelEl.scrollIntoView({ block: "nearest" });
}

// Where the focus goes as a dialog or a card opens, and where it came from.
const FIRST = { add: "#add-name", apps: "#app-search", card: "#profile-name", "remove-board": ".dialog-actions [data-action=cancel-dialog]", "remove-profile": ".dialog-actions [data-action=cancel-dialog]" };
let cameFrom = "";

function open(kind) {
  cameFrom = focusKey(document.activeElement);
  render();
  const el = float.querySelector(FIRST[kind]);
  if (!el) return;
  el.focus();
  if (kind === "card") el.select();
}

function closeFloat() {
  S.dialog = null;
  closeCard();
  render();
  const el = cameFrom && root.querySelector(cameFrom);
  if (el) el.focus({ preventScroll: true });
}

function openAdd() {
  send({ type: "listPorts" });
  S.dialog = newBoard();
  open("add");
}

function turnBack(turn) {
  if (S.dialog || S.recording || S.wizard || V.page === "about") return;
  const step = turn();
  if (!step) return;
  const first = step.parts && step.parts[0];
  if (first && !first.id) show("general");
  else {
    const id = first ? first.id : step.board.id;
    const f = first ? first.f : "";
    const page = f === "lights" ? "lights" : f === "profiles" || f === "layout" || f === "profile" || !f ? "controls" : "settings";
    const d = currentBoard();
    if (away() || !d || d.id !== id || (V.page !== page && !(f === "lights" && V.page === "settings"))) show(page, deviceById(id) ? id : null);
  }
  render();
}

// --- Shortcuts being recorded --------------------------------------------------------------------

function applyRecorded(r, shortcut) {
  const d = deviceById(r.device);
  if (!d) return;
  const [kind, n] = r.field.split(":");
  if (kind === "next") d.nextProfile = shortcut;
  else if (kind === "previous") d.previousProfile = shortcut;
  else if (kind === "profile" && d.profiles[n]) d.profiles[n].shortcut = shortcut;
  else if (kind === "button") replaceKind(d, Number(n), shortcut ? `keys:${shortcut.mods}:${shortcut.vk}:${shortcut.key}` : "keys:");
  save();
}

const MODIFIER_KEYS = new Set(["Control", "Alt", "AltGraph", "Shift", "Meta", "OS"]);

function onRecordKeydown(e) {
  const r = S.recording;
  e.preventDefault();
  e.stopPropagation();
  if (e.key === "Escape") return stopRecording();
  // Holding Ctrl or Alt fires a keydown for the modifier itself; wait for the real key.
  if (MODIFIER_KEYS.has(e.key)) return;
  const isClear = (e.key === "Delete" || e.key === "Backspace") && !e.ctrlKey && !e.altKey && !e.shiftKey && !e.metaKey;
  // A hotkey needs a Ctrl or Alt chord; a key a button presses can be any key.
  if (!isClear && !e.ctrlKey && !e.altKey && !r.field.startsWith("button:")) return;
  const d = deviceById(r.device);
  if (!d) return;
  send({
    type: "key",
    field: r.field,
    vk: e.keyCode,
    key: e.key,
    ctrl: e.ctrlKey,
    alt: e.altKey,
    shift: e.shiftKey,
    meta: e.metaKey,
    draft: { profiles: d.profiles.map((p) => p.shortcut || null), next: d.nextProfile || null, previous: d.previousProfile || null },
  });
}

function startRecording(field, device) {
  if (S.recording) stopRecording();
  S.recording = { field, device };
  // Go releases the saved hotkeys meanwhile, or a chord already in use never reaches the page.
  send({ type: "record" });
  window.addEventListener("keydown", onRecordKeydown, true);
  window.addEventListener("blur", stopRecording);
  render();
}

function stopRecording() {
  if (!S.recording) return;
  window.removeEventListener("keydown", onRecordKeydown, true);
  window.removeEventListener("blur", stopRecording);
  S.recording = null;
  send({ type: "stopRecording" });
  render();
}

// --- Dragging on the drawing -----------------------------------------------------------------------

// { id, k, x, y, pointer } from the press on a control until it lets go.
let pressed = null;
let dragged = false;

const middle = (el) => {
  const r = el.getBoundingClientRect();
  return { x: r.left + r.width / 2, y: r.top + r.height / 2, r };
};

const ctl = (k) => at(`ctl-${k}`);

// The control of the same kind nearest the pointer.
function nearest(d, k, x, y) {
  const far = (i) => {
    const m = middle(ctl(i));
    return Math.hypot(m.x - x, m.y - y);
  };
  return likeControls(d, k).filter(ctl).reduce((best, i) => (far(i) < far(best) ? i : best), k);
}

// The place in the drawing under the pointer: before place i of row r, or a new row there.
function placeAt(d, x, y) {
  const rows = boardLayout(d).map((row) => row.map((k) => middle(ctl(k))));
  const top = (row) => Math.min(...row.map((m) => m.r.top));
  const bottom = (row) => Math.max(...row.map((m) => m.r.bottom));
  if (y < top(rows[0])) return { r: 0, i: 0, fresh: true };
  if (y > bottom(rows[rows.length - 1])) return { r: rows.length, i: 0, fresh: true };
  const far = (row) => Math.max(top(row) - y, y - bottom(row), 0);
  const r = rows.reduce((best, row, n) => (far(row) < far(rows[best]) ? n : best), 0);
  return { r, i: rows[r].filter((m) => m.x < x).length, fresh: false };
}

function onPointerDown(e) {
  dragged = false;
  const el = e.target.closest("#plate .ctl");
  const d = currentBoard();
  if (!el || e.button !== 0 || S.wizard || !d) return;
  const k = Number(el.dataset.control);
  if (V.arrange || !isButton(d, k)) pressed = { id: d.id, k, x: e.clientX, y: e.clientY, pointer: e.pointerId };
}

function onPointerMove(e) {
  if (!pressed || e.pointerId !== pressed.pointer) return;
  const d = currentBoard();
  if (!d || d.id !== pressed.id || !ctl(pressed.k)) return endDrag();
  if (!V.drag) {
    if (Math.hypot(e.clientX - pressed.x, e.clientY - pressed.y) < 4) return;
    main.setPointerCapture(pressed.pointer);
    startDrag(d, pressed.k);
  }
  const { k } = pressed;
  if (V.arrange) {
    Object.assign(V.drag, placeAt(d, e.clientX, e.clientY));
    placeBar(d);
  } else {
    const to = nearest(d, k, e.clientX, e.clientY);
    if (to !== V.drag.to) {
      const before = V.drag.to;
      V.drag.to = to;
      redrawControl(d, before);
      redrawControl(d, to);
      paint(at("under"), underHTML(d));
    }
  }
  const box = at("plate").getBoundingClientRect();
  const ghost = at("ghost");
  ghost.style.left = `${e.clientX - box.left - 14}px`;
  ghost.style.top = `${e.clientY - box.top - 26}px`;
}

function startDrag(d, k) {
  closeCard();
  const face = faceOf(d, k);
  V.drag = { from: k, to: k, src: face.src, isApp: face.isApp, name: jobsOf(d, k).length ? wordsOf(d, k).text : controlName(d, k) };
  const plate = at("plate");
  plate.painted = null;
  plate.insertAdjacentHTML("beforeend", `<div class="ghost" id="ghost">${picture(face.src, 24, face.isApp)}<span>${esc(V.drag.name)}</span></div>${V.arrange ? `<i class="place" id="place"></i>` : ""}`);
  redrawControl(d, k);
  if (!V.arrange) paint(at("under"), underHTML(d));
}

// A line where the control would go: between two of a row, or above or below them all.
function placeBar(d) {
  const { r, i, fresh } = V.drag;
  const box = at("plate").getBoundingClientRect();
  const layout = boardLayout(d);
  const bar = at("place");
  bar.classList.toggle("flat", fresh);
  if (fresh) {
    const row = layout[Math.min(r, layout.length - 1)].map((k) => ctl(k).getBoundingClientRect());
    const y = r ? Math.max(...row.map((m) => m.bottom)) + 4 : Math.min(...row.map((m) => m.top)) - 4;
    bar.style.cssText = `left:${row[0].left - box.left}px;top:${y - box.top}px;width:${row[row.length - 1].right - row[0].left}px`;
    return;
  }
  const row = layout[r].map((k) => ctl(k).getBoundingClientRect());
  const x = i ? row[i - 1].right + 5 : row[0].left - 5;
  bar.style.cssText = `left:${x - box.left}px;top:${row[0].top - box.top}px;height:${row[0].height}px`;
}

function endDrag(drop = false) {
  const { drag } = V;
  pressed = null;
  V.drag = null;
  if (!drag) return;
  dragged = true;
  const d = currentBoard();
  let k = drag.from;
  if (drop && d && V.arrange) placeControl(d, k, drag.r, drag.i, drag.fresh);
  else if (drop && d && drag.to !== k) {
    moveJobs(d, k, drag.to);
    k = drag.to;
  }
  if (drop && d) {
    save();
    S.selected[d.id] = k;
  }
  if (at("plate")) at("plate").painted = null;
  render();
}

// --- What the boards do ----------------------------------------------------------------------------

const drawn = (id) => {
  const d = currentBoard();
  return d && d.id === id && at("plate") ? d : null;
};

const litTimers = new Map();

function lightUp(id, k) {
  const key = `${id}:${k}`;
  const redraw = () => {
    const d = drawn(id);
    if (!d) return;
    redrawControl(d, k);
    at("plate").painted = null;
  };
  clearTimeout(litTimers.get(key));
  litTimers.set(
    key,
    setTimeout(() => {
      litTimers.delete(key);
      V.lit.delete(key);
      redraw();
    }, 1000)
  );
  if (V.lit.has(key)) return;
  V.lit.add(key);
  redraw();
}

// A control moved or pressed on the board is picked, so touching it is a way to find it.
function touched(id, k) {
  if (k < 0) return;
  lightUp(id, k);
  const d = drawn(id);
  const typing = document.activeElement && document.activeElement.matches("input[type=text]");
  if (!d || S.dialog || S.recording || S.wizard || V.drag || V.card || typing || pickedOf(d) === k) return;
  pick(d, k);
}

let resting = 0;
const moved = new Set();

function onValues(id, values) {
  const before = S.live[id] || [];
  S.live[id] = values;
  const d = drawn(id);
  if (!d) return;
  values.forEach((v, k) => {
    if (v === before[k]) return;
    redrawControl(d, k);
    moved.add(k);
  });
  at("plate").painted = null;
  const k = pickedOf(d);
  if (k !== null && at("lv")) at("lv").textContent = levelOf(d, k);
  // Narrator reads a level once it rests, not on every step of the way.
  clearTimeout(resting);
  resting = setTimeout(() => {
    const now = drawn(id);
    if (now) for (const m of moved) relabelControl(now, m);
    moved.clear();
  }, 500);
}

// --- Clicks ----------------------------------------------------------------------------------------

function calibrate(d) {
  closeCard();
  show("controls", d.id);
  S.wizard = { device: d.id, starting: true, control: -1, index: 0, total: 0, found: [] };
  send({ type: "calibrate", device: d.id });
}

// While boards are set up one after another, the next one's Add follows the last one's calibration.
function nextInSetup() {
  if (!S.setup) return;
  if (S.setup.done < S.setup.total) openAdd();
  else S.setup = null;
}

// The app picked in the dialog goes to the control it was opened for. A knob's comes back from Go
// as appPicked, with its name and icon.
function chooseApp(app) {
  const dlg = S.dialog;
  const d = deviceById(dlg.id);
  if (!app || !d) return;
  if (dlg.mode === "volume") send({ type: "appChosen", knob: dlg.knob, exe: app.exe });
  else setButtonApp(d, dlg.button, dlg.mode, dlg.mode === "open" ? app.open : app.exe, app.name, app.icon || S.appIcons[app.id]);
  closeFloat();
}

function setButtonApp(d, key, mode, value, name, pic) {
  S.appNames[value] = name;
  if (pic) S.appPics[value] = pic;
  replaceKind(d, key, `${mode}:${value}`);
  save();
}

// The board an app is being picked for, once it is picked, which closes the dialog.
function pickedAppBoard() {
  const dlg = S.dialog;
  if (!dlg || dlg.kind !== "apps") return currentBoard();
  closeFloat();
  return deviceById(dlg.id);
}

function onPick(d, value) {
  const k = pickedOf(d);
  // Choosing keeps the group open, also when it was only open because of what was chosen.
  V.group = shownGroup(d, k);
  if (!isButton(d, k)) {
    const entry = S.init.catalog.find((c) => jobKey(c.job) === value);
    const on = jobsOf(d, k).some((j) => jobKey(j) === value);
    toggleJob(d, k, entry.job, !on);
    save();
    return render();
  }
  const key = buttonKey(d, k);
  const on = actionsOf(d, key).some((a) => actionKind(a) === value);
  toggleAction(d, key, value, !on);
  save();
  if (S.dialog) return open("apps");
  render();
  if (on) return;
  if (value === "keys:") startRecording(`button:${key}`, d.id);
  if (value === "url:" && at(`url-${key}`)) at(`url-${key}`).focus();
}

const TOGGLES = {
  enabled: (on, d) => (d.enabled = on),
  installUpdates: (on) => (S.draft.installUpdates = on),
  showIcon: (on) => (S.draft.hideTrayIcon = !on),
  showProfileList: (on) => (S.draft.showProfileList = on),
  login: (on) => send({ type: "setLogin", on: (S.init.login = on) }),
  changeLog: (on) => send({ type: "setChangeLog", on: (S.init.changeLog = on) }),
  usageData: (on) => send({ type: "setUsageData", on: (S.init.usageData = on) }),
  checkBetas: (on) => send({ type: "setCheckBetas", on: (S.init.checkBetas = on) }),
};

function newProfile(d, profile) {
  d.profiles.push(profile);
  d.profile = d.profiles.length - 1;
  save();
}

// What each data-action does, with the board open now and the element clicked.
const ACTIONS = {
  side() {
    V.wide = !V.wide;
    localStorage.setItem("side", V.wide ? "wide" : "thin");
  },
  board: (d, el) => openBoard(el.dataset.board),
  page: (d, el) => show(el.dataset.page),
  "add-board": () => openAdd(),
  undo: () => turnBack(undo),
  redo: () => turnBack(redo),
  arrange(d) {
    V.arrange = !V.arrange;
    if (!V.arrange) return;
    if (pickedOf(d) === null) S.selected[d.id] = boardLayout(d)[0][0];
    closeCard();
    render();
    ctl(pickedOf(d)).focus({ preventScroll: true });
  },
  profile(d, el) {
    const i = Number(el.dataset.profile);
    if (i === d.profile && !away()) {
      if (!isWide() && !V.card) return ACTIONS["edit-profile"](d);
      return closeCard();
    }
    closeCard();
    if (away()) show("controls");
    d.profile = i;
    save("", false);
  },
  "edit-profile"() {
    if (V.card) return closeCard();
    V.card = true;
    open("card");
  },
  "add-profile"(d) {
    const names = d.profiles.map((_, i) => profileLabel(d, i));
    if (away()) show("controls");
    newProfile(d, { name: freeName(names, t("profile_n", { n: String(d.profiles.length + 1) })), jobs: d.controls.map(() => []), buttons: {} });
    V.card = true;
    V.cardNew = true;
    open("card");
  },
  "remove-profile"(d) {
    closeCard();
    S.dialog = { kind: "remove-profile", id: d.id };
    open("remove-profile");
  },
  "import-profile": (d) => send({ type: "importProfile", device: d.id }),
  "export-profile": (d) => send({ type: "exportProfile", device: d.id, profile: activeProfile(d) }),
  reconnect: (d) => send({ type: "reconnect", device: d.id }),
  "calibrate-board": calibrate,
  "use-board"(d) {
    d.enabled = true;
    save();
  },
  "close-notice"() {
    S.note = null;
  },
  "select-control": (d, el) => pick(d, Number(el.dataset.control)),
  "clear-control"(d) {
    const k = pickedOf(d);
    if (isButton(d, k)) setActions(d, buttonKey(d, k), []);
    else jobsOf(d, k).length = 0;
    save();
  },
  "remove-pick"(d, el) {
    const k = pickedOf(d);
    const n = Number(el.dataset.n);
    if (isButton(d, k)) setActions(d, buttonKey(d, k), actionsOf(d, buttonKey(d, k)).filter((_, i) => i !== n));
    else jobsOf(d, k).splice(n, 1);
    save();
  },
  pick: (d, el) => onPick(d, el.dataset.pick),
  group(d, el) {
    V.group = el.dataset.group;
    V.find = "";
  },
  "pick-control-app"(d) {
    openApps(d, { knob: pickedOf(d), mode: "volume" });
    open("apps");
  },
  "pick-button-app"(d, el) {
    openApps(d, { button: Number(el.dataset.key), mode: el.dataset.mode });
    open("apps");
  },
  "choose-app": (d, el) => chooseApp(appById(el.dataset.app)),
  // An app that isn't in the list, by its file.
  "browse-app": () => send({ type: "pickApp", knob: S.dialog.knob, button: S.dialog.button, mode: S.dialog.mode }),
  record(d, el) {
    const { field, device } = el.dataset;
    if (S.recording && S.recording.field === field && S.recording.device === device) stopRecording();
    else startRecording(field, device);
  },
  "remove-shortcut": (d, el) => applyRecorded(el.dataset, null),
  "move-control"(d, el) {
    moveControl(d, pickedOf(d), el.dataset.dir);
    save();
  },
  lights(d, el, keyed) {
    d.lights = el.dataset.pattern === "off" ? "" : el.dataset.pattern;
    // Walking the patterns with the arrow keys is one step, however many it passes.
    save(keyed ? "lights" : "");
  },
  "refresh-ports": () => send({ type: "listPorts" }),
  "remove-board"(d) {
    S.dialog = { kind: "remove-board", id: d.id };
    open("remove-board");
  },
  toggle(d, el) {
    TOGGLES[el.dataset.name](el.getAttribute("aria-checked") !== "true", d);
    save();
  },
  "open-change-folder": () => send({ type: "openChangeFolder" }),
  "open-url": (d, el) => send({ type: "openUrl", url: el.dataset.url }),
  "check-updates": () => send({ type: "checkUpdates" }),
  "install-update": () => send({ type: "installUpdate" }),
  "set-language": (d, el) => send({ type: "setLanguage", code: el.dataset.code }),
  "first-continue"() {
    if (devices().length) show("controls");
    else V.page = "count";
  },
  "setup-count"(d, el) {
    S.setup = { total: Number(el.dataset.count), done: 0 };
    openAdd();
  },
  "wizard-op": (d, el) => send({ type: "wizard", op: el.dataset.op }),
  "add-type"(d, el) {
    S.dialog.type = el.dataset.type;
    S.dialog.port = "";
  },
  "step-count"(d, el) {
    const { kind, by } = el.dataset;
    S.dialog[kind] = Math.max(0, Math.min(64, S.dialog[kind] + Number(by)));
  },
  "add-confirm"() {
    const a = S.dialog;
    if (!addReady(a)) return;
    S.dialog = { kind: "adding", counted: a.type !== "smc" };
    send({ type: "addDevice", name: a.name.trim(), deviceType: a.type, port: a.port, baudRate: a.baud, knobs: a.knobs, faders: a.faders, buttons: a.buttons });
  },
  "cancel-dialog"() {
    if (S.dialog.kind === "add") S.setup = null;
    closeFloat();
  },
  "confirm-dialog"() {
    const d = deviceById(S.dialog.id);
    const { kind } = S.dialog;
    closeFloat();
    if (kind === "remove-board") {
      removeBoard(d.id);
      return show("controls", null);
    }
    d.profiles.splice(d.profile, 1);
    d.profile = clampIndex(d.profile, d.profiles.length);
    save();
  },
};

function onClick(e) {
  // The click that ends a drag, when one comes, isn't one on what is under it. Enter's has no detail.
  const ends = dragged && e.detail > 0;
  dragged = false;
  if (ends) return;
  const el = e.target.closest("[data-action]");
  if (S.recording && !(el && el.dataset.field === S.recording.field && el.dataset.device === S.recording.device)) stopRecording();
  if (V.card && !e.target.closest("#card, .carded")) {
    closeCard();
    render();
  }
  if (!el || el.disabled) return;
  e.preventDefault();
  ACTIONS[el.dataset.action](currentBoard(), el, e.detail === 0);
  render();
}

// --- Fields ----------------------------------------------------------------------------------------

const COUNTS = ["add-knobs", "add-faders", "add-buttons"];

function onInput(e) {
  const el = e.target;
  const d = currentBoard();
  if (el.id === "app-search") return onAppSearch(el.value);
  if (el.id === "pick-search") {
    V.find = el.value;
    // Only what was found is drawn again, so the box keeps its caret.
    const fresh = document.createElement("div");
    fresh.innerHTML = panel(d);
    at("found").innerHTML = fresh.querySelector("#found").innerHTML;
    applyDataStyles(at("found"));
    at("under").querySelector(".tabs").replaceWith(fresh.querySelector(".tabs"));
    at("under").painted = null;
    return;
  }
  if (S.dialog && S.dialog.kind === "add") {
    if (el.id === "add-name") S.dialog.name = el.value;
    if (COUNTS.includes(el.id)) S.dialog[el.id.slice(4)] = Math.max(0, Math.min(64, parseInt(el.value, 10) || 0));
    float.querySelector("[data-action=add-confirm]").disabled = !addReady(S.dialog);
    drawLook();
    float.painted = null;
    return;
  }
  if (el.id === "board-name") d.name = el.value;
  else if (el.id === "profile-name") activeProfile(d).name = el.value;
  else if (el.dataset.buttonUrl) replaceKind(d, Number(el.dataset.buttonUrl), `url:${el.value.trim()}`);
  else return;
  save(el.id);
  render(el);
}

function onChange(e) {
  const el = e.target;
  const d = currentBoard();
  const set = {
    "more-boards": () => openBoard(el.value),
    "board-port": () => (d.port = el.value),
    "board-baud": () => (d.baudRate = Number(el.value)),
    "board-speed": () => (d.speed = el.value),
    "board-fader-curve": () => (d.faderCurve = el.value),
    "board-knob-curve": () => (d.knobCurve = el.value),
    "update-every": () => (S.draft.updateEvery = Number(el.value)),
    "language-select": () => send({ type: "setLanguage", code: el.value }),
    "add-port": () => (S.dialog.port = el.value),
    "add-baud": () => (S.dialog.baud = Number(el.value)),
  }[el.id];
  if (set) set();
  else if (!COUNTS.includes(el.id)) return;
  save();
  render();
}

// Leaving a field ends its step, and a board can't be left without a name.
function onFocusOut(e) {
  seal();
  if (e.target.id !== "board-name") return;
  const d = currentBoard();
  if (d && !d.name.trim()) {
    d.name = deviceById(d.id, S.sent).name;
    render();
  }
}

// --- Keys ------------------------------------------------------------------------------------------

const ARROWS = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] };

// The arrow keys walk the drawing as it looks, move a control while the drawing is arranged, and
// with Shift move what a knob or fader does to the next one.
function onControlKey(e, el) {
  const dir = ARROWS[e.key];
  if (!dir || e.ctrlKey || e.altKey || S.wizard) return false;
  const d = currentBoard();
  const k = Number(el.dataset.control);
  const go = (to) => {
    pick(d, to);
    ctl(to).focus({ preventScroll: true });
  };
  if (V.arrange) {
    S.selected[d.id] = k;
    moveControl(d, k, { ArrowLeft: "left", ArrowRight: "right", ArrowUp: "up", ArrowDown: "down" }[e.key]);
    save();
    go(k);
    return true;
  }
  if (e.shiftKey) {
    if (isButton(d, k)) return false;
    const all = likeControls(d, k);
    const to = all[all.indexOf(k) + (dir[0] + dir[1])];
    if (to === undefined) return true;
    moveJobs(d, k, to);
    save();
    go(to);
    return true;
  }
  const from = middle(el);
  let best = null;
  let least = Infinity;
  for (const other of at("plate").querySelectorAll(".ctl")) {
    const m = middle(other);
    const along = (m.x - from.x) * dir[0] + (m.y - from.y) * dir[1];
    if (other === el || along < 4) continue;
    const across = Math.abs((m.x - from.x) * dir[1]) + Math.abs((m.y - from.y) * dir[0]);
    if (along + across * 3 < least) [best, least] = [other, along + across * 3];
  }
  if (best) best.focus();
  return true;
}

// In a set of tabs or choices the arrow keys go to the next one and pick it.
function onSetKey(e, el) {
  const set = el.closest("[role=tablist], [role=radiogroup]");
  const step = { ArrowLeft: -1, ArrowUp: -1, ArrowRight: 1, ArrowDown: 1, Home: -Infinity, End: Infinity }[e.key];
  if (!set || !step || !el.matches("[role=tab], [role=radio]")) return false;
  const all = [...set.querySelectorAll("[role=tab], [role=radio]")].filter((b) => !b.hidden);
  const next = all[Math.max(0, Math.min(all.length - 1, all.indexOf(el) + step))];
  next.focus();
  if (next !== el) next.click();
  return true;
}

function onEscape() {
  if (V.drag) return endDrag();
  if (S.dialog) return ACTIONS["cancel-dialog"]();
  if (V.card) return closeFloat();
  if (V.find) {
    V.find = "";
    if (at("pick-search")) at("pick-search").value = "";
  } else V.arrange = false;
  render();
}

function onKeydown(e) {
  // Enter and the arrows belong to the input method while it is composing a word.
  if (e.isComposing || !S.init) return;
  const el = e.target;
  const searching = el.id === "pick-search" || el.id === "app-search";
  let mine = true;
  // By the key's place in the layout, as Windows does: on a Russian keyboard it prints another letter.
  if (e.ctrlKey && !e.altKey && (e.keyCode === 90 || e.keyCode === 89) && !searching && !S.dialog) turnBack(e.keyCode === 89 || e.shiftKey ? redo : undo);
  else if (e.key === "Escape") onEscape();
  else if (S.dialog && S.dialog.kind === "apps" && el.id === "app-search") {
    if (e.key === "Enter") chooseApp(appById(S.dialog.active));
    else mine = onAppsKey(e.key);
  } else if (e.key === "Enter" && el.matches("input[type=text]")) {
    if (S.dialog && S.dialog.kind === "add") ACTIONS["add-confirm"]();
    else if (V.card) closeFloat();
    else if (!searching) el.blur();
    render();
  } else if (el.matches(".ctl")) mine = onControlKey(e, el);
  else mine = onSetKey(e, el);
  if (mine) e.preventDefault();
}

// --- Messages from Go --------------------------------------------------------------------------------

function onImported(msg) {
  const d = deviceById(msg.device);
  if (d && msg.profile) {
    const names = d.profiles.map((_, i) => profileLabel(d, i));
    // A new profile the import was asked from is only there to hold it.
    const holder = V.cardNew && !activeProfile(d).shortcut && !activeProfile(d).jobs.some((j) => j.length);
    if (holder) names.splice(d.profile, 1);
    const profile = { ...msg.profile, name: freeName(names, msg.profile.name) };
    closeCard();
    // One save, so one step takes back the profile and the settings.
    Object.assign(S.labels, msg.labels);
    Object.assign(d, msg.board);
    if (holder) {
      d.profiles[d.profile] = profile;
      save();
    } else newProfile(d, profile);
    show("controls", d.id);
  }
  // A file from another system leaves its apps and keys out, named "Button C: Open an app".
  const dropped = Object.entries(msg.dropped || {}).flatMap(([key, actions]) => {
    const k = d ? controlOfKey(d, Number(key)) : -1;
    return actions.map((a) => `${k >= 0 ? controlName(d, k) : key}: ${actionLabel(d, a)}`);
  });
  const skipped = [...(msg.skipped || []), ...dropped];
  S.note = skipped.length ? { text: t("import_skipped", { items: skipped.join(", ") }) } : null;
}

function onWizard(msg) {
  if (!msg.end) {
    if (!S.wizard) show("controls", msg.device);
    // Go names a control in every stage, but only these two are about one.
    S.wizard = { ...msg, control: !msg.done && (msg.stage === "find" || msg.stage === "press") ? msg.control : -1 };
    return;
  }
  S.wizard = null;
  if (msg.device && deviceById(msg.device)) S.board = msg.device;
  nextInSetup();
}

const MESSAGES = {
  init(msg) {
    S.init = msg;
    load(msg.settings || { devices: [] });
    S.labels = msg.labels || {};
    S.appNames = msg.appNames || {};
    S.appPics = msg.appPics || {};
    S.status = msg.status || {};
    S.live = msg.values || {};
    S.muted = msg.muted || {};
    S.saveFailed = !!msg.saveFailed;
    V.page = msg.page || "controls";
    V.first = V.page === "language";
    if (msg.wizard) onWizard(msg.wizard);
    send({ type: "listPorts" });
  },
  // Another language, and the names of what a control can do in it.
  strings(msg) {
    if (msg.catalog) S.init.catalog = msg.catalog;
    if (msg.labels) S.labels = msg.labels;
  },
  page(msg) {
    if (msg.page && !S.wizard && !S.dialog) show(msg.page);
  },
  login: (msg) => (S.init.login = !!msg.on),
  changeLog: (msg) => (S.init.changeLog = !!msg.on),
  checkBetas: (msg) => (S.init.checkBetas = !!msg.on),
  // An update is being looked for or installed, or no longer is, and the version found.
  updateBusy(msg) {
    S.init.updateBusy = !!msg.busy;
    S.init.update = msg.available || "";
  },
  updateEvery: (msg) => fromGo("", { updateEvery: msg.updateEvery }),
  saveState: (msg) => (S.saveFailed = !!msg.failed),
  deviceSaved(msg) {
    if (!deviceById(msg.device.id)) added(msg.device);
    else fromGo(msg.device.id, Object.fromEntries((msg.fields || []).map((f) => [f, msg.device[f]])));
  },
  added(msg) {
    const counted = S.dialog && S.dialog.kind === "adding" && S.dialog.counted;
    S.dialog = null;
    if (S.setup) S.setup.done++;
    show("controls", msg.device);
    if (counted) calibrate(deviceById(msg.device));
    else nextInSetup();
  },
  deviceRemoved(msg) {
    forget(msg.device);
    if (S.dialog && S.dialog.id === msg.device) S.dialog = null;
    if (S.wizard && S.wizard.device === msg.device) S.wizard = null;
  },
  profileImported: onImported,
  exportFailed: () => (S.note = { kind: "warn", text: t("profile.export_failed") }),
  importFailed: () => (S.note = { kind: "warn", text: t("import_failed") }),
  status: (msg) => (S.status[msg.device] = { connected: !!msg.connected, busy: !!msg.busy, port: msg.port || "" }),
  muted: (msg) => (S.muted[msg.device] = msg.controls || []),
  // A shortcut, the tray or a button switched a board's profile, or its lights.
  profile: (msg) => fromGo(msg.device, { profile: msg.profile }),
  lights: (msg) => fromGo(msg.device, { lights: msg.pattern }),
  wizard: onWizard,
  ports(msg) {
    S.ports = msg.ports || [];
    S.midiInputs = msg.midi || [];
  },
  appNames(msg) {
    Object.assign(S.appNames, msg.names);
    Object.assign(S.appPics, msg.icons);
  },
  buttonAppPicked(msg) {
    const d = pickedAppBoard();
    if (d) setButtonApp(d, msg.button, msg.mode, msg.mode === "open" ? msg.path : msg.exe, msg.name, msg.icon);
  },
  appPicked(msg) {
    const d = pickedAppBoard();
    if (!d) return;
    const { job } = msg.entry;
    if (!S.init.catalog.some((c) => jobKey(c.job) === jobKey(job))) S.init.catalog.push(msg.entry);
    toggleJob(d, msg.knob, job, true);
    V.group = "section.apps";
    save();
  },
  recorded(msg) {
    if (msg.shortcut) S.labels[JSON.stringify({ vk: msg.shortcut.vk, mods: msg.shortcut.mods, key: msg.shortcut.key })] = msg.label;
    if (S.recording) applyRecorded(S.recording, msg.shortcut);
    stopRecording();
  },
  rejected(msg) {
    if (S.recording) S.recording.rejected = msg.reason || "invalid";
  },
};

// These draw only what they change.
const QUIET = {
  values: (msg) => onValues(msg.device, msg.values || []),
  moved: (msg) => touched(msg.device, msg.control),
  pressed(msg) {
    const d = deviceById(msg.device);
    if (d) touched(d.id, controlOfKey(d, msg.key));
  },
  apps: onApps,
  appIcons: (msg) => onAppIcons(msg.icons || {}),
};

function onMessage(msg) {
  if (QUIET[msg.type]) return QUIET[msg.type](msg);
  if (!MESSAGES[msg.type] && msg.type !== "theme") return;
  if (MESSAGES[msg.type]) MESSAGES[msg.type](msg);
  render();
}

root.addEventListener("click", onClick);
root.addEventListener("input", onInput);
root.addEventListener("change", onChange);
root.addEventListener("focusout", onFocusOut);
root.addEventListener("pointerdown", onPointerDown);
root.addEventListener("pointermove", onPointerMove);
root.addEventListener("pointerup", () => endDrag(true));
root.addEventListener("pointercancel", () => endDrag());
root.addEventListener("compositionstart", () => (composing = true));
root.addEventListener("compositionend", () => {
  composing = false;
  render();
});
window.addEventListener("keydown", onKeydown);
window.addEventListener("resize", () => {
  head.painted = null;
  render();
});

connect("root", onMessage);
