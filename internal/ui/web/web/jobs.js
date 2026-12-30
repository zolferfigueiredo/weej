import { connect, send, t } from "./bridge.js";
import { sectionHead, shownSections, toggleFold } from "./sections.js";

// The job menu, in its own popup window. Settings builds the list and gets every tick back.

const root = document.getElementById("root");
let knob = 0;
let sections = []; // [{ id, title, items: [{ job, title, icon, badge, checked, id }], other }]

function esc(s) {
  return String(s == null ? "" : s).replace(
    /[&<>"']/g,
    (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c])
  );
}

function item(entry) {
  const badge = entry.badge ? `<span class="badge">${esc(t("experimental"))}</span>` : "";
  return `<label class="popover-item" for="${entry.id}">
    <input class="chk" type="checkbox" id="${entry.id}"${entry.checked ? " checked" : ""} />
    <img src="${esc(entry.icon)}" alt="" />
    <span data-style="flex:1 1 auto;">${esc(entry.title)}</span>
    ${badge}
  </label>`;
}

const search = () => document.getElementById("pick-search");

function render() {
  const label = esc(t("picks.search"));
  root.innerHTML = `<div class="popover-search"><input class="input" id="pick-search" type="search" placeholder="${label}" aria-label="${label}" autocomplete="off" spellcheck="false" /></div><div id="list"></div>`;
  renderList();
}

// The list alone, so the search box keeps its caret.
function renderList() {
  const query = search().value;
  const shown = shownSections(sections, query);
  const other = `<button class="popover-item" type="button" data-action="pick-app">${esc(t("other"))}</button>`;
  let html = "";
  if (!query.trim()) html = `<button class="popover-item" type="button" data-action="clear">${esc(t("clear"))}</button><div class="popover-sep"></div>`;
  else if (!shown.length) html = `<div class="popover-header">${esc(t("picks.none"))}</div>`;
  for (const section of shown) {
    html += sectionHead(section, esc(section.title), "popover-header");
    if (!section.open) continue;
    html += section.items.map(item).join("");
    if (section.other && !section.searching) html += other;
  }
  if (query.trim() && sections.some((section) => section.other)) html += other;
  document.getElementById("list").innerHTML = html;
}

function sendHeight() {
  const height = root.getBoundingClientRect().height * (window.devicePixelRatio || 1);
  send({ type: "menuReady", height: Math.ceil(height) });
}

root.addEventListener("input", (e) => {
  if (e.target.id !== "pick-search") return;
  renderList();
  window.scrollTo(0, 0);
});

root.addEventListener("change", (e) => {
  const el = e.target;
  if (!el.matches("input.chk")) return;
  const entry = sections.flatMap((section) => section.items).find((i) => i.id === el.id);
  entry.checked = el.checked;
  send({ type: "toggle", job: entry.job, checked: el.checked });
});

root.addEventListener("click", (e) => {
  const target = e.target.closest("[data-action]");
  if (!target) return;
  if (target.dataset.action === "clear") {
    for (const section of sections) for (const entry of section.items) entry.checked = false;
    root.querySelectorAll("input.chk").forEach((el) => (el.checked = false));
    send({ type: "clear" });
  } else if (target.dataset.action === "fold") {
    toggleFold(target.dataset.section);
    renderList();
    document.getElementById(target.id).focus({ preventScroll: true });
    sendHeight();
  } else if (target.dataset.action === "pick-app") {
    send({ type: "pickApp", knob });
  }
});

window.addEventListener("keydown", (e) => {
  if (e.key !== "Escape" || e.isComposing) return;
  if (search() && search().value) {
    e.preventDefault();
    search().value = "";
    renderList();
  } else {
    send({ type: "close" });
  }
});

// Go shows the popup only once it hears back how tall this knob's list is.
function onMessage(msg) {
  if (msg.type === "menu") {
    knob = msg.knob;
    sections = (msg.model && msg.model.sections) || [];
    sections.forEach((section, s) => section.items.forEach((entry, i) => (entry.id = `job-${s}-${i}`)));
    render();
    window.scrollTo(0, 0);
    search().focus({ preventScroll: true });
    sendHeight();
  } else if (msg.type === "strings") {
    render();
  }
}

connect("root", onMessage);
