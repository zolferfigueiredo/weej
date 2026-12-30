// The window's own icons: a 20 px grid and 1.5 px lines, after Windows' own. What a control does
// keeps the icon Go draws for it.
import { escAttr } from "./state.js";

const gear = (() => {
  const pts = [];
  for (let i = 0; i < 8; i++) {
    const a = (i * Math.PI) / 4;
    for (const [r, o] of [[5.9, -0.27], [7.7, -0.17], [7.7, 0.17], [5.9, 0.27]]) pts.push(`${(10 + r * Math.sin(a + o)).toFixed(2)} ${(10 - r * Math.cos(a + o)).toFixed(2)}`);
  }
  return `<path d="M${pts.join("L")}Z"/><circle cx="10" cy="10" r="2.4"/>`;
})();

const PATHS = {
  sidebar: `<rect x="2.75" y="3.75" width="14.5" height="12.5" rx="2"/><path d="M7.75 4v12"/>`,
  undo: `<path d="M4.25 4v4.75H9M4.6 8.6A6.6 6.6 0 0 1 16.9 11.4c0 2-.9 3.6-2.300 4.700"/>`,
  redo: `<g transform="matrix(-1 0 0 1 20 0)"><path d="M4.25 4v4.75H9M4.6 8.6A6.6 6.6 0 0 1 16.9 11.4c0 2-.9 3.6-2.300 4.700"/></g>`,
  pencil: `<path d="M12.900 4.100a1.600 1.600 0 0 1 2.300 0l.7.7a1.600 1.600 0 0 1 0 2.300L7.600 15.400l-3.900.900.9-3.900zM11.600 5.400l3 3"/>`,
  plus: `<path d="M10 4v12M4 10h12"/>`,
  cross: `<path d="M5 5l10 10M15 5L5 15"/>`,
  search: `<circle cx="8.750" cy="8.750" r="4.900"/><path d="M12.400 12.400l4.200 4.200"/>`,
  down: `<path d="M4.750 7.500L10 12.750 15.250 7.500"/>`,
  controls: `<path d="M5 3.250v6M5 14.500v2.250M10 3.250v2.250M10 10.750v6M15 3.250v7M15 15.500v1.250"/><circle cx="5" cy="11.900" r="2.300"/><circle cx="10" cy="8" r="2.300"/><circle cx="15" cy="12.900" r="2.300"/>`,
  lights: `<path d="M7.500 13.500c-1.700-1-2.750-2.700-2.750-4.700a5.250 5.250 0 0 1 10.500 0c0 2-1.050 3.700-2.750 4.700v1.250h-5zM8 17.250h4"/>`,
  settings: gear,
  info: `<circle cx="10" cy="10" r="7.250"/><path d="M10 9.250v4.500"/><circle class="dot" cx="10" cy="6.500" r="1"/>`,
  warn: `<path d="M10 3.250l7.250 13H2.750z"/><path d="M10 8.250v3.750"/><circle class="dot" cx="10" cy="14" r=".9"/>`,
  arrange: `<rect x="3.250" y="3.250" width="5.250" height="5.250" rx="1.200"/><rect x="11.500" y="3.250" width="5.250" height="5.250" rx="1.200"/><rect x="3.250" y="11.500" width="5.250" height="5.250" rx="1.200"/><rect x="11.500" y="11.500" width="5.250" height="5.250" rx="1.200"/>`,
  refresh: `<path d="M16.250 10a6.250 6.250 0 1 1-1.900-4.500M16.500 3v3.250h-3.250"/>`,
  shuffle: `<path d="M2.750 6h2.100c1.400 0 2.300.5 3.100 1.800l2.600 4.400c.8 1.300 1.700 1.800 3.100 1.800h3.100M2.750 14h2.100c1.100 0 1.900-.3 2.600-1.100M11.300 7.100c.7-.8 1.500-1.100 2.600-1.100h2.850M14.500 3.750L16.750 6 14.500 8.250M14.500 11.750L16.750 14l-2.250 2.250"/>`,
  check: `<path d="M4.500 10.500l3.750 3.750L15.750 6"/>`,
  up: `<path d="M10 16.250V4M4.750 9.250L10 4l5.250 5.250"/>`,
  dn: `<path d="M10 3.750V16M4.750 10.750L10 16l5.250-5.250"/>`,
  left: `<path d="M16.250 10H4M9.250 4.750L4 10l5.250 5.250"/>`,
  right: `<path d="M3.750 10H16M10.750 4.750L16 10l-5.250 5.250"/>`,
  other: `<circle class="dot" cx="4.500" cy="10" r="1.350"/><circle class="dot" cx="10" cy="10" r="1.350"/><circle class="dot" cx="15.500" cy="10" r="1.350"/>`,
  minus: `<path d="M4 10h12"/>`,
  knob: `<circle cx="10" cy="10" r="6.750"/><path d="M10 3.500v4"/>`,
};

export const icon = (name, px = 16, cls = "") =>
  `<svg class="i${cls ? " " + cls : ""}" width="${px}" height="${px}" viewBox="0 0 20 20" aria-hidden="true">${PATHS[name]}</svg>`;

// Go draws each icon once, in white; the page tints it through a mask, so it can take the colour
// of whatever it stands on. An app's own icon is a picture and keeps its colours.
const seen = new Map();
const sheet = new CSSStyleSheet();
document.adoptedStyleSheets = [sheet];

export function picture(src, px, isApp = false) {
  if (!src) return "";
  if (isApp) return `<img class="app-img" src="${escAttr(src)}" width="${px}" height="${px}" alt="" />`;
  if (!seen.has(src)) {
    seen.set(src, `g${seen.size}`);
    sheet.insertRule(`.g${seen.size - 1}{-webkit-mask-image:url("${src}");mask-image:url("${src}")}`);
  }
  return `<span class="g ${seen.get(src)}" aria-hidden="true" data-style="width:${px}px;height:${px}px"></span>`;
}
