// bridge.js: the one thing every page imports. Owns the Go<->JS transport (WebView2, or
// ../mock.js in a plain browser), the i18n helpers that mirror internal/lang's lookup and
// plural rules, theme application, and height reporting. Pages never touch chrome.webview
// directly.

let lang = "en";
let strings = {};
let handler = null;
let rootEl = null;
let sendImpl = null;
let pendingHeight = null;
let initDone = false;
let early = [];

function reportError(message, source, line) {
  send({ type: "pageError", message: String(message), source: String(source || ""), line: Number(line) || 0 });
}
window.addEventListener("error", (e) => reportError(e.message, e.filename, e.lineno));
window.addEventListener("unhandledrejection", (e) =>
  reportError(e.reason && e.reason.message ? e.reason.message : e.reason, "promise", 0)
);
document.addEventListener("securitypolicyviolation", (e) =>
  reportError("CSP blocked " + e.violatedDirective, e.sourceFile || e.blockedURI, e.lineNumber)
);

// The CSP forbids style attributes in markup but not CSSOM, so pages write data-style and
// it is applied here as soon as the element appears.
export function applyDataStyles(node) {
  if (node.nodeType !== 1) return;
  if (node.hasAttribute("data-style")) node.style.cssText = node.getAttribute("data-style");
  node.querySelectorAll("[data-style]").forEach((el) => {
    el.style.cssText = el.getAttribute("data-style");
  });
}
new MutationObserver((mutations) => {
  for (const m of mutations) {
    if (m.type === "attributes") applyDataStyles(m.target);
    m.addedNodes.forEach(applyDataStyles);
  }
}).observe(document.documentElement, { childList: true, subtree: true, attributes: true, attributeFilter: ["data-style"] });
applyDataStyles(document.documentElement);

// --- i18n -------------------------------------------------------------------

function applyVars(s, vars) {
  if (!vars) return s;
  let out = s;
  for (const name in vars) {
    out = out.split("{" + name + "}").join(String(vars[name]));
  }
  return out;
}

export function t(key, vars) {
  const s = strings[key];
  if (s === undefined) return key;
  return applyVars(s, vars);
}

// Mirrors internal/lang.pluralForm: which of one/few/many/other a count maps to
// in each language's own plural rule, not just English singular/plural.
function isFewRange(n) {
  const mod10 = n % 10;
  const mod100 = n % 100;
  return mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14);
}

function pluralForm(l, n) {
  switch (l) {
    case "zh":
    case "ja":
    case "ko":
      return "other";
    case "fr":
      return n < 2 ? "one" : "other";
    case "pl":
      if (n === 1) return "one";
      return isFewRange(n) ? "few" : "many";
    case "ru":
    case "uk": {
      const mod10 = n % 10;
      const mod100 = n % 100;
      if (mod10 === 1 && mod100 !== 11) return "one";
      return isFewRange(n) ? "few" : "many";
    }
    default:
      return n === 1 ? "one" : "other";
  }
}

export function plural(key, n, vars) {
  const form = pluralForm(lang, n);
  let s = strings[key + "." + form];
  if (s === undefined) s = strings[key + ".other"];
  if (s === undefined) return key;
  const all = Object.assign({}, vars, { n: String(n) });
  return applyVars(s, all);
}

export function currentLang() {
  return lang;
}

// zh/ja run calibration-style sentences together with no space, like TheeJ's copy.
export function join(...sentences) {
  return lang === "zh" || lang === "ja" ? sentences.join("") : sentences.join(" ");
}

// --- Theme --------------------------------------------------------------

function relativeLuminance(hex) {
  const m = /^#?([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$/i.exec(hex || "");
  if (!m) return 1;
  const chan = (h) => {
    const c = parseInt(h, 16) / 255;
    return c <= 0.03928 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4);
  };
  const r = chan(m[1]);
  const g = chan(m[2]);
  const b = chan(m[3]);
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function applyTheme(theme) {
  if (!theme) return;
  if (typeof theme.dark === "boolean") {
    document.documentElement.setAttribute("data-theme", theme.dark ? "dark" : "light");
  }
  if (theme.accent) {
    document.documentElement.style.setProperty("--accent", theme.accent);
    document.documentElement.style.setProperty(
      "--accent-text",
      relativeLuminance(theme.accent) > 0.45 ? "#1a1a1a" : "#ffffff"
    );
  }
}

// --- Height reporting -----------------------------------------------------

// Physical pixels, so Go sizes the update window right for any DPI and Windows text size. The
// settings window keeps the size it is given, so Go only shows it then.
function reportHeight() {
  if (!rootEl) return;
  const css = rootEl.getBoundingClientRect().bottom + window.scrollY;
  send({ type: "height", value: Math.ceil(css * (window.devicePixelRatio || 1)) });
}

function scheduleHeightReport() {
  if (pendingHeight !== null) return;
  pendingHeight = requestAnimationFrame(() => {
    pendingHeight = null;
    reportHeight();
  });
}

// --- Dispatch ---------------------------------------------------------------

function dispatch(msg) {
  if (!msg || typeof msg !== "object") return;
  // The window is closing. A page sends every change as it is made, so Go has them all by the time
  // this is back.
  if (msg.type === "flush") {
    send({ type: "flushed" });
    return;
  }
  // Anything Go pushes before init (page, profile, step) waits and is replayed after it.
  if (!initDone && msg.type !== "init") {
    if (msg.type === "theme") applyTheme(msg);
    early.push(msg);
    return;
  }
  if (msg.type === "init") {
    initDone = true;
    if (typeof msg.lang === "string") lang = msg.lang;
    if (msg.strings) strings = msg.strings;
    if (msg.theme) applyTheme(msg.theme);
  } else if (msg.type === "strings") {
    if (typeof msg.lang === "string") lang = msg.lang;
    if (msg.strings) strings = msg.strings;
  } else if (msg.type === "theme") {
    applyTheme(msg);
  }
  document.documentElement.lang = lang;
  if (handler) handler(msg);
  scheduleHeightReport();
  if (msg.type === "init" && early.length) {
    const queued = early;
    early = [];
    queued.forEach(dispatch);
  }
}

// --- Transport: real WebView2 ------------------------------------------------

function connectReal() {
  window.weej = window.weej || {};
  window.weej.receive = (msg) => dispatch(msg);
  // go-webview2 echoes every posted message straight back as a 'message' event;
  // Go only ever answers through weej.receive(), so the echo must be ignored.
  window.chrome.webview.addEventListener("message", () => {});
  sendImpl = (msg) => {
    window.chrome.webview.postMessage(JSON.stringify(msg));
  };
}

export function send(msg) {
  if (sendImpl) sendImpl(msg);
}

// --- Entry point --------------------------------------------------------------

// Call once per page after registering the message handler. rootId names the
// element whose rendered height is reported to Go after every change.
export function connect(rootId, onMsg) {
  handler = onMsg;
  rootEl = document.getElementById(rootId);

  if (window.chrome && window.chrome.webview) {
    connectReal();
    ready();
  } else {
    import("../mock.js").then((mock) => {
      sendImpl = mock.start(dispatch);
      ready();
    });
  }
  const systemDark = window.matchMedia("(prefers-color-scheme: dark)");
  applyTheme({ dark: systemDark.matches });
  systemDark.addEventListener("change", (e) => applyTheme({ dark: e.matches }));

  if (rootEl && "ResizeObserver" in window) {
    new ResizeObserver(scheduleHeightReport).observe(rootEl);
  }
}

const ready = () => send({ type: "ready" });
