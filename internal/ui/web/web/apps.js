// Choosing an app by name, for a button to open or close or for a knob's volume. Go sends the
// apps ("apps"), then their icons as it reads them ("appIcons").
import { send, t } from "./bridge.js";
import { S, esc, escAttr } from "./state.js";

// target is what the app is for: { button, mode: "open" | "close" } or { knob, mode: "volume" }.
export function openApps(d, target) {
  S.dialog = { kind: "apps", id: d.id, query: "", active: "", ...target };
  send({ type: "openApps" });
}

const byName = (a, b) => a.name.localeCompare(b.name);

// Closing an app and setting its volume go by its exe, so an app whose exe isn't known is only
// there to open.
function usable(apps, mode) {
  return apps.list.filter((a) => mode === "open" || a.exe);
}

// The list before anything is typed: the apps playing a sound, then the open ones, then the rest.
export function appSections(apps, mode) {
  const rank = (a) => (apps.playing.includes(a.exe) ? 0 : apps.open.includes(a.exe) ? 1 : 2);
  const all = usable(apps, mode).sort((a, b) => rank(a) - rank(b) || byName(a, b));
  return { use: all.filter((a) => rank(a) < 2), rest: all.filter((a) => rank(a) === 2) };
}

// Lower case, with no accents or signs such as ®.
function plain(s) {
  return s.normalize("NFD").replace(/[\p{M}®™©]/gu, "").toLowerCase();
}

function wordsOf(s) {
  return s.match(/[\p{L}\p{N}]+/gu) || [];
}

// How well an app matches what was typed, 0 the best, or -1 when it doesn't.
function matchRank(app, typed, typedWords) {
  const name = plain(app.name);
  const words = wordsOf(name);
  const joined = typedWords.join("");
  if (name.startsWith(typed)) return 0;
  if (typedWords.every((q) => words.some((w) => w.startsWith(q)))) return 1;
  if (words.map((w) => (/^\p{N}/u.test(w) ? w : w[0])).join("").startsWith(joined)) return 2;
  if (words.join("").includes(joined)) return 3;
  return (app.exe || "").replace(/\.exe$/, "").includes(typed) ? 4 : -1;
}

// The apps matching what was typed, the best first and, among equals, those in use first.
export function searchApps(list, query, inUse) {
  const typed = plain(query).trim();
  const typedWords = wordsOf(typed);
  if (!typedWords.length) return list;
  return list
    .map((app) => ({ app, rank: matchRank(app, typed, typedWords), used: inUse.has(app.exe) ? 0 : 1 }))
    .filter((m) => m.rank >= 0)
    .sort((a, b) => a.rank - b.rank || a.used - b.used || byName(a.app, b.app))
    .map((m) => m.app);
}

// What the list shows now, as groups of a heading and its apps.
function groups(dlg) {
  if (!wordsOf(dlg.query).length) {
    const { use, rest } = appSections(S.apps, dlg.mode);
    return [
      [t("apps.running"), use],
      [t("apps.all"), rest],
    ].filter(([, apps]) => apps.length);
  }
  const found = searchApps(usable(S.apps, dlg.mode), dlg.query, new Set([...S.apps.open, ...S.apps.playing]));
  return found.length ? [["", found]] : [];
}

function row(app, n, active) {
  const icon = app.icon || S.appIcons[app.id] || "";
  return `<div class="app-row${active ? " on" : ""}" id="app-${n}" role="option" aria-selected="${active}" data-action="choose-app" data-app="${escAttr(app.id)}"><span class="app-icon">${icon ? `<img src="${escAttr(icon)}" alt="" />` : ""}</span><span class="pick-title">${esc(app.name)}</span></div>`;
}

function listHTML(dlg) {
  if (!S.apps) return `<div class="app-note">${esc(t("apps.loading"))}</div>`;
  const shown = groups(dlg);
  if (!shown.length) {
    const more = dlg.mode === "volume" ? `<br />${esc(t("apps.none_volume"))}` : "";
    return `<div class="app-note">${esc(t("apps.none"))}${more}</div>`;
  }
  let n = 0;
  return shown.map(([title, apps]) => (title ? `<div class="pick-head">${esc(title)}</div>` : "") + apps.map((a) => row(a, n++, a.id === dlg.active)).join("")).join("");
}

export function appsDialog(dlg) {
  const title = t({ open: "action.open_app", close: "action.close_app" }[dlg.mode] || "apps.choose");
  return `
      <div class="dialog dialog-wide dialog-apps" role="dialog" aria-modal="true" aria-label="${escAttr(title)}">
        <div class="dialog-title">${esc(title)}</div>
        <input class="input" id="app-search" type="text" role="combobox" aria-expanded="true" aria-controls="app-list" aria-label="${escAttr(t("apps.search"))}" value="${escAttr(dlg.query)}" placeholder="${escAttr(t("apps.search"))}" autocomplete="off" spellcheck="false" />
        <div class="app-list" id="app-list" role="listbox" aria-label="${escAttr(title)}">${listHTML(dlg)}</div>
        <div class="dialog-actions">
          <button class="btn" type="button" data-action="browse-app">${esc(t("apps.browse"))}</button>
          <span class="spacer"></span>
          <button class="btn" type="button" data-action="cancel-dialog">${esc(t("cancel"))}</button>
        </div>
      </div>`;
}

const pickerOpen = () => S.dialog && S.dialog.kind === "apps";

// Draws the list again in place, so the search box keeps its caret.
function redraw() {
  const el = document.getElementById("app-list");
  if (!pickerOpen() || !el) return;
  el.innerHTML = listHTML(S.dialog);
  const on = el.querySelector(".app-row.on");
  document.getElementById("app-search").setAttribute("aria-activedescendant", on ? on.id : "");
}

export function onAppSearch(query) {
  const dlg = S.dialog;
  dlg.query = query;
  const [first] = S.apps ? groups(dlg) : [];
  // Enter takes the best match, but nothing is picked before anything is typed.
  dlg.active = first && !first[0] ? first[1][0].id : "";
  redraw();
  const el = document.getElementById("app-list");
  if (el) el.scrollTop = 0;
}

export function onApps(msg) {
  S.apps = { list: msg.apps || [], open: msg.open || [], playing: msg.playing || [] };
  if (!pickerOpen()) return;
  const el = document.getElementById("app-list");
  const top = el ? el.scrollTop : 0;
  if (S.dialog.query && !S.dialog.active) onAppSearch(S.dialog.query);
  else redraw();
  if (el) el.scrollTop = top;
}

export function onAppIcons(icons) {
  Object.assign(S.appIcons, icons);
  document.querySelectorAll("#app-list .app-row").forEach((el) => {
    const icon = icons[el.dataset.app];
    if (icon) el.querySelector(".app-icon").innerHTML = `<img src="${escAttr(icon)}" alt="" />`;
  });
}

export function appById(id) {
  return S.apps ? S.apps.list.find((a) => a.id === id) : null;
}

// The arrow keys walk the list while the search box keeps the focus. Returns whether it was one.
export function onAppsKey(key) {
  const step = { ArrowDown: 1, ArrowUp: -1, PageDown: 8, PageUp: -8 }[key];
  if (!step || !S.apps) return false;
  const all = groups(S.dialog).flatMap(([, apps]) => apps);
  if (!all.length) return true;
  const at = all.findIndex((a) => a.id === S.dialog.active);
  S.dialog.active = all[Math.max(0, Math.min(all.length - 1, at + step))].id;
  redraw();
  const el = document.querySelector("#app-list .app-row.on");
  if (el) el.scrollIntoView({ block: "nearest" });
  return true;
}
