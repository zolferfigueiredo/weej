// The panel under the board: what the picked control does on the left, what it could do on the
// right.
import { t } from "./bridge.js";
import { icon, picture } from "./icons.js";
import { btn, iconBtn, keysSet, stop } from "./kit.js";
import { BUTTON_GROUPS, FKEYS, PARAM_KINDS, actionIcon, actionKind, actionLabel, entryOf, hasJob, jobIcon, jobKey, keysShortcut } from "./pickers.js";
import { appOf, levelText, textWidth } from "./stage.js";
import { S, V, actionsOf, buttonKey, controlName, esc, escAttr, isButton, isSMC, jobsOf, pickedOf, plain, profileLabel, wordsIn } from "./state.js";

// The groups a control chooses from, each { id, title, items } with items of { id, title, note, src, on }.
function groupsFor(d, k) {
  if (isButton(d, k)) {
    const kinds = new Set(actionsOf(d, buttonKey(d, k)).map(actionKind));
    const item = ([value, title]) => ({ id: value, title, src: actionIcon(value), on: kinds.has(value) });
    const groups = BUTTON_GROUPS.map(([id, items]) => {
      const list = items.map(([value, key]) => [value, t(key)]);
      if (id === "action.group.weej") list.splice(2, 0, ...d.profiles.map((_, i) => [`profile:${i}`, t("action.go_profile", { name: profileLabel(d, i) })]));
      return { id, title: t(id), items: list.map(item) };
    });
    const pots = d.controls.map((_, i) => i).filter((i) => !isButton(d, i));
    return [
      ...groups,
      { id: "action.group.fkeys", title: t("action.group.fkeys"), items: FKEYS.map(item) },
      { id: "group.mute", title: t("group.mute"), items: pots.map((i) => item([`mute:${i}`, t("action.mute", { name: controlName(d, i) })])) },
    ].filter((g) => g.items.length);
  }
  const jobs = jobsOf(d, k);
  const of = (...sections) =>
    S.init.catalog
      .filter((c) => sections.includes(c.section))
      .map((c) => ({ id: jobKey(c.job), title: c.title, note: c.job.kind === "nightLight" ? t("experimental") : "", ...jobIcon(c), on: hasJob(jobs, c.job) }));
  return [
    { id: "section.volume", title: t("section.volume"), items: of("volume") },
    { id: "section.apps", title: t("section.apps"), items: [...of("apps"), { id: "other", title: t("other"), more: true }] },
    { id: "group.screens", title: t("group.screens"), items: of("brightness", "contrast", "nightLight", "zoom") },
    { id: "section.keyboard", title: t("section.keyboard"), items: of("keyboard") },
  ].filter((g) => g.items.length);
}

// The group shown: the one picked, else the one that holds what the control does.
const shownOf = (groups) => groups.find((g) => g.id === V.group) || groups.find((g) => g.items.some((i) => i.on)) || groups[0];
export const shownGroup = (d, k) => shownOf(groupsFor(d, k)).id;

function tile(i) {
  const does = i.more ? `data-action="pick-control-app"` : `data-action="pick" data-pick="${escAttr(i.id)}" aria-pressed="${!!i.on}"`;
  return `<button type="button" class="tile${i.on ? " on" : ""}" ${does} title="${escAttr(i.title)}"><span class="tile-icon">${i.more ? icon("other", 20) : picture(i.src, 20, i.isApp)}${i.on ? `<i class="tick-badge">${icon("check", 12)}</i>` : ""}</span><span class="tile-words"><span>${esc(i.title)}</span>${i.note ? `<small>${esc(i.note)}</small>` : ""}</span></button>`;
}

// What sets the part of an action after its ":": an address box, keys to record or an app.
function setting(d, key, action) {
  const kind = actionKind(action);
  const value = action.slice(kind.length);
  if (kind === "url:") return `<input class="input" id="url-${key}" type="text" data-button-url="${key}" value="${escAttr(value)}" placeholder="https://" aria-label="${escAttr(t("action.open_url"))}" spellcheck="false" autocomplete="off" />`;
  if (kind === "keys:") return keysSet(`button:${key}`, keysShortcut(value), d.id);
  const app = appOf(value);
  return btn(app ? app.name : t("choose"), { action: "pick-button-app", key, mode: kind.slice(0, -1) });
}

// One thing the control does.
function doing({ src, isApp, title, set = "" }, n) {
  return `<li class="job"><span class="job-icon">${picture(src, 20, isApp)}</span><span class="job-words"><span>${esc(title)}</span></span>${iconBtn("cross", `${t("remove")}: ${title}`, { px: 14, cls: "small", action: "remove-pick", n })}${set ? `<div class="job-set">${set}</div>` : ""}</li>`;
}

function left(d, k) {
  const button = isButton(d, k);
  const key = buttonKey(d, k);
  const list = button
    ? actionsOf(d, key).map((a) => {
        const kind = actionKind(a);
        const app = kind === "open:" || kind === "close:" ? appOf(a.slice(kind.length)) : null;
        const own = !!app && !!app.icon;
        return { src: own ? app.icon : actionIcon(a), isApp: own, title: actionLabel(d, a), set: PARAM_KINDS.includes(kind) ? setting(d, key, a) : "" };
      })
    : jobsOf(d, k).map((j) => {
        const e = entryOf(j);
        return { ...jobIcon(e), title: e ? e.title : j.exe || j.kind };
      });
  const muted = !button && (S.muted[d.id] || []).includes(k);
  let hint = "";
  if (!list.length) hint = t(button ? "panel.no_action" : "panel.no_job");
  else if (muted) hint = t("panel.muted");
  else if (list.length > 1) hint = t(button ? "panel.actions" : "panel.jobs");
  return `<div class="does" data-keep="does-${k}"><header><h2>${esc(controlName(d, k))}</h2><span class="lv${muted ? " muted-text" : ""}" id="lv">${esc(levelOf(d, k))}</span>${btn(t("clear"), { cls: "subtle", off: !list.length, action: "clear-control" })}</header>${list.length ? `<ul class="jobs">${list.map(doing).join("")}</ul>` : ""}${hint ? `<p class="hint">${esc(hint)}</p>` : ""}</div>`;
}

// The level beside the control's name, which follows it as it turns.
export const levelOf = (d, k) => (isButton(d, k) ? "" : levelText(d, k) || t("not_read"));

function right(d, k) {
  const groups = groupsFor(d, k);
  const typed = wordsIn(plain(V.find));
  const open = shownOf(groups);
  const items = typed.length ? groups.flatMap((g) => g.items.filter((i) => !i.more && typed.every((w) => plain(`${g.title} ${i.title}`).includes(w)))) : open.items;
  const tab = stop(groups, (g) => g === open);
  const tabs = groups.map((g, n) => {
    const on = !typed.length && g === open;
    return `<button type="button" class="tab${on ? " inv" : ""}" role="tab" aria-selected="${on}" data-action="group" data-group="${g.id}"${tab(n)}><span>${esc(g.title)}</span>${g.items.some((i) => i.on) ? `<i class="has"></i>` : ""}</button>`;
  });
  const col = Math.min(Math.max(168, ...items.map((i) => Math.ceil(textWidth(i.title, 14, 400)) + 60)), 280);
  const found = items.length
    ? `<div class="tiles" role="group" aria-label="${escAttr(typed.length ? t("picks.search") : open.title)}" data-keep="tiles-${k}-${open.id}" data-style="--col:${col}px">${items.map(tile).join("")}</div>`
    : `<p class="none">${esc(t("picks.none"))}</p>`;
  return `<div class="picks"><header><div class="tabs" role="tablist">${tabs.join("")}</div><label class="search">${icon("search")}<input id="pick-search" type="text" value="${escAttr(V.find)}" placeholder="${escAttr(t("picks.search"))}" aria-label="${escAttr(t("picks.search"))}" spellcheck="false" autocomplete="off" /></label></header><div class="slot" id="found">${found}</div></div>`;
}

const guide = (lead, words, more = "") => `<section class="panel guide"><span class="guide-icon">${lead}</span><div>${words}</div>${more}</section>`;

export function panel(d) {
  if (V.drag) return guide(picture(V.drag.src, 32, V.drag.isApp), `<h2>${esc(t("drag.title", { name: controlName(d, V.drag.to) }))}</h2><p>${esc(t("drag.note"))}</p>`);
  if (!isSMC(d) && !d.controls.length) return guide(icon("knob", 32), `<h2>${esc(t("board.empty"))}</h2>`);
  const k = pickedOf(d);
  if (k === null) return guide(icon("knob", 32), `<h2 class="plain">${esc(t(isSMC(d) ? "smc.hint" : "board.hint"))}</h2>`);
  // A MIDI button is kept by the id it sends, which only calibration finds.
  if (d.type === "midi" && isButton(d, k) && d.controls[k].input < 0)
    return `<section class="panel guide"><span class="guide-icon warn-text">${icon("warn", 32)}</span><div><h2>${esc(controlName(d, k))}</h2><p>${esc(t("needs_calibration"))}</p></div>${btn(t("calibrate"), { action: "calibrate-board" })}</section>`;
  return `<section class="panel" aria-label="${escAttr(controlName(d, k))}">${left(d, k)}<div class="split"></div>${right(d, k)}</section>`;
}
