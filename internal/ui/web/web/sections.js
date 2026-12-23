// The sections of the lists of what a control can do, beside the drawing and in the popup menu:
// folding them, and searching what they hold.

const FOLDED = "folded-sections";

// Settings and the popup are pages of one origin, so what is folded in one is in the other too.
function foldedSections() {
  try {
    const ids = JSON.parse(localStorage.getItem(FOLDED));
    return Array.isArray(ids) ? ids : [];
  } catch {
    return [];
  }
}

export function toggleFold(id) {
  const folded = foldedSections();
  const next = folded.includes(id) ? folded.filter((f) => f !== id) : [...folded, id];
  localStorage.setItem(FOLDED, JSON.stringify(next));
}

// Lower case, with no accents or signs such as ®.
export function plain(s) {
  return s.normalize("NFD").replace(/[\p{M}®™©]/gu, "").toLowerCase();
}

export function wordsOf(s) {
  return s.match(/[\p{L}\p{N}]+/gu) || [];
}

// What to draw of sections, each { id, title, items } with items of { title, checked }: a search
// opens every section and drops the ones with nothing found. A section's own name finds all of it.
export function shownSections(sections, query) {
  const typed = wordsOf(plain(query));
  const folded = foldedSections();
  return sections
    .map((section) => {
      if (!typed.length) return { ...section, open: !folded.includes(section.id), searching: false };
      const items = section.items.filter((item) => {
        const text = plain(`${section.title} ${item.title}`);
        return typed.every((word) => text.includes(word));
      });
      return { ...section, items, open: true, searching: true };
    })
    .filter((section) => !section.searching || section.items.length);
}

// A section's heading, with how many of its items are ticked while it is folded. title is HTML.
export function sectionHead(section, title, className) {
  if (section.searching) return `<div class="${className}">${title}</div>`;
  const ticked = section.items.filter((item) => item.checked).length;
  return `<button class="${className} fold" type="button" id="fold-${section.id}" data-action="fold" data-section="${section.id}" aria-expanded="${section.open}"><svg class="fold-icon" viewBox="0 0 12 12" aria-hidden="true"><path d="M3 4.5 6 7.5 9 4.5" /></svg><span>${title}</span>${!section.open && ticked ? `<span class="fold-count">${ticked}</span>` : ""}</button>`;
}
