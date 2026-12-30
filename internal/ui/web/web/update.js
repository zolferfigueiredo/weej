import { connect, currentLang, send, t } from "./bridge.js";

const iconEl = document.getElementById("icon");
const headingEl = document.getElementById("heading");
const statusEl = document.getElementById("status");
const barEl = document.getElementById("bar");
const barFillEl = barEl.querySelector("span");
const notesEl = document.getElementById("notes");
const buttonsEl = document.getElementById("buttons");
const updateBtn = document.getElementById("btn-update");
const laterBtn = document.getElementById("btn-later");

// The day as written in the file, read and shown in UTC so no time zone moves it a day.
function day(date) {
  const d = new Date(date + "T00:00:00Z");
  return isNaN(d) ? "" : d.toLocaleDateString(currentLang(), { dateStyle: "long", timeZone: "UTC" });
}

function el(tag, className, text) {
  const e = document.createElement(tag);
  if (className) e.className = className;
  if (text) e.textContent = text;
  return e;
}

// What's new in each version, newest first. Drawn again only when it differs, so the notes stay where
// they were scrolled to while an update goes on.
let shownNotes = "";
function showNotes(notes) {
  const key = currentLang() + JSON.stringify(notes || []);
  if (key === shownNotes) return;
  shownNotes = key;
  notesEl.replaceChildren(
    ...(notes || []).map((note) => {
      const section = el("section", "update-note");
      const title = el("h2");
      title.append(el("span", "", t("version", { version: note.version })), el("span", "update-note-date", day(note.date || "")));
      const list = el("ul");
      note.lines.forEach((line) => list.append(el("li", "", line)));
      section.append(title, list);
      return section;
    })
  );
  notesEl.hidden = notesEl.childElementCount === 0;
}

// Before an update: what's new in each version since this one, and the choice.
function ask(a) {
  headingEl.textContent = t("available", { version: a.version });
  statusEl.textContent = t("update_question", { version: a.installed });
  barEl.hidden = true;
  showNotes(a.notes);
  updateBtn.textContent = t("update_now");
  laterBtn.textContent = t("later");
  buttonsEl.hidden = false;
  updateBtn.focus();
}

// After an update that installed on its own: what it brought.
function updated(u) {
  headingEl.textContent = t("update_complete");
  statusEl.textContent = t("now_using", { version: u.version });
  statusEl.classList.add("wrap");
  barEl.hidden = true;
  showNotes(u.notes);
  updateBtn.hidden = true;
  laterBtn.textContent = t("ok");
  laterBtn.classList.add("btn-primary");
  buttonsEl.hidden = false;
  laterBtn.focus();
}

updateBtn.addEventListener("click", () => send({ type: "update" }));
laterBtn.addEventListener("click", () => send({ type: "later" }));
document.addEventListener("keydown", (e) => {
  if (e.key === "Escape" && !buttonsEl.hidden) send({ type: "later" });
});

// WeeJ restarts into the new version on its own once it is installed, which closes this window.
// Another language comes as strings, with what the window says in it.
function onMessage(msg) {
  if (msg.type === "init" || msg.type === "strings") {
    if (msg.icon) iconEl.src = msg.icon;
    if (msg.ask) ask(msg.ask);
    if (msg.updated) updated(msg.updated);
  } else if (msg.type === "update") {
    showNotes(msg.notes);
    buttonsEl.hidden = true;
    barEl.hidden = false;
    headingEl.textContent = msg.heading || "";
    statusEl.textContent = msg.status || "";
    statusEl.title = msg.status || "";
    if (msg.done) {
      barEl.classList.remove("indeterminate");
      barFillEl.style.transform = "scaleX(1)";
    } else {
      barEl.classList.add("indeterminate");
      barFillEl.style.transform = "";
    }
  }
}

connect("root", onMessage);
