// The board, drawn large. Every control is a button of its own, so the keyboard, Narrator and high
// contrast treat it as one; what it looks like is an SVG or plain boxes inside.
import { t } from "./bridge.js";
import { SMC_BOTTOM, STRIP_ROWS, smcButtonIcon } from "./device.js";
import { icon, picture } from "./icons.js";
import { actionIcon, actionKind, actionLabel, baseName, controlLabel, entryOf, jobIcon } from "./pickers.js";
import { S, V, actionsOf, boardLayout, buttonKey, controlName, esc, escAttr, isButton, isSMC, jobsOf, kindOf, pickedOf, valueAt } from "./state.js";

// A volume's level where its control stands, as Curve.Level in Go: the drawing shows the control, the
// percent what it sets.
const VOLUMES = ["master", "microphone", "systemSounds", "app", "focusedApp", "otherApps"];
const levelAt = (d, k, v) => {
  const [job] = jobsOf(d, k);
  const curve = kindOf(d, k) === "fader" ? d.faderCurve : d.knobCurve;
  return job && VOLUMES.includes(job.kind) && curve === "logarithmic" ? (1023 * (10 ** (v / 1023) - 1)) / 9 : v;
};

const PERCENT = (v) => Math.round((v * 100) / 1023);

let pen = null;
export function textWidth(text, px, weight = 600) {
  pen ||= document.createElement("canvas").getContext("2d");
  pen.font = `${weight} ${px}px ${getComputedStyle(document.body).fontFamily}`;
  return pen.measureText(text).width;
}

const WIDE = /[\u3000-\u9fff\uac00-\ud7af]/;
// How many lines text takes at a width, and 10 more when a word has to be broken for it.
export function linesOf(text, width, px, weight) {
  const parts = WIDE.test(text) && !/[가-힯]/.test(text) ? Array.from(text) : text.split(/(?<=[ /\u00ad])/);
  let lines = 1, used = 0, broken = 0;
  for (const part of parts) {
    const w = textWidth(part.trimEnd(), px, weight);
    if (used && used + w > width) { lines++; used = 0; }
    if (w > width) { broken = 10; lines += Math.ceil(w / width) - 1; }
    used += textWidth(part, px, weight);
  }
  return lines + broken;
}

// German joins words into ones too long for a strip; these are the places they may part.
const soft = (s) => s.replace(/(Tasten|Tastatur|Mikrofon|Gesamt|Haupt)(?=beleuchtung|lautstärke)/g, "$1\u00ad");

// The app a button opens or closes, by what follows "open:" or "close:", or null before one is picked.
export const appOf = (value) => (value ? { name: S.appNames[value] || baseName(value), icon: S.appPics[value] || "" } : null);

// What a control's face shows: the icon of its first job or action, and that one's name.
export function faceOf(d, k) {
  if (!isButton(d, k)) {
    const [job] = jobsOf(d, k);
    return jobIcon(job && entryOf(job));
  }
  const action = actionsOf(d, buttonKey(d, k))[0];
  if (!action) return { src: "", isApp: false };
  const kind = actionKind(action);
  const app = kind === "open:" ? appOf(action.slice(5)) : null;
  if (app && app.icon) return { src: app.icon, isApp: true };
  return { src: actionIcon(kind), isApp: false };
}

// The words under a control: the first thing it does, and in small what else.
export function wordsOf(d, k) {
  const w = plainWordsOf(d, k);
  return { ...w, text: soft(w.text), more: soft(w.more) };
}

function plainWordsOf(d, k) {
  if (d.id === "look") return { text: "", more: "" };
  if (S.wizard || V.arrange) return { text: controlName(d, k), more: "" };
  const l = controlLabel(d, k);
  if (isButton(d, k)) {
    const actions = actionsOf(d, buttonKey(d, k));
    if (!actions.length) return { text: "", more: "" };
    const app = actions[0].startsWith("open:") ? appOf(actions[0].slice(5)) : null;
    return { text: app ? app.name : actionLabel(d, actions[0]), more: actions.length === 2 ? actionLabel(d, actions[1]) : actions.length > 2 ? `+${actions.length - 1}` : "" };
  }
  const jobs = jobsOf(d, k);
  if (!jobs.length) return { text: l.text, more: "", empty: true };
  const second = jobs.length === 2 ? (entryOf(jobs[1]) || {}).title : "";
  const first = entryOf(jobs[0]);
  return { text: first ? first.title : l.text, more: second || (l.more ? `+${l.more}` : "") };
}

const stateOf = (d, k) => {
  // The add dialog's drawing of a board to be: nothing assigned, nothing read, only its shape.
  if (d.id === "look") return { v: 700, unknown: false, muted: false, waiting: false, percent: "" };
  const v = valueAt(d, k);
  return { v, unknown: v < 0, muted: (S.muted[d.id] || []).includes(k), waiting: !isSMC(d) && d.controls[k] && d.controls[k].input < 0, percent: v < 0 ? "" : `${PERCENT(levelAt(d, k, v))}%` };
};

export function levelText(d, k) {
  const s = stateOf(d, k);
  return s.muted ? t("muted") : s.percent;
}

// What each control drawn is made of, so one that moves is drawn again alone.
const parts = new Map();

function classesOf(d, k) {
  const s = stateOf(d, k);
  const key = isButton(d, k);
  const w = S.wizard;
  const dimmed = w && w.control >= 0 && k !== w.control && !(w.found || []).includes(k);
  const kind = key ? "is-key" : isSMC(d) ? (k < 8 ? "fader" : "knob") : kindOf(d, k);
  return ["ctl", kind, pickedOf(d) === k && "picked", s.muted && "muted", s.unknown && !key && "unknown", s.waiting && "waiting", dimmed && "dimmed", V.lit.has(`${d.id}:${k}`) && "lit", V.drag && V.drag.from === k && "lifted", V.drag && V.drag.to === k && k !== V.drag.from && "target", key && !faceOf(d, k).src && "bare"].filter(Boolean).join(" ");
}

// What Narrator reads for a control: its name, what it does and where it is.
export function saysOf(d, k) {
  const level = isButton(d, k) ? "" : levelText(d, k) || t("not_read");
  return [`${controlName(d, k)}: ${controlLabel(d, k).title || t("job.empty")}`, level, stateOf(d, k).waiting ? t("needs_calibration") : ""].filter(Boolean).join(", ");
}

function button(d, k, box, inner) {
  const at = `data-style="left:${box.x}px;top:${box.y}px;width:${box.w}px;height:${box.h}px"`;
  if (d.id === "look") return `<span class="${classesOf(d, k)}" ${at}>${inner()}</span>`;
  parts.set(k, inner);
  const picked = pickedOf(d);
  const key = isButton(d, k);
  return `<button type="button" class="${classesOf(d, k)}" id="ctl-${k}" data-action="select-control" data-control="${k}" aria-pressed="${picked === k}" aria-label="${escAttr(saysOf(d, k))}"${key ? "" : ` aria-keyshortcuts="Shift+ArrowLeft Shift+ArrowRight"`} tabindex="${V.arrange || picked === k || (picked === null && k === 0) ? 0 : -1}" ${at}>${inner()}</button>`;
}

// Draws one control again where it stands. Its label for Narrator waits until it rests.
export function redrawControl(d, k) {
  const el = document.getElementById(`ctl-${k}`);
  if (!el || !parts.has(k)) return;
  el.className = classesOf(d, k);
  el.innerHTML = parts.get(k)();
}

export function relabelControl(d, k) {
  const el = document.getElementById(`ctl-${k}`);
  if (el) el.setAttribute("aria-label", saysOf(d, k));
}

const polar = (c, r, deg) => [c + r * Math.sin((deg * Math.PI) / 180), c - r * Math.cos((deg * Math.PI) / 180)].map((n) => n.toFixed(2)).join(" ");
const arc = (c, r, from, to) => `M${polar(c, r, from)}A${r} ${r} 0 ${to - from > 180 ? 1 : 0} 1 ${polar(c, r, to)}`;

const tight = (size) => size < 62;

// A knob: ticks, a ring that fills with the level, the cap with its pointer and icon, the percent.
export function dial(d, k, size) {
  const s = stateOf(d, k);
  const small = size < 90;
  const c = size / 2;
  const ring = c - (small ? 8 : 13);
  const line = small ? 4 : 6;
  const cap = ring - (small ? 8 : 13);
  const to = -135 + (270 * Math.max(s.v, 0)) / 1023;
  let svg = "";
  if (!s.unknown) for (let i = 0; i <= 10; i++) svg += `<path class="tick" d="M${polar(c, ring + (small ? 4 : 6), -135 + 27 * i)}L${polar(c, ring + (small ? 7 : 11), -135 + 27 * i)}"/>`;
  svg += `<path class="ring${s.unknown ? " dash" : ""}" stroke-width="${line}" d="${arc(c, ring, -135, 135)}"${s.unknown ? ` pathLength="33" stroke-dasharray="1 1"` : ""}/>`;
  if (!s.unknown && s.v > 3) svg += `<path class="level" stroke-width="${line}" d="${arc(c, ring, -135, to)}"/>`;
  svg += `<circle class="cap" cx="${c}" cy="${c}" r="${cap}"/><circle class="shine" cx="${c}" cy="${c}" r="${cap - 0.5}"/>`;
  if (!s.unknown) svg += `<path class="pointer" stroke-width="${small ? 2.5 : 3.5}" d="M${polar(c, cap * 0.7, to)}L${polar(c, cap * 0.92, to)}"/>`;
  const f = faceOf(d, k);
  const px = Math.round(cap * (f.isApp ? 0.92 : small ? 0.86 : 0.9));
  const words = s.muted ? t("muted") : s.unknown ? "" : s.percent;
  // The percent sits in the ring's gap, or under it when the gap is too narrow.
  const at = Math.round(c + Math.max(ring * 0.9, cap + (small ? 10 : 13), tight(size) ? ring * 0.71 + line / 2 + 9 : 0));
  return (
    `<span class="dial" data-style="width:${size}px;height:${size}px"><svg width="${size}" height="${size}" viewBox="0 0 ${size} ${size}" aria-hidden="true">${svg}</svg>` +
    `<span class="dial-icon">${picture(f.src, px, f.isApp)}</span>` +
    (words ? `<span class="pct${tight(size) ? " small" : ""}" data-style="top:${at}px">${esc(words)}</span>` : "") + mark(d, k, c + cap * 0.72, c - cap * 0.72) + `</span>`
  );
}

// The orange mark of a control calibration has not found, or the green one of a control it has.
function mark(d, k, x, y) {
  const found = !!S.wizard && (S.wizard.found || []).includes(k);
  if (!found && !stateOf(d, k).waiting) return "";
  return `<span class="mark ${found ? "found" : ""}" data-style="left:${x}px;top:${y}px">${found ? icon("check", 12) : "!"}</span>`;
}

// A fader standing up: slot, level, ticks and the cap at its height; x is the slot's centre.
export function fader(d, k, box) {
  const s = stateOf(d, k);
  const { w, h, cap = 38, capH = 22 } = box;
  const c = w / 2;
  const at = Math.round((1 - (s.unknown ? 0.5 : s.v / 1023)) * h);
  let svg = "";
  for (let i = 0; i <= 10; i++) {
    const long = i % 5 === 0 ? 7 : 4, y = (h * i) / 10, off = cap / 2 - 5;
    svg += `<path class="tick" d="M${c - off} ${y}h${-long}M${c + off} ${y}h${long}"/>`;
  }
  svg += `<rect class="groove" x="${c - 4}" y="-4" width="8" height="${h + 8}" rx="4"/>`;
  if (!s.unknown) svg += `<path class="run" d="M${c} ${h}V${Math.min(at, h)}"/>`;
  svg += `<g transform="translate(${c} ${at})"><rect class="cap" x="${-cap / 2}" y="${-capH / 2}" width="${cap}" height="${capH}" rx="5"/><rect class="shine" x="${-cap / 2 + 0.5}" y="${-capH / 2 + 0.5}" width="${cap - 1}" height="${capH - 1}" rx="4.500"/><path class="grip-line" d="M${-cap * 0.28} 0h${cap * 0.56}"/></g>`;
  return `<span class="fader-art" data-style="left:${box.x}px;top:${box.y}px;width:${w}px;height:${h}px"><svg width="${w}" height="${h}" viewBox="0 0 ${w} ${h}" aria-hidden="true">${svg}</svg></span>`;
}

function label(w, box, size, lines, cls = "") {
  return `<span class="lab ${cls}${w.empty ? " empty" : ""}${size < 14 ? " small" : ""}" data-style="left:${box.x}px;top:${box.y}px;width:${box.w}px;--lines:${lines}">${esc(w.text).replaceAll("/", "/\u200b")}${w.more ? `<small>${esc(w.more)}</small>` : ""}</span>`;
}

const signPx = (h) => Math.min(Math.round(h * 0.6), 20);

// The mixer: eight strips of a knob, a light, a fader and four buttons, and eleven buttons under them.
function mixer(d, W, H) {
  const inner = { x: 14, y: 12, w: W - 28, h: H - 24 };
  const strip = inner.w / 8;
  const room = strip - 6;
  const line = (k) => { const w = wordsOf(d, k), n = isButton(d, k) ? 0 : jobsOf(d, k).length - 1; return { ...w, more: "", text: n > 0 ? `${w.text} +${n}` : w.text }; };
  const names = Array.from({ length: 16 }, (_, k) => line(k).text);
  const big = names.every((n) => linesOf(n, room, 14) <= 2);
  const px = big ? 14 : 12, lh = big ? 18 : 16;
  const most = (from) => Math.min(Math.max(...names.slice(from, from + 8).map((n) => linesOf(n, room, px) % 10)), big ? 2 : 3);
  const dialWords = most(8) * lh, faderWords = most(0) * lh;
  const pitch = inner.w / 11;
  const under = SMC_BOTTOM.map((b) => wordsOf(d, 128 + b.note).text);
  const keyWords = Math.min(Math.max(...under.map((n) => (n ? linesOf(n, pitch - 2, 12, 400) % 10 : 0))), 3) * 16;
  const low = strip < 84 ? 5 : 0;
  const fixed = 4 + dialWords + low + 12 + 18 + 18 + 8 + 24 + faderWords + 10;
  const scaleFor = (worded) => (inner.h - fixed - (worded ? keyWords + 4 : 0)) / 226;
  const worded = scaleFor(true) > 0.88;
  const s = Math.min(Math.max(scaleFor(worded), 0.7), 1.7);
  const size = Math.round(Math.min(74 * s, strip * 0.74));
  const keyH = Math.round(Math.min(30 * s, 46)), bottomH = Math.round(Math.min(32 * s, 42));
  const cap = Math.min(38, strip * 0.31), zone = cap + 6, gap = strip < 112 ? 8 : 12;
  const keyW = Math.round(Math.min(strip * 0.44, 58, strip - 6 - zone - gap - 8));
  const loose = Math.max(inner.h - fixed - (worded ? keyWords + 4 : 0) - size - keyH * 4 - bottomH, 0) / 3;
  const top = inner.y + loose / 2;
  const strips = top + size + 4 + low + dialWords + 12 + loose;
  const foot = strips + keyH * 4 + 18 + 8;
  let out = "";
  for (let i = 0; i < 8; i++) {
    const x = inner.x + i * strip;
    const mid = x + strip / 2;
    out += button(d, 8 + i, { x: x + 3, y: top - 6, w: strip - 6, h: size + low + dialWords + 14 }, () => `<span class="art" data-style="left:${(strip - 6 - size) / 2}px;top:6px">${dial(d, 8 + i, size)}</span>` + label(line(8 + i), { x: 0, y: size + low + 9, w: strip - 6 }, px, dialWords / lh));
    const left = mid - (zone + gap + keyW) / 2 - x - 3;
    const h = keyH * 4 + 18 - 40;
    out += button(d, i, { x: x + 3, y: strips - 6, w: strip - 6, h: keyH * 4 + 18 + 8 + 24 + faderWords + 12 }, () => {
      const f = faceOf(d, i);
      return (
        `<span class="led" data-style="left:${left + zone / 2}px;top:9px"></span>` + fader(d, i, { x: left, y: 32, w: zone, h, cap }) +
        `<span class="read" data-style="top:${foot - strips + 6}px">${picture(f.src, 20, f.isApp)}<span class="pct${big ? "" : " small"}">${esc(levelText(d, i))}</span></span>` + label(line(i), { x: 0, y: foot - strips + 30, w: strip - 6 }, px, faderWords / lh)
      );
    });
    STRIP_ROWS.forEach(([first, letter], r) => {
      const k = 128 + first + i;
      const own = letter ? `<b class="own">${letter}</b>` : `<i class="own sq"></i>`;
      out += button(d, k, { x: x + 3 + left + zone + gap, y: strips + r * (keyH + 6), w: keyW, h: keyH }, () => {
        const f = faceOf(d, k);
        return `<span class="face">${f.src && keyW < 40 ? "" : own}${f.src ? picture(f.src, Math.min(signPx(keyH), keyW < 40 ? keyW - 6 : 18), f.isApp) : ""}</span>`;
      });
    });
  }
  const y = inner.y + inner.h - bottomH - (worded && keyWords ? keyWords + 4 : 0);
  SMC_BOTTOM.forEach((b, i) => {
    const k = 128 + b.note;
    const w = pitch - 8;
    out += button(d, k, { x: inner.x + i * pitch + 4, y, w, h: bottomH }, () => {
      const f = faceOf(d, k);
      return `<span class="face">${f.src && w < 50 ? "" : `<span class="own">${smcButtonIcon(k)}</span>`}${f.src ? picture(f.src, Math.min(signPx(bottomH), 18), f.isApp) : ""}</span>` + (worded ? label(wordsOf(d, k), { x: -4, y: bottomH + 4, w: pitch }, 12, keyWords / 16 || 1, "plain") : "");
    });
  });
  return out;
}

const SHAPE = { knob: 116, fader: 172, button: 72 };
const GAP = 14, EMPTY = () => ({ text: t("job.empty"), empty: true });

// Any other board, in the rows it is arranged in. Words stand under the controls; from three rows on
// they stand beside them when that lets the controls be clearly larger.
function rows(d, W, H) {
  const list = boardLayout(d);
  const inner = { x: 20, y: 16, w: W - 40, h: H - 32 };
  const kind = (k) => kindOf(d, k);
  const heights = list.map((r) => Math.max(...r.map((k) => SHAPE[kind(k)])));
  const drawn = heights.reduce((a, b) => a + b, 0);
  const says = (k) => { const w = wordsOf(d, k); return kind(k) === "button" && !w.text && d.id !== "look" ? EMPTY() : w; };
  const common = Math.min(inner.w / Math.max(...list.map((r) => r.length)), 240);
  const cellOf = (r, beside) => (beside ? Math.min(inner.w / r.length, 240) : common);
  // How wide a control's art may be, and its words beside it.
  const artOf = (k, w, s) => (kind(k) === "button" ? Math.min(72 * s + 8, w * 0.43) : Math.min(kind(k) === "fader" ? 60 : 116 * s, w * 0.56));
  const plan = (beside) => {
    const fixedFor = (words) => (beside ? 24 * list.length - 8 : words.reduce((a, b) => a + b + 20, 0) + GAP * (list.length - 1));
    const guess = Math.min(Math.max((inner.h - 24 * list.length + 8) / drawn, 0.5), 1.35);
    const room = (r, k) => (beside ? cellOf(r, true) - 10 - artOf(k, cellOf(r, true) - 10, guess) - 14 : common - 14);
    const px = list.every((r) => r.every((k) => linesOf(says(k).text || "x", room(r, k), 14) <= 2)) ? 14 : 12, lh = px === 14 ? 18 : 16;
    const words = list.map((r) => Math.max(...r.map((k) => { const w = says(k); return Math.min(linesOf(w.text || "x", room(r, k), px) % 10, 2) * lh + (w.more ? 16 : 0); })));
    const fixed = fixedFor(words);
    const s = Math.min(Math.max((inner.h - fixed) / drawn, 0.5), beside ? 1.35 : 1.5);
    return { beside, px, lh, words, fixed, s, size: Math.min(...list.flatMap((r) => r.filter((k) => kind(k) !== "button").map((k) => (kind(k) === "fader" ? 172 * s : Math.min(116 * s, beside ? artOf(k, cellOf(r, true) - 10, s) : common - 14))))) };
  };
  const under = plan(false), side = plan(true);
  const { beside, px, lh, words, fixed, s } = list.length > 2 && inner.w / Math.max(...list.map((r) => r.length)) >= 150 && side.size > under.size * 1.15 ? side : under;
  let y = inner.y + Math.max(0, (inner.h - drawn * s - fixed) / 2);
  let out = "";
  list.forEach((row, r) => {
    const h = heights[r] * s;
    const cell = cellOf(row, beside);
    const left = inner.x + (inner.w - cell * row.length) / 2;
    const box = beside ? h + 16 : h + 20 + words[r];
    row.forEach((k, i) => {
      const w = cell - 10;
      const wide = beside ? artOf(k, w, s) + 8 : w;
      const content = () => {
        const face = faceOf(d, k), lw = { ...says(k) };
        if (lw.more && textWidth(lw.more, 12, 400) > (beside ? w - wide - 10 : w - 4)) lw.more = "+1";
        const pct = levelText(d, k);
        const tall = Math.min(linesOf(lw.text || "x", w - wide - 10, px) % 10, 2) * lh + (lw.more ? 16 : 0);
        const read = (x, top, width, side) => `<span class="read${side ? " start" : ""}" data-style="left:${x}px;top:${top}px;width:${width}px">${picture(face.src, 20, face.isApp)}<span class="pct">${esc(pct)}</span></span>`;
        let art, up = 0;
        if (kind(k) === "knob") {
          const size = Math.round(Math.min(116 * s, wide - 4));
          art = `<span class="art" data-style="left:${(wide - size) / 2}px;top:${8 + (h - size) / 2}px">${dial(d, k, size)}</span>`;
        } else if (kind(k) === "fader") {
          const len = 172 * s - (beside ? 26 : 48), z = 56, top = 8 + (beside ? 13 : 18) + (h - 172 * s) / 2;
          const reads = !!(pct || face.src);
          if (beside && reads) up = 26;
          art = fader(d, k, { x: wide / 2 - z / 2, y: top, w: z, h: len, cap: 46, capH: 26 }) + (!reads ? "" : beside ? read(wide + 6, 8 + h / 2 - (tall + 26) / 2, w - wide - 10, true) : read(0, top + len + 16, wide)) + mark(d, k, wide / 2 + 28, 14);
        } else {
          const size = Math.round(Math.min(72 * s - 4, wide - 14));
          art = `<span class="face big" data-style="left:${(wide - size) / 2}px;top:${8 + (h - size) / 2}px;width:${size}px;height:${size}px">${picture(face.src, Math.round(size * (face.isApp ? 0.46 : 0.42)), face.isApp)}</span>` + mark(d, k, wide / 2 + size / 2 - 2, 10 + (h - size) / 2);
        }
        const text = beside ? label(lw, { x: wide + 6, y: 8 + h / 2 - (tall + up) / 2 + up, w: w - wide - 10 }, px, 2 + (lw.more ? 1 : 0), "beside") : label(lw, { x: 2, y: h + 14, w: w - 4 }, px, 2 + (lw.more ? 1 : 0));
        return art + text;
      };
      out += button(d, k, { x: left + i * cell + 5, y: y - 2, w, h: box }, content);
    });
    y += beside ? h + 24 : h + 20 + words[r] + GAP;
  });
  return out;
}

export function stage(d, w, h) {
  if (d.id !== "look") parts.clear();
  if (!isSMC(d) && !d.controls.length) return "";
  return isSMC(d) ? mixer(d, w, h) : rows(d, w, h);
}

// The board in miniature, for its button in the header.
export function mini(d) {
  if (!isSMC(d) && !d.controls.length) return "";
  let s = "";
  if (isSMC(d)) {
    for (let i = 0; i < 8; i++) {
      const x = 4 + i * 5.7;
      s += `<circle cx="${x}" cy="4.500" r="1.900"/><path class="ln" d="M${x} 10v15"/><rect x="${x - 2}" y="${12 + ((i * 5) % 9)}" width="4" height="3" rx="1"/>`;
    }
    s += `<path class="ln" stroke-dasharray="2.500 2" d="M3 31h42"/>`;
  } else {
    const list = boardLayout(d).slice(0, 3);
    const tall = list.map((r) => (r.some((k) => kindOf(d, k) === "fader") ? 15 : 8));
    const total = tall.reduce((a, b) => a + b, 0) + 3 * (list.length - 1);
    let y = (34 - total) / 2;
    list.forEach((r, n) => {
      const pitch = Math.min(9, 46 / r.length);
      r.forEach((k, i) => {
        const x = 24 + (i - (r.length - 1) / 2) * pitch, c = y + tall[n] / 2, kind = kindOf(d, k);
        if (kind === "fader") s += `<path class="ln" d="M${x} ${y}v15"/><rect x="${x - 2.500}" y="${y + 3 + ((i * 4) % 7)}" width="5" height="3.500" rx="1"/>`;
        else if (kind === "button") s += `<rect x="${x - 2.800}" y="${c - 2.800}" width="5.600" height="5.600" rx="1.300"/>`;
        else s += `<circle cx="${x}" cy="${c}" r="3"/>`;
      });
      y += tall[n] + 3;
    });
  }
  return `<svg class="mini" width="48" height="34" viewBox="0 0 48 34" aria-hidden="true">${s}</svg>`;
}
