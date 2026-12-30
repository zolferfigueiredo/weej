// What a control does: a pot's jobs and a button's actions, how they are ticked, and the names the
// drawing and the panel show for them.
import { openApps } from "./apps.js";
import { t } from "./bridge.js";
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

export function jobKey(job) {
  if (job.kind === "brightness" || job.kind === "contrast") return job.kind + ":" + job.screen;
  if (job.kind === "app") return job.kind + ":" + job.exe;
  return job.kind;
}

export function hasJob(jobs, job) {
  const k = jobKey(job);
  return jobs.some((j) => jobKey(j) === k);
}

export function entryOf(job) {
  const k = jobKey(job);
  return S.init.catalog.find((c) => jobKey(c.job) === k) || null;
}

// A button's functions are core.ButtonAction strings. The ones ending in ":" take a setting after
// it, which the panel asks for beside them.
export const BUTTON_GROUPS = [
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
export const PARAM_KINDS = ["open:", "close:", "url:", "keys:"];

// F13 to F24, keys no keyboard has, so other apps can bind them to a button without clashing.
export const FKEYS = Array.from({ length: 12 }, (_, i) => [`keys:0:${0x7c + i}:F${13 + i}`, `F${13 + i}`]);

// The choice an action is ticked under: itself, or the kind of one that takes a setting.
export function actionKind(action) {
  if (FKEYS.some(([value]) => value === action)) return action;
  return PARAM_KINDS.find((kind) => action.startsWith(kind)) || action;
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
export function baseName(path) {
  return path.split(/[\\/!]/).pop();
}

// "keys:<mods>:<vk>:<key>", as core.KeysAction writes it.
export function keysShortcut(value) {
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

export function shortcutControl(field, shortcut, deviceId) {
  const r = S.recording;
  const isRecording = r && r.field === field && r.device === deviceId;
  const data = `data-field="${escAttr(field)}" data-device="${escAttr(deviceId)}"`;
  if (shortcut && !isRecording) {
    const label = shortcutLabel(shortcut);
    return `<button class="btn keys-btn" type="button" data-action="record" ${data} title="${escAttr(label)}" aria-label="${escAttr(label)}">${keycaps(label)}</button><button class="btn btn-icon btn-subtle" type="button" data-action="remove-shortcut" ${data} title="${escAttr(t("remove_shortcut"))}" aria-label="${escAttr(t("remove_shortcut"))}">&times;</button>`;
  }
  return `<button class="btn" type="button" data-action="record" ${data}>${esc(t(isRecording ? "press_shortcut" : "record_shortcut"))}</button>`;
}

// A job's icon. An app's own is a picture that keeps its colours, and the app sign stands in for one
// that has none.
export function jobIcon(entry) {
  if (!entry) return { src: "", isApp: false };
  return { src: entry.icon || S.init.actionIcons["open:"], isApp: entry.job.kind === "app" && !!entry.icon };
}

// An action's icon, by the action or by the prefix of one that takes a setting; "" for none.
export function actionIcon(action) {
  const icons = S.init.actionIcons;
  if (icons[action]) return icons[action];
  const colon = action.indexOf(":");
  return (colon >= 0 && icons[action.slice(0, colon + 1)]) || "";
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
  const titleOf = (job) => (entryOf(job) || {}).title || job.exe || job.kind;
  const entry = entryOf(jobs[0]);
  const text = entry && jobs[0].kind !== "brightness" && jobs[0].kind !== "contrast" ? entry.short : titleOf(jobs[0]);
  return { text, more: jobs.length - 1, title: jobs.map(titleOf).join(", ") };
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
