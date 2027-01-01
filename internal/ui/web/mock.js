// Stands in for Go in a plain browser, with made-up boards and apps: bridge.js loads it when there is
// no WebView2, and the app doesn't carry it. It reads the app's own texts, so serve internal/:
//
//	python3 -m http.server -b 127.0.0.1 -d internal 8000
//	http://127.0.0.1:8000/ui/web/web/settings.html?lang=de&theme=light&page=general&boards=desk
//	http://127.0.0.1:8000/ui/web/web/update.html?show=ask, updated or progress
const ask = new URLSearchParams(location.search);
const get = (path) => fetch(new URL(path, import.meta.url)).then((r) => r.json());
const { icon, glyphs, lightPatterns, lightSamples } = await get("mockglyphs.json");

const LANGUAGES = { en: "English", de: "Deutsch", es: "Español", fr: "Français", it: "Italiano", pl: "Polski", pt: "Português", ru: "Русский", uk: "Українська", zh: "中文", ja: "日本語", ko: "한국어" };

// The glyphs internal/app/catalog.go gives each action, and each kind of job.
const ACTIONS = {
  "media.playpause": "playPause", "media.play": "play", "media.pause": "pause", "media.stop": "stop", "media.previous": "previousTrack", "media.next": "nextTrack",
  "volume.up": "volumeUp", "volume.down": "volumeDown", "mute.all": "speakerMuted", "mute.mic": "micMuted", "mute:": "speakerMuted",
  nightlight: "moon", "screens.off": "screen", "pc.lock": "lock", "pc.sleep": "power", "profile.previous": "arrowLeft", "profile.next": "arrowRight", "profile:": "list", settings: "gear",
  "lights.next": "bulb", "lights.previous": "bulb", "lights.on": "bulbOn", "lights.off": "bulbOff", "open:": "app", "close:": "closeApp", "url:": "globe", "keys:": "keyboard",
  "claude.allow": "check", "claude.deny": "cross", "claude.stop": "stop", "claude.always": "doubleCheck", "claude.dictate": "mic", "claude.new": "plus", "claude.previous": "arrowLeft", "claude.next": "arrowRight",
  "claude.changes": "changes", "claude.files": "folder", "claude.terminal": "terminal", "claude.browser": "globe", "claude.sidechat": "chat", "claude.mode": "list", "claude.model": "list",
};
const JOBS = [
  ["volume", "master", "speaker"], ["volume", "microphone", "mic"], ["volume", "systemSounds", "speaker"],
  ["brightness", "builtinBrightness", "sun", "short.builtin_display"], ["brightness", "brightness", "sun", "short.screen", 0], ["brightness", "brightness", "sun", "short.screen", 1],
  ["contrast", "contrast", "contrast", "short.screen", 0], ["contrast", "contrast", "contrast", "short.screen", 1],
  ["nightLight", "nightLight", "moon", "short.warmth"], ["keyboard", "externalKeyboard", "keyboard", "short.external"], ["zoom", "zoom", "zoom"], ["apps", "focusedApp", "app"], ["apps", "otherApps", "app"],
];

const tile = (hue, letter) =>
  `data:image/svg+xml,${encodeURIComponent(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><rect x="1" y="1" width="30" height="30" rx="7" fill="hsl(${hue} 65% 45%)"/><text x="16" y="22" text-anchor="middle" font-family="sans-serif" font-size="16" font-weight="700" fill="#fff">${letter}</text></svg>`)}`;
const APPS = Object.entries({ Tunebox: 14, Talkroom: 242, Meadow: 168, Reelhouse: 215, "Star Harvest": 40, Papertrail: 90 }).map(([name, hue]) => {
  const id = `shell:AppsFolder\\Sample.${name.replace(" ", "")}`;
  return { id, name, exe: `${name.replace(" ", "").toLowerCase()}.exe`, open: id, icon: tile(hue, name[0]) };
});
const plays = (n) => ({ kind: "app", exe: APPS[n].exe });

const keys = (key, vk, mods = 3) => ({ vk, mods, key });
const control = (kind) => (_, i) => ({ kind, input: i, reverse: false, min: 0, max: 1023 });
const times = (n, kind) => Array.from({ length: n }, control(kind));
const board = (d, controls, profiles) => ({
  enabled: true, port: "", baudRate: 9600, speed: "slow", faderCurve: d.type === "smc" ? "logarithmic" : "linear", knobCurve: d.type === "smc" ? "logarithmic" : "linear", lights: "", profile: 0, layout: [], ...d, controls,
  profiles: profiles.map(([name, jobs, buttons], i) => ({ name, shortcut: keys(String(i + 1), 49 + i), jobs: controls.map((_, k) => jobs[k] || []), buttons })),
});
const BOARDS = {
  desk: () => board({ id: "desk", name: "Desk", type: "diy", layout: [[0, 1, 2, 3, 4], [5, 6, 7, 8]] }, [...times(5, "knob"), ...times(4, "button")].map((c, input) => ({ ...c, input })), [
    ["Default", [[{ kind: "master" }], [plays(0)], [plays(1)], [{ kind: "microphone" }], [{ kind: "brightness", screen: 0 }, { kind: "brightness", screen: 1 }]], { 5: ["media.playpause"], 6: ["mute.mic"], 7: [`open:${APPS[2].open}`], 8: ["profile.next"] }],
    ["Movie night", [[{ kind: "master" }], [plays(3)], [], [], [{ kind: "nightLight" }]], { 5: ["media.playpause"], 6: ["screens.off"] }],
  ]),
  mixer: () => board({ id: "mixer", name: "SMC-Mixer", type: "smc" }, [...times(8, "fader"), ...times(8, "knob")], [
    ["Default", [[{ kind: "master" }], [plays(0)], [plays(1)], [plays(2)], [{ kind: "focusedApp" }], [{ kind: "otherApps" }]], { 222: ["media.playpause"], 223: ["mute.all"], 219: ["media.previous"], 220: ["media.next"] }],
    ["Recording", [], {}],
  ]),
};
const VALUES = [655, 430, 818, 563, 737, 512, 300, 900, 200, 640, 380, 720, 100, 1000, 480, 60];

const NOTES = [
  { version: "9.1.0", date: "2027-01-12", lines: ["The night light can follow a knob on every screen.", "A board that wakes up with the PC connects at once."] },
  { version: "9.0.1", date: "2027-01-04", lines: ["Apps that play no sound yet can be picked too."] },
];

export function start(dispatch) {
  const say = (msg, ms = 0) => setTimeout(() => dispatch(structuredClone(msg)), ms);
  let lang = ask.get("lang") || "en";
  let strings = {};
  const devices = (ask.get("boards") ?? "desk,mixer").split(",").filter((id) => BOARDS[id]).map((id) => BOARDS[id]());
  const settings = { version: 2, devices, added: devices.length, hideTrayIcon: false, showProfileList: true, updateEvery: 604800, installUpdates: true };
  const find = (id) => settings.devices.find((d) => d.id === id);

  const t = (key, vars = {}) => Object.entries(vars).reduce((s, [k, v]) => s.replaceAll(`{${k}}`, v), strings[key] || key);
  const label = ({ mods, key }) =>
    [[2, lang === "de" ? "Strg" : "Ctrl"], [1, "Alt"], [4, "Shift"], [8, "Win"]].filter(([bit]) => mods & bit).map(([, name]) => name).concat(key).join("+");
  const appEntry = (a) => ({ section: "apps", job: { kind: "app", exe: a.exe }, title: a.name, short: a.name, icon: a.icon });
  const catalog = () =>
    JOBS.map(([section, kind, glyph, short, screen]) => {
      const n = { n: screen + 1 };
      const title = t(`job.${kind.replace(/[A-Z]/g, (c) => `_${c.toLowerCase()}`)}`, n);
      return { section, job: screen === undefined ? { kind } : { kind, screen }, title, short: short ? t(short, n) : title, icon: glyphs[glyph] };
    }).concat(APPS.slice(0, 4).map(appEntry));
  const labels = () => Object.fromEntries(settings.devices.flatMap((d) => d.profiles.map((p) => p.shortcut).filter(Boolean)).map((s) => [JSON.stringify(s), label(s)]));
  const words = async () => {
    strings = await get(`../../lang/catalogs/${lang}.json`);
    return { lang, strings, catalog: catalog(), labels: labels() };
  };
  const theme = { dark: ask.has("theme") ? ask.get("theme") !== "light" : matchMedia("(prefers-color-scheme: dark)").matches, accent: "#0067c0" };
  if (theme.dark) theme.accent = "#4cc2ff";

  async function init() {
    const told = { type: "init", ...(await words()), theme, icon };
    if (location.pathname.endsWith("update.html")) {
      const show = ask.get("show") || "ask";
      say({ ...told, [show]: { version: NOTES[0].version, installed: "4.0.0", notes: NOTES } });
      if (show === "progress") say({ type: "update", heading: t("updating_to", NOTES[0]), status: t("downloading", NOTES[0]), notes: NOTES });
      return;
    }
    say({
      ...told, settings, page: ask.get("page") || "", version: "4.0.0-beta.1", beta: true, checkBetas: true, offersHourly: true, usageData: true, update: "", updateBusy: false, login: true, loginAvailable: true, changeLog: false,
      appNames: Object.fromEntries(APPS.flatMap((a) => [[a.open, a.name], [a.exe, a.name]])), appPics: Object.fromEntries(APPS.flatMap((a) => [[a.open, a.icon], [a.exe, a.icon]])),
      status: Object.fromEntries(devices.map((d) => [d.id, { connected: true, busy: false, port: d.type === "smc" ? d.name : "COM5" }])),
      values: Object.fromEntries(devices.map((d) => [d.id, VALUES.slice(0, d.controls.length)])), muted: {}, saveFailed: false, wizard: null, forcedPort: "", baudRates: [9600, 19200, 38400, 57600, 115200],
      languages: Object.entries(LANGUAGES).map(([code, name]) => ({ code, name })), actionIcons: Object.fromEntries(Object.entries(ACTIONS).map(([a, g]) => [a, glyphs[g]])),
      lightPatterns, lightSamples, madeBy: "https://zolfer.com", website: "https://weej.zolfer.com", coffee: "https://buymeacoffee.com/zolfer", theej: "https://theej.zolfer.com", deej: "https://deej.rocks",
    });
  }

  // A calibration goes by itself here once both ends are read, as if every control were turned in turn.
  let wizard = null;
  function step(change) {
    Object.assign(wizard, change);
    const all = find(wizard.device).controls;
    if (!wizard.stage) {
      wizard.done = wizard.index >= all.length;
      wizard.control = wizard.done ? -1 : wizard.index;
      wizard.kind = wizard.done ? "" : all[wizard.index].kind;
    }
    const stage = wizard.stage || (wizard.done ? "done" : wizard.kind === "button" ? "press" : "find");
    say({ type: "wizard", count: 0, need: 3, warning: "", other: -1, total: all.length, ...wizard, stage, skipAll: stage === "zero" && all.some((c) => c.input < 0) });
    const { index } = wizard;
    if (!wizard.stage && !wizard.done) setTimeout(() => wizard && !wizard.stage && wizard.index === index && step({ index: index + 1, found: [...wizard.found, index] }), 900);
  }
  const calibrate = (device) => {
    wizard = { device, control: -1, kind: "", stage: "zero", index: 0, done: false, found: [] };
    step({});
  };
  function endWizard(finished) {
    const d = find(wizard.device);
    if (finished) d.controls.forEach((c, input) => (c.input = input));
    say({ type: "deviceSaved", device: d, fields: ["controls"] });
    say({ type: "wizard", device: d.id, end: true, finished });
    wizard = null;
  }

  const switched = (type) => ({ on }) => say({ type, on });
  const ANSWERS = {
    ready: init,
    setDevice({ device, fields }) {
      const d = find(device.id);
      for (const f of fields) d[f] = device[f];
    },
    setApp: ({ type, ...changed }) => Object.assign(settings, changed),
    addDevice(m) {
      const smc = m.deviceType === "smc";
      const controls = (smc ? [...times(8, "fader"), ...times(8, "knob")] : [...times(m.knobs, "knob"), ...times(m.faders, "fader"), ...times(m.buttons, "button")]).map((c) => (smc ? c : { ...c, input: -1 }));
      const d = board({ id: `d${++settings.added}`, name: m.name, type: m.deviceType, port: m.port, baudRate: m.baudRate }, controls, [[t("default_profile"), [], {}]]);
      delete d.profiles[0].shortcut;
      settings.devices.push(d);
      say({ type: "deviceSaved", device: d, fields: null });
      say({ type: "added", device: d.id });
      say({ type: "status", device: d.id, connected: true, busy: false, port: d.port || "COM8" }, 600);
    },
    removeDevice({ device }) {
      settings.devices = settings.devices.filter((d) => d.id !== device);
      say({ type: "deviceRemoved", device });
    },
    restoreDevice: ({ device, at }) => settings.devices.splice(at, 0, device),
    calibrate: ({ device }) => calibrate(device),
    wizard({ op }) {
      if (op === "next") step(wizard.stage === "zero" ? { stage: "full" } : { stage: "" });
      else if (op === "skip") step({ index: wizard.index + 1 });
      else if (op === "redo") calibrate(wizard.device);
      else endWizard(op === "finish" || op === "skipAll");
    },
    openApps: () => say({ type: "apps", apps: APPS, open: [APPS[2].exe, APPS[5].exe], playing: [APPS[0].exe] }, 300),
    appChosen: ({ knob, exe }) => say({ type: "appPicked", knob, entry: appEntry(APPS.find((a) => a.exe === exe)) }),
    importProfile: ({ device }) => say({ type: "profileImported", device, profile: { ...find(device).profiles[0], name: "Imported", shortcut: undefined }, board: { speed: "fast", faderCurve: "logarithmic", knobCurve: "logarithmic", nextProfile: keys("N", 78) }, labels: { [JSON.stringify(keys("N", 78))]: label(keys("N", 78)) }, skipped: [t("job.builtin_keyboard")], dropped: {} }),
    async setLanguage({ code }) {
      lang = code;
      say({ type: "strings", ...(await words()) });
    },
    setLogin: switched("login"),
    setChangeLog: switched("changeLog"),
    setUsageData: switched("usageData"),
    setCheckBetas: switched("checkBetas"),
    key({ field, vk, key, ctrl, alt, shift, meta }) {
      const shortcut = { vk, mods: ctrl * 2 + alt * 1 + shift * 4 + meta * 8, key };
      if (!shortcut.mods && /^(Delete|Backspace)$/.test(key)) say({ type: "recorded", field, shortcut: null, label: null });
      else if (!shortcut.mods && !field.startsWith("button:")) say({ type: "rejected", field, reason: "invalid" });
      else say({ type: "recorded", field, shortcut, label: label(shortcut) });
    },
    listPorts: () => say({ type: "ports", ports: [{ name: "COM5", product: "USB Serial" }, { name: "COM9", product: "" }], midi: ["Pads MIDI 1"] }),
    checkUpdates() {
      say({ type: "updateBusy", busy: true, available: "" });
      say({ type: "updateBusy", busy: false, available: NOTES[0].version }, 1200);
    },
  };
  return (msg) => {
    console.debug(msg);
    if (ANSWERS[msg.type]) ANSWERS[msg.type](msg);
  };
}
