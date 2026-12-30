// What a control does: a pot's jobs and a button's actions, ticked in place in the inspector or
// in the job menu's popup window, and the labels the drawings and lists show for them.
import { openApps } from "./apps.js";
import { send, t } from "./bridge.js";
import { sectionHead, shownSections } from "./sections.js";
import {
  S,
  actionsOf,
  buttonKey,
  controlName,
  esc,
  escAttr,
  isButton,
  isSMC,
  jobsOf,
  profileLabel,
  setActions,
  shortcutLabel,
} from "./state.js";

// A 1x1 transparent GIF, for a menu entry with no icon.
const TRANSPARENT_PIXEL = "data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7";

const SECTION_LABEL_KEY = {
  volume: "section.volume",
  brightness: "section.brightness",
  contrast: "section.contrast",
  nightLight: "section.night_light",
  keyboard: "section.keyboard",
  zoom: "section.zoom",
  apps: "section.apps",
};

export function jobKey(job) {
  if (job.kind === "brightness" || job.kind === "contrast") return job.kind + ":" + job.screen;
  if (job.kind === "app") return job.kind + ":" + job.exe;
  return job.kind;
}

export function hasJob(jobs, job) {
  const k = jobKey(job);
  return jobs.some((j) => jobKey(j) === k);
}

function jobEntryFor(job) {
  const k = jobKey(job);
  return S.init.catalog.find((c) => jobKey(c.job) === k) || null;
}

export function jobLines(jobs) {
  if (!jobs.length) return `<span class="job-line muted">${esc(t("job.empty"))}</span>`;
  return jobs
    .map((job) => {
      const entry = jobEntryFor(job);
      const title = entry ? entry.title : job.exe || job.kind;
      const icon = entry && entry.icon ? `<img src="${entry.icon}" alt="" />` : "";
      return `<span class="job-line">${icon}<span>${esc(title)}</span></span>`;
    })
    .join("");
}

function sectionsFromCatalog() {
  const bySection = new Map();
  for (const entry of S.init.catalog) {
    if (!bySection.has(entry.section)) bySection.set(entry.section, []);
    bySection.get(entry.section).push(entry);
  }
  return bySection;
}

// A button's functions are core.ButtonAction strings. The ones ending in ":" take a setting after
// it, which the button asks for under its tick.
const BUTTON_GROUPS = [
  [
    "action.group.media",
    [
      ["media.playpause", "action.play_pause"],
      ["media.play", "action.play"],
      ["media.pause", "action.pause"],
      ["media.stop", "action.stop"],
      ["media.previous", "action.previous_track"],
      ["media.next", "action.next_track"],
      ["volume.up", "action.volume_up"],
      ["volume.down", "action.volume_down"],
      ["mute.all", "action.mute_all"],
    ],
  ],
  [
    "action.group.apps",
    [
      ["open:", "action.open_app"],
      ["close:", "action.close_app"],
      ["url:", "action.open_url"],
    ],
  ],
  [
    "action.group.system",
    [
      ["mute.mic", "action.mute_mic"],
      ["keys:", "action.keys"],
      ["nightlight", "action.night_light"],
      ["screens.off", "action.screens_off"],
      ["pc.lock", "action.lock"],
      ["pc.sleep", "action.sleep"],
    ],
  ],
  [
    "action.group.claude",
    [
      ["claude.allow", "action.claude_allow"],
      ["claude.always", "action.claude_always"],
      ["claude.deny", "action.claude_deny"],
      ["claude.stop", "action.claude_stop"],
      ["claude.dictate", "action.claude_dictate"],
      ["claude.new", "action.claude_new"],
      ["claude.previous", "action.claude_previous"],
      ["claude.next", "action.claude_next"],
      ["claude.changes", "action.claude_changes"],
      ["claude.files", "action.claude_files"],
      ["claude.terminal", "action.claude_terminal"],
      ["claude.browser", "action.claude_browser"],
      ["claude.sidechat", "action.claude_sidechat"],
      ["claude.mode", "action.claude_mode"],
      ["claude.model", "action.claude_model"],
    ],
  ],
  [
    "action.group.weej",
    [
      ["profile.previous", "previous_profile"],
      ["profile.next", "next_profile"],
      ["settings", "action.open_settings"],
      ["lights.next", "action.next_lights"],
      ["lights.previous", "action.previous_lights"],
      ["lights.on", "action.lights_on"],
      ["lights.off", "action.lights_off"],
    ],
  ],
];
const PARAM_KINDS = ["open:", "close:", "url:", "keys:"];

// The popup menu tells a button from a pot by this offset on the id it sends back.
export const BUTTON_MENU_BASE = 10000;

// F13 to F24, keys no keyboard has, so other apps can bind them to a button without clashing.
const FKEYS = Array.from({ length: 12 }, (_, i) => [`keys:0:${0x7c + i}:F${13 + i}`, `F${13 + i}`]);

// The menu entry an action is ticked under: itself, or the kind of one that takes a setting.
export function actionKind(action) {
  if (FKEYS.some(([value]) => value === action)) return action;
  return PARAM_KINDS.find((kind) => action.startsWith(kind)) || action;
}

// The pots a mute can name: every knob and fader of the board.
function pots(d) {
  return d.controls.map((_, k) => k).filter((k) => !isButton(d, k));
}

export function actionLabel(d, action) {
  const kind = actionKind(action);
  const fkey = FKEYS.find(([value]) => value === kind);
  if (fkey) return fkey[1];
  for (const [, items] of BUTTON_GROUPS) for (const [value, key] of items) if (value === kind) return t(key);
  if (kind.startsWith("mute:")) return t("action.mute", { name: controlName(d, parseInt(kind.slice(5), 10)) });
  if (kind.startsWith("profile:")) return t("action.go_profile", { name: profileLabel(d, parseInt(kind.slice(8), 10)) });
  return kind;
}

// Puts action in place of whatever the button had of the same kind, so each kind is there once.
export function replaceKind(d, key, action) {
  const kind = actionKind(action);
  setActions(d, key, [...actionsOf(d, key).filter((a) => actionKind(a) !== kind), action]);
}

// What an app is called when Go has no name for it, such as one no longer installed: the last part
// of its path or of its Start menu ID.
function baseName(path) {
  return path.split(/[\\/!]/).pop();
}

// "keys:<mods>:<vk>:<key>", as core.KeysAction writes it.
function keysShortcut(value) {
  const [mods, vk, ...key] = value.split(":");
  return vk ? { vk: parseInt(vk, 10), mods: parseInt(mods, 10), key: key.join(":") } : null;
}

// A shortcut's button: what it is, or Record, with a × to clear it.
const ARROWS = { Left: "←", Up: "↑", Right: "→", Down: "↓" };

// A shortcut's label, "Ctrl+Alt+Left", as one keycap per key; a key named "+" ends it in "++".
function keycaps(label) {
  const keys = label.endsWith("++") ? [...label.slice(0, -2).split("+"), "+"] : label.split("+");
  return `<span class="keys">${keys.map((k) => `<kbd class="keycap">${esc(ARROWS[k] || k)}</kbd>`).join("")}</span>`;
}

export function shortcutControl(field, shortcut, deviceId, dialog = false) {
  const r = S.recording;
  const isRecording = r && r.field === field && r.device === deviceId && r.dialog === dialog;
  const data = `data-field="${escAttr(field)}" data-device="${escAttr(deviceId)}"${dialog ? ' data-dialog="1"' : ""}`;
  if (shortcut && !isRecording) {
    const label = shortcutLabel(shortcut);
    return `<button class="btn keys-btn" type="button" data-action="record" ${data} title="${escAttr(label)}" aria-label="${escAttr(label)}">${keycaps(label)}</button><button class="btn btn-icon btn-subtle" type="button" data-action="remove-shortcut" ${data} title="${escAttr(t("remove_shortcut"))}" aria-label="${escAttr(t("remove_shortcut"))}">&times;</button>`;
  }
  if (isRecording && r.rejected) {
    const why = { taken: "shortcut.taken", clash: "shortcut.clash" }[r.rejected] || "shortcut_tip";
    return `<button class="btn rejected" type="button" data-action="record" ${data}>${esc(t(why))}</button>`;
  }
  return `<button class="btn" type="button" data-action="record" ${data}>${esc(t(isRecording ? "press_shortcut" : "record_shortcut"))}</button>`;
}

// What sets the part of an action after its ":": an address box, keys to record or an app.
function paramControl(d, key, action) {
  const kind = actionKind(action);
  const value = action.slice(kind.length);
  if (kind === "url:") {
    return `<input class="input" type="text" id="url-${key}" data-button-url="${key}" value="${escAttr(value)}" placeholder="https://" spellcheck="false" />`;
  }
  if (kind === "keys:") return shortcutControl(`button:${key}`, keysShortcut(value), d.id);
  const label = value ? S.appNames[value] || baseName(value) : t("choose");
  return `<button class="btn" type="button" data-action="pick-button-app" data-key="${key}" data-mode="${kind.slice(0, -1)}">${esc(label)}</button>`;
}

export function buttonParams(d, key) {
  return actionsOf(d, key)
    .filter((action) => PARAM_KINDS.includes(actionKind(action)))
    .map((action) => `<div class="button-param"><span class="param-label">${esc(actionLabel(d, action))}</span>${paramControl(d, key, action)}</div>`)
    .join("");
}

// An action's icon, by the action or by the prefix of one that takes a setting; "" for none.
function actionIcon(action) {
  const icons = (S.init && S.init.actionIcons) || {};
  if (icons[action]) return icons[action];
  const colon = action.indexOf(":");
  return (colon >= 0 && icons[action.slice(0, colon + 1)]) || "";
}

export function buttonLines(d, key) {
  const actions = actionsOf(d, key);
  if (!actions.length) return `<span class="job-line muted">${esc(t("job.empty"))}</span>`;
  return actions
    .map((a) => {
      const icon = actionIcon(a);
      return `<span class="job-line">${icon ? `<img src="${icon}" alt="" />` : ""}<span>${esc(actionLabel(d, a))}</span></span>`;
    })
    .join("");
}

// The label under a drawn control: its first job or action and how many more it has. A screen's
// short name says which screen but not whether brightness or contrast, so those keep their title.
export function controlLabel(d, k) {
  if (isButton(d, k)) {
    const actions = actionsOf(d, buttonKey(d, k));
    const title = actions.map((a) => actionLabel(d, a)).join(", ");
    if (isSMC(d)) return { title };
    if (!actions.length) return { text: t("job.empty"), empty: true };
    return { text: actionLabel(d, actions[0]), more: actions.length - 1, title };
  }
  const jobs = jobsOf(d, k);
  if (!jobs.length) return { text: t("job.empty"), empty: true };
  const titleOf = (job) => (jobEntryFor(job) || {}).title || job.exe || job.kind;
  const entry = jobEntryFor(jobs[0]);
  const text = entry && jobs[0].kind !== "brightness" && jobs[0].kind !== "contrast" ? entry.short : titleOf(jobs[0]);
  return { text, more: jobs.length - 1, title: jobs.map(titleOf).join(", ") };
}

function pickRow(n, checked, data, title, icon, badge) {
  return `<label class="pick-row"><input class="chk" type="checkbox" id="pick-${n}" ${data}${checked ? " checked" : ""} />${icon ? `<img src="${escAttr(icon)}" alt="" />` : ""}<span class="pick-title">${esc(title)}</span>${badge ? `<span class="badge">${esc(t("experimental"))}</span>` : ""}</label>`;
}

// A list's sections, folded or searched. Each item's html is drawn already, so its id stays the
// same whatever is shown, and a tick keeps the focus.
function picksHTML(sections, query) {
  const shown = shownSections(sections, query);
  if (!shown.length) return `<div class="pick-none">${esc(t("picks.none"))}</div>`;
  return shown.map((s) => sectionHead(s, esc(s.title), "pick-head") + (s.open ? s.items.map((i) => i.html).join("") : "")).join("");
}

export function jobPicks(d, k, query) {
  const jobs = jobsOf(d, k);
  const bySection = sectionsFromCatalog();
  const order = [...bySection.keys()].filter((s) => s !== "apps").concat("apps");
  let n = 0;
  const sections = order.map((section) => ({
    id: SECTION_LABEL_KEY[section],
    title: t(SECTION_LABEL_KEY[section] || ""),
    items: (bySection.get(section) || []).map((entry) => {
      const badge = entry.job.kind === "nightLight" && !!S.init.nightLightExperimental;
      const checked = hasJob(jobs, entry.job);
      return { title: entry.title, checked, html: pickRow(n++, checked, `data-pick="job" data-job="${escAttr(jobKey(entry.job))}"`, entry.title, entry.icon, badge) };
    }),
  }));
  return picksHTML(sections, query) + `<div class="pick-more"><button class="btn" type="button" data-action="pick-control-app">${esc(t("other"))}</button></div>`;
}

// The same choices as a button's popup menu, ticked in place; an action that takes a setting
// shows what sets it under its tick.
export function actionPicks(d, key, query) {
  const actions = actionsOf(d, key);
  const kinds = new Set(actions.map(actionKind));
  let n = 0;
  const row = ([value, title]) => {
    const checked = kinds.has(value);
    const html = pickRow(n++, checked, `data-pick="action" data-value="${escAttr(value)}"`, title, actionIcon(value));
    const action = PARAM_KINDS.includes(value) && actions.find((a) => actionKind(a) === value);
    return { title, checked, html: action ? html + `<div class="pick-param">${paramControl(d, key, action)}</div>` : html };
  };
  const group = (id, items) => ({ id, title: t(id), items: items.map(row) });
  const groups = BUTTON_GROUPS.map(([gk, items]) => {
    const list = items.map(([value, k]) => [value, t(k)]);
    if (gk === "action.group.weej") {
      list.splice(2, 0, ...d.profiles.map((_, i) => [`profile:${i}`, t("action.go_profile", { name: profileLabel(d, i) })]));
    }
    return group(gk, list);
  });
  const mutes = pots(d).map((k) => [`mute:${k}`, t("action.mute", { name: controlName(d, k) })]);
  return picksHTML([...groups, group("action.group.fkeys", FKEYS), group("action.group.knobs", mutes)], query);
}

// A tick in the inspector: a job on or off the picked pot, or an action on or off its button.
export function onPick(d, k, el) {
  if (el.dataset.pick === "job") {
    const entry = S.init.catalog.find((c) => jobKey(c.job) === el.dataset.job);
    if (!entry) return;
    toggleJob(d, k, entry.job, el.checked);
    return;
  }
  const value = el.dataset.value;
  const key = buttonKey(d, k);
  toggleAction(d, key, value, el.checked);
  if (el.checked && value === "url:") document.getElementById(`url-${key}`)?.focus();
  return el.checked && value === "keys:" ? `button:${key}` : null;
}

export function toggleJob(d, k, job, checked) {
  const jobs = jobsOf(d, k);
  const idx = jobs.findIndex((j) => jobKey(j) === jobKey(job));
  if (checked && idx < 0) jobs.push(job);
  if (!checked && idx >= 0) jobs.splice(idx, 1);
}

export function toggleAction(d, key, action, checked) {
  if (!checked) {
    setActions(d, key, actionsOf(d, key).filter((a) => actionKind(a) !== action));
  } else if (PARAM_KINDS.includes(action)) {
    replaceKind(d, key, action);
    if (action === "open:" || action === "close:") openApps(d, { button: key, mode: action.slice(0, -1) });
  } else if (!actionsOf(d, key).includes(action)) {
    setActions(d, key, [...actionsOf(d, key), action]);
  }
}

// The job menu is a popup window of its own (jobs.html), so it can hang past this window's edge.
// This page owns the list and the board's unsaved jobs, so it sends the whole menu, and Go hands
// every tick back as jobMenuToggle or jobMenuClear.
export function openJobMenu(d, k, row) {
  const r = row.getBoundingClientRect();
  const jobs = jobsOf(d, k);
  const item = (entry) => ({
    job: entry.job,
    title: entry.title,
    icon: entry.icon,
    badge: entry.job.kind === "nightLight" && !!S.init.nightLightExperimental,
    checked: hasJob(jobs, entry.job),
  });
  const bySection = sectionsFromCatalog();
  const sections = [];
  for (const [section, entries] of bySection) {
    if (section === "apps") continue;
    sections.push({ id: SECTION_LABEL_KEY[section], title: t(SECTION_LABEL_KEY[section] || ""), items: entries.map(item) });
  }
  sections.push({ id: "section.apps", title: t("section.apps"), items: (bySection.get("apps") || []).map(item), other: true });
  send({ type: "openJobMenu", knob: k, anchor: { left: r.left, top: r.top, right: r.right, bottom: r.bottom }, model: { sections } });
}

export function openButtonMenu(d, key, row) {
  const r = row.getBoundingClientRect();
  const kinds = new Set(actionsOf(d, key).map(actionKind));
  const item = (action, title) => ({ job: { action }, title, icon: actionIcon(action) || TRANSPARENT_PIXEL, checked: kinds.has(action) });
  const sections = BUTTON_GROUPS.map(([gk, items]) => ({ id: gk, title: t(gk), items: items.map(([v, k]) => item(v, t(k))) }));
  const weej = sections[sections.length - 1];
  weej.items.splice(2, 0, ...d.profiles.map((_, i) => item(`profile:${i}`, t("action.go_profile", { name: profileLabel(d, i) }))));
  sections.push({ id: "action.group.fkeys", title: t("action.group.fkeys"), items: FKEYS.map(([v, label]) => item(v, label)) });
  sections.push({ id: "action.group.knobs", title: t("action.group.knobs"), items: pots(d).map((k) => item(`mute:${k}`, t("action.mute", { name: controlName(d, k) }))) });
  send({ type: "openJobMenu", knob: BUTTON_MENU_BASE + key, anchor: { left: r.left, top: r.top, right: r.right, bottom: r.bottom }, model: { sections } });
}

