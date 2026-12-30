// The M-VAVE SMC-Mixer's controls: their places, names and signs. Control ids are core's
// (internal/core/smc.go): fader i is i, its knob 8+i, and a button is 128 plus the note it sends
// in DAW mode.

// M, S, R and Square, from top to bottom beside each fader, by the first note of each row.
export const STRIP_ROWS = [[16, "M"], [8, "S"], [0, "R"], [24, ""]];

// Left to right, as core's smcBottomNotes.
export const SMC_BOTTOM = [
  { note: 94, icon: "play", name: "action.play" },
  { note: 93, icon: "pause", name: "action.pause" },
  { note: 95, icon: "record", name: "smc.record" },
  { note: 91, icon: "previous", name: "action.previous_track" },
  { note: 92, icon: "next", name: "action.next_track" },
  { note: 46, icon: "bankLeft", name: "smc.bank_left" },
  { note: 47, icon: "bankRight", name: "smc.bank_right" },
  { note: 96, icon: "up", name: "smc.up" },
  { note: 97, icon: "down", name: "smc.down" },
  { note: 98, icon: "left", name: "smc.left" },
  { note: 99, icon: "right", name: "smc.right" },
];

const ICONS = {
  play: `<path class="icon" d="M-0.9 -1.2L1.2 0L-0.9 1.2Z"/>`,
  pause: `<path class="icon" d="M-1 -1.1h0.75v2.2h-0.75zM0.25 -1.1h0.75v2.2h-0.75z"/>`,
  record: `<circle class="icon" r="1.1"/>`,
  previous: `<path class="icon" d="M-1.3 -1.1h0.55v2.2h-0.55zM1.3 -1.1L-0.6 0L1.3 1.1Z"/>`,
  next: `<path class="icon" d="M0.75 -1.1h0.55v2.2h-0.55zM-1.3 -1.1L0.6 0L-1.3 1.1Z"/>`,
  bankLeft: `<path class="icon-line" d="M-0.1 -1.1L-1.2 0L-0.1 1.1M1.2 -1.1L0.1 0L1.2 1.1"/>`,
  bankRight: `<path class="icon-line" d="M0.1 -1.1L1.2 0L0.1 1.1M-1.2 -1.1L-0.1 0L-1.2 1.1"/>`,
  up: `<path class="icon" d="M0 -1L1.15 0.9H-1.15Z"/>`,
  down: `<path class="icon" d="M0 1L1.15 -0.9H-1.15Z"/>`,
  left: `<path class="icon" d="M-1 0L0.9 -1.15V1.15Z"/>`,
  right: `<path class="icon" d="M1 0L-0.9 -1.15V1.15Z"/>`,
};

// The name a control goes by, as the panel heads it and a mute names it.
export function smcControlName(id, t) {
  if (id < 8) return t("mixer.fader", { n: String(id + 1) });
  if (id < 16) return t("mixer.knob", { n: String(id - 7) });
  const note = id - 128;
  if (note >= 0 && note < 32) {
    const n = String((note % 8) + 1);
    const [, letter] = STRIP_ROWS.find(([first]) => note >= first && note < first + 8);
    return letter ? letter + n : t("smc.square", { n });
  }
  const bottom = SMC_BOTTOM.find((b) => b.note === note);
  return bottom ? t(bottom.name) : String(id);
}

export function smcButtonIcon(id) {
  const bottom = SMC_BOTTOM.find((b) => b.note === id - 128);
  return bottom ? `<svg class="head-icon" viewBox="-1.6 -1.6 3.2 3.2" aria-hidden="true">${ICONS[bottom.icon]}</svg>` : "";
}
