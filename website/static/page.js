// The box on the start page, and the copy buttons.
import { explain, prepare } from "./search.js";

const ADD = "https://github.com/ultradevx/oopsdex/issues/new/choose";

// node makes an element. Text from outside is always text here, never HTML.
function node(tag, props, ...children) {
  const el = Object.assign(document.createElement(tag), props);
  el.append(...children);
  return el;
}

// Examples of risky code have no button, so nobody copies one by accident.
for (const box of document.querySelectorAll(".code:not(.sample)")) {
  const button = node("button", { type: "button", className: "copy", textContent: "Copy" });
  button.addEventListener("click", async () => {
    try {
      await navigator.clipboard.writeText(box.querySelector("code").textContent);
      button.textContent = "Copied";
    } catch {
      button.textContent = "Not allowed";
    }
    setTimeout(() => (button.textContent = "Copy"), 2000);
  });
  box.append(button);
}

// The system of this computer comes first. On a phone, own is empty.
const computer = navigator.userAgentData?.platform ?? navigator.platform;
const own = /^Win/.test(computer) ? "windows" : /^mac/i.test(computer) && navigator.maxTouchPoints < 2 ? "macos"
  : /^Linux (x86|aarch)|^Linux$/.test(computer) && !/Android/.test(navigator.userAgent) ? "linux" : "";

// On the start page, its link becomes a download.
const get = document.querySelector(`.get [data-system="${own}"]`);
if (get) {
  const next = document.querySelector(".next");
  next.querySelector("a").href = get.href;
  next.hidden = false;
  get.href = get.dataset.file;
  get.querySelector("span").prepend("Download for ");
  get.querySelector("span").append(node("small", {}, get.dataset.label));
  get.classList.add("own");
  get.parentElement.prepend(get);
}

// The install page shows one system. A link like install/#macos chooses it.
const systems = [...document.querySelectorAll(".choose input")];
function choose(name) {
  for (const input of systems) if (input.value === name) input.checked = true;
}
choose(own);
choose(location.hash.slice(1));
addEventListener("hashchange", () => choose(location.hash.slice(1)));

// loadSearch gets all errors and security checks, the first time that somebody searches.
let loading;
function loadSearch() {
  loading ??= (async () => {
    const response = await fetch(new URL("search.json", import.meta.url));
    if (!response.ok) throw new Error(`status ${response.status}`);
    const { errors, similar, similarInAll } = prepare(await response.json());
    return {
      explain: (text) => explain(text, errors),
      // A few words can also be about security. An error message is only about an error.
      similar: (text) => {
        const few = text.trim().split(/\s+/).length <= 4 && explain(text, []).unknown.length === 0;
        return few ? similarInAll(text) : similar(text);
      },
    };
  })();
  loading.catch(() => { loading = undefined; }); // so that the next search tries again
  return loading;
}

// results makes the list of what a search found.
const HOME = new URL(".", import.meta.url);
const results = (entries) => entries.map((entry) => node("li", {}, node("a", { href: new URL(`${entry.id}/`, HOME).href },
  node("strong", {}, entry.title), " ", node("small", {}, entry.labels), node("code", {}, entry.found[0]))));

// lookUp searches a text. It returns what to say, the entries, the only entry if it is a
// sure one, and the mood of Oopsie. While somebody types, it doesn't complain about half a
// message.
async function lookUp(text, typing) {
  let search;
  try {
    search = await loadSearch();
  } catch {
    return { words: typing ? [] : ["The errors couldn't be loaded. Check your connection and try again."], entries: [] };
  }
  const known = search.explain(text).findings.map(({ entry }) => entry);
  if (known.length === 1) return { words: ["Found it:"], entries: known, sure: known[0], mood: "found" };
  if (known.length) return { words: [`Found ${known.length} errors. Start with the first one:`], entries: known, mood: "found" };
  const similar = search.similar(text);
  if (similar.length) return { words: [similar.length === 1 ? "This looks similar:" : "These look similar:"], entries: similar, mood: "similar" };
  if (typing) return { words: [], entries: [] };
  return {
    words: ["Oopsdex doesn't know this error yet. Did you paste the whole message? If you solve it, please ",
      node("a", { href: ADD }, "tell us how"), ", so the next person finds it here."],
    entries: [],
    mood: "unknown",
  };
}

// The search at the top of the other pages works like the box on the start page.
const quick = document.querySelector(".quick");
if (quick) {
  const text = quick.querySelector("textarea");
  const hits = quick.querySelector(".hits");
  const [headline, list] = hits.children;
  let wait;
  const search = async (typing) => {
    const value = text.value;
    const { words, entries, sure } = value.trim() ? await lookUp(value, typing) : { words: [], entries: [] };
    if (text.value !== value) return; // somebody went on typing
    headline.replaceChildren(...words);
    list.replaceChildren(...results(entries));
    hits.hidden = words.length === 0;
    return sure;
  };
  text.addEventListener("focus", () => {
    loadSearch().catch(() => {});
    hits.hidden = headline.childNodes.length === 0;
  });
  text.addEventListener("input", () => {
    clearTimeout(wait);
    wait = setTimeout(() => search(true), 150);
  });
  quick.addEventListener("submit", async (event) => {
    event.preventDefault();
    clearTimeout(wait);
    const sure = await search(false);
    if (sure) location.href = new URL(`${sure.id}/`, HOME).href;
    else list.querySelector("a")?.focus();
  });
  quick.addEventListener("keydown", (event) => {
    if (event.key === "Enter" && event.target === text && !event.isComposing) {
      event.preventDefault();
      quick.requestSubmit();
    } else if (event.key === "Escape") {
      text.focus();
      hits.hidden = true;
    }
  });
  addEventListener("pointerdown", (event) => {
    if (!quick.contains(event.target)) hits.hidden = true;
  });
  quick.addEventListener("focusout", (event) => {
    if (event.relatedTarget && !quick.contains(event.relatedTarget)) hits.hidden = true;
  });
  quick.hidden = false;
}

// The key / jumps into the search of every page.
addEventListener("keydown", (event) => {
  if (event.key !== "/" || event.ctrlKey || event.metaKey || event.altKey || event.target.closest?.("input, textarea")) return;
  event.preventDefault();
  document.querySelector("#quick, #find, #text")?.focus();
});

// The lists: the address says which language is shown (#php) or what is searched (?find=port),
// so links and the back button work.
const find = document.getElementById("find");
if (find) {
  const lists = document.querySelector(".lists");
  const languages = [...lists.querySelectorAll("nav a")];
  const sections = [...lists.querySelectorAll("section")];
  const found = document.getElementById("found");

  const show = () => {
    const words = find.value.toLowerCase().split(/\s+/).filter(Boolean);
    lists.classList.toggle("searching", words.length > 0);
    let count = 0;
    for (const section of sections) {
      let hits = 0;
      for (const item of section.querySelectorAll("li")) {
        const folders = item.firstElementChild.getAttribute("href").split("/").slice(2).join(" "); // like "php laravel …"
        const text = `${section.firstElementChild.textContent} ${folders} ${item.textContent}`.toLowerCase();
        item.hidden = !words.every((word) => text.includes(word));
        if (!item.hidden) hits++;
      }
      section.hidden = hits === 0;
      count += hits;
    }
    const chosen = sections.some((section) => `#${section.id}` === location.hash) ? location.hash : `#${sections[0].id}`;
    for (const link of languages) {
      if (!words.length && link.hash === chosen) link.setAttribute("aria-current", "true");
      else link.removeAttribute("aria-current");
    }
    // On a phone, the languages are one row. The chosen one must be in sight.
    const row = languages[0].parentElement;
    const current = row.querySelector("[aria-current]");
    if (current && row.scrollWidth > row.clientWidth) row.scrollLeft = current.offsetLeft - row.clientWidth / 3;
    if (!words.length) found.replaceChildren();
    else if (count) found.replaceChildren(`${count} found in all languages`);
    else {
      found.replaceChildren("Nothing found. Try one word less, ", node("a", { href: document.querySelector(".brand").href }, "paste the whole error"),
        ", or ", node("a", { href: ADD }, "tell us about it"), ".");
      showSimilar(find.value);
    }
  };

  // No entry has all the words, but maybe one looks similar.
  const showSimilar = async (value) => {
    const search = await loadSearch().catch(() => null);
    if (!search || find.value !== value) return; // somebody went on typing
    let count = 0;
    for (const entry of search.similar(value)) {
      const item = lists.querySelector(`a[href$="/${entry.id}/"]`)?.parentElement;
      if (!item) continue; // it is in the other list
      item.hidden = false;
      item.closest("section").hidden = false;
      count++;
    }
    if (count) found.replaceChildren(count === 1 ? "No exact match, but this looks similar:" : "No exact match, but these look similar:");
  };

  find.value = new URLSearchParams(location.search).get("find") ?? "";
  find.addEventListener("input", () => {
    const query = find.value.trim() ? `?${new URLSearchParams({ find: find.value.trim() })}` : "";
    history.replaceState(null, "", location.pathname + query + location.hash);
    show();
  });
  // Choosing a language ends the search.
  for (const link of languages) {
    link.addEventListener("click", () => {
      find.value = "";
      history.replaceState(null, "", location.pathname + location.hash);
      show();
    });
  }
  addEventListener("hashchange", show);
  find.parentElement.hidden = false;
  show();
}

// The most of a file that is read. New errors are at the end of a log.
const MAX_FILE = 5 * 1024 * 1024;

// readLog returns the text of a file, and whether it is only the end of a huge one. The text
// is empty for a picture or another file that nobody can read.
async function readLog(file) {
  let start = Math.max(0, file.size - MAX_FILE);
  start -= start % 2; // so no UTF-16 character is cut in half
  // Two marker bytes at the start say that a file is UTF-16. ">" writes that in Windows PowerShell.
  const [first, second] = new Uint8Array(await file.slice(0, 2).arrayBuffer());
  const encoding = first === 0xff && second === 0xfe ? "utf-16le" : first === 0xfe && second === 0xff ? "utf-16be" : "utf-8";
  const text = new TextDecoder(encoding).decode(await file.slice(start).arrayBuffer());
  const sample = text.slice(0, 65536);
  const strange = sample.match(/[\0-\x08\x0e-\x1a\x1c-\x1f\ufffd]/g)?.length ?? 0;
  return { text: strange > sample.length / 10 ? "" : text, cut: start > 0 };
}

const form = document.getElementById("search");
if (form) {
  const text = document.getElementById("text");
  const result = document.getElementById("result");
  const [headline, list] = result.children;

  // Oopsie looks at the mouse, at the text while somebody types, and at the result.
  const face = document.querySelector(".face");
  const look = (x, y) => {
    face.style.setProperty("--x", x);
    face.style.setProperty("--y", y);
  };
  const eyes = { found: [0, 0.62], similar: [0.6, 0.5], unknown: [0, 0.2] };

  const show = (words, entries = [], mood = "") => {
    if (mood && mood !== face.dataset.mood) look(...eyes[mood]);
    face.dataset.mood = mood;
    headline.replaceChildren(...words);
    list.replaceChildren(...results(entries));
    result.hidden = words.length === 0;
  };

  const search = async (typing) => {
    const { words, entries, sure, mood } = await lookUp(text.value, typing);
    show(words, entries, mood);
    return sure;
  };

  // openFile looks for errors in a log file. Like the text in the box, it stays in the browser.
  let wait;
  let opened = 0;
  const openFile = async (file, note = "") => {
    const mine = ++opened;
    const say = (words, entries, mood) => {
      if (mine === opened) show(words, entries, mood); // or somebody went on with something else
    };
    clearTimeout(wait);
    const name = file.name;
    let log, search;
    try {
      log = await readLog(file);
    } catch {
      return say([`${note}${name} couldn't be read. You can also paste the error into the box.`]);
    }
    if (!file.size) return say([`${note}${name} is empty, or it is a folder. Open a log file.`]);
    if (!log.text) return say([`${note}${name} doesn't look like text. Open a log file, or paste the error into the box.`]);
    try {
      search = await loadSearch();
    } catch {
      return say(["The errors couldn't be loaded. Check your connection and try again."]);
    }
    if (log.cut) note += `Only the last ${MAX_FILE >> 20} MB of this file were read. `;
    const known = search.explain(log.text).findings.map(({ entry }) => entry);
    const similar = known.length ? [] : search.similar(log.text);
    if (known.length === 1) say([`${note}Found it in ${name}:`], known, "found");
    else if (known.length) say([`${note}Found ${known.length} errors in ${name}. Start with the first one:`], known, "found");
    else if (similar.length) say([`${note}Found no known error in ${name}, but ${similar.length === 1 ? "this looks" : "these look"} similar:`], similar, "similar");
    else {
      say([`${note}Found no known error in ${name}. If it has one and you solve it, please `,
        node("a", { href: ADD }, "tell us how"), ", so the next person finds it here."], [], "unknown");
    }
    if (mine === opened) list.querySelector("a")?.focus();
  };

  // The button is for people without a mouse and on phones.
  const file = document.getElementById("file");
  const open = document.getElementById("open");
  open.addEventListener("click", () => file.click());
  file.addEventListener("change", () => {
    if (file.files[0]) openFile(file.files[0]);
    file.value = ""; // so that the same file can be opened again
  });
  open.hidden = false;

  // A file can be dropped anywhere on the page. Otherwise the browser would show the file
  // itself when somebody misses the box. Text that is dragged goes into the box as always.
  const hasFile = (event) => event.dataTransfer?.types.includes("Files");
  let inside = 0; // these two events come for every element under the mouse
  addEventListener("dragenter", (event) => {
    if (hasFile(event)) form.classList.toggle("over", ++inside > 0);
  });
  addEventListener("dragleave", (event) => {
    if (hasFile(event)) form.classList.toggle("over", --inside > 0);
  });
  addEventListener("dragover", (event) => {
    if (hasFile(event)) event.preventDefault(); // allows the drop
  });
  addEventListener("drop", (event) => {
    if (!hasFile(event)) return;
    event.preventDefault();
    inside = 0;
    form.classList.remove("over");
    const files = event.dataTransfer.files;
    if (files[0]) openFile(files[0], files.length > 1 ? "Only the first file was read. " : "");
  });

  text.addEventListener("focus", () => loadSearch().catch(() => {}));
  text.addEventListener("input", () => {
    opened++; // what the file says is old now
    clearTimeout(wait);
    wait = setTimeout(() => search(true), 150);
  });
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    clearTimeout(wait);
    if (!text.value.trim()) {
      text.focus();
      return;
    }
    const sure = await search(false);
    if (sure) location.href = `${sure.id}/`;
    else list.querySelector("a")?.focus();
  });

  const limit = (value, least, most) => Math.max(least, Math.min(most, value));
  addEventListener("pointermove", (event) => {
    if (event.pointerType !== "mouse") return;
    const box = face.getBoundingClientRect();
    look(limit((event.clientX - box.left - box.width / 2) / 420, -1, 1), limit((event.clientY - box.bottom) / 260, -1, 0.25));
  });
  text.addEventListener("input", () => {
    const line = text.value.slice(0, text.selectionStart).split("\n").pop();
    look(Math.min(line.length, 70) / 35 - 1, 0.25);
  });

  // Enter searches, like in a search box. Shift+Enter makes a new line.
  text.addEventListener("keydown", (event) => {
    if (event.key === "Enter" && !event.shiftKey && !event.isComposing) {
      event.preventDefault();
      form.requestSubmit();
    }
  });
}
