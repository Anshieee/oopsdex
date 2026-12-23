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

const form = document.getElementById("search");
if (form) {
  const text = document.getElementById("text");
  const result = document.getElementById("result");
  let errors; // loaded with the first search

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (!text.value.trim()) {
      text.focus();
      return;
    }
    try {
      errors ??= prepare(await (await fetch("search.json")).json()).errors;
    } catch {
      result.replaceChildren(node("p", {}, "The errors couldn't be loaded. Check your connection and try again."));
      return;
    }
    const { findings } = explain(text.value, errors);
    if (findings.length === 1) {
      location.href = `${findings[0].entry.path}/`;
    } else if (findings.length > 1) {
      const links = findings.map(({ entry }) => node("li", {}, node("a", { href: `${entry.path}/` }, entry.title)));
      result.replaceChildren(node("p", {}, `Found ${findings.length} errors. Start with the first one:`), node("ol", {}, ...links));
    } else {
      result.replaceChildren(
        node("p", {}, "Oopsdex doesn't know this error yet. Did you paste the whole message? If you solve it, please ",
          node("a", { href: ADD }, "tell us how"), ", so the next person finds it here."),
      );
    }
  });

  // Enter searches, like in a search box. Shift+Enter makes a new line.
  text.addEventListener("keydown", (event) => {
    if (event.key === "Enter" && !event.shiftKey && !event.isComposing) {
      event.preventDefault();
      form.requestSubmit();
    }
  });
}
