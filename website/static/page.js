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

// loadSearch gets all errors, the first time that somebody searches.
let loading;
function loadSearch() {
  loading ??= (async () => {
    const response = await fetch(new URL("search.json", import.meta.url));
    if (!response.ok) throw new Error(`status ${response.status}`);
    const { errors, similar } = prepare(await response.json());
    return { similar, explain: (text) => explain(text, errors) };
  })();
  loading.catch(() => { loading = undefined; }); // so that the next search tries again
  return loading;
}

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
        const text = `${section.id} ${section.firstElementChild.textContent} ${item.textContent}`.toLowerCase();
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
      if (!item) continue; // this is the list of security checks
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

const form = document.getElementById("search");
if (form) {
  const text = document.getElementById("text");
  const result = document.getElementById("result");
  const [headline, list] = result.children;

  const show = (words, entries = []) => {
    headline.replaceChildren(...words);
    list.replaceChildren(...entries.map((entry) => node("li", {}, node("a", { href: `${entry.id}/` },
      node("strong", {}, entry.title), " ", node("small", {}, entry.labels), node("code", {}, entry.found[0])))));
    result.hidden = words.length === 0;
  };

  // search shows what it finds, and says whether the only result is a sure one. While
  // somebody types, it doesn't complain about half a message.
  const search = async (typing) => {
    let search;
    try {
      search = await loadSearch();
    } catch {
      if (!typing) show(["The errors couldn't be loaded. Check your connection and try again."]);
      return;
    }
    const known = search.explain(text.value).findings.map(({ entry }) => entry);
    const similar = known.length ? [] : search.similar(text.value);
    if (known.length === 1) show(["Found it:"], known);
    else if (known.length) show([`Found ${known.length} errors. Start with the first one:`], known);
    else if (similar.length) show([similar.length === 1 ? "This looks similar:" : "These look similar:"], similar);
    else if (typing) show([]);
    else {
      show(["Oopsdex doesn't know this error yet. Did you paste the whole message? If you solve it, please ",
        node("a", { href: ADD }, "tell us how"), ", so the next person finds it here."]);
    }
    return known.length === 1 ? known[0] : undefined;
  };

  let wait;
  text.addEventListener("focus", () => loadSearch().catch(() => {}));
  text.addEventListener("input", () => {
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

  // Oopsie looks at the mouse, and at the text while somebody types.
  const face = document.querySelector(".face");
  const look = (x, y) => {
    face.style.setProperty("--x", Math.max(-1, Math.min(1, x)));
    face.style.setProperty("--y", Math.max(-1, Math.min(0.25, y)));
  };
  addEventListener("pointermove", (event) => {
    if (event.pointerType !== "mouse") return;
    const box = face.getBoundingClientRect();
    look((event.clientX - box.left - box.width / 2) / 420, (event.clientY - box.bottom) / 260);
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
