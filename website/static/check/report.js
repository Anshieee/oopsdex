// The page check/: opens a project, and shows what the worker found in it.
import { HEAVY, withPaths } from "./files.js";

const $ = (id) => document.getElementById(id);
const [box, say, note, report] = [$("box"), $("say"), $("note"), $("report")];
const hero = $("top");
const face = hero.querySelector(".face");
const buttons = box.querySelector(".buttons");

// node makes an element. Text from outside is always text here, never HTML.
function node(tag, props, ...children) {
  const el = Object.assign(document.createElement(tag), props);
  el.append(...children);
  return el;
}
const plural = (count, one, many = `${one}s`) => `${count.toLocaleString("en")} ${count === 1 ? one : many}`;

// A worker from a normal file would not get the policy of this page, so it could send code to
// every website. A worker from a blob: address gets it. browser.test.js checks this.
const start = `import(${JSON.stringify(new URL("worker.js", import.meta.url).href)}).catch((e) => postMessage({ broken: e.message }));`;
const worker = new Worker(URL.createObjectURL(new Blob([start], { type: "text/javascript" })), { type: "module" });

// ask gives the worker something to do.
const waiting = new Map();
let last = 0;
async function ask(job, rest = {}, progress = () => {}) {
  await ready; // fails if the worker couldn't start
  const id = ++last;
  const answer = new Promise((resolve, reject) => waiting.set(id, { resolve, reject, progress }));
  worker.postMessage({ id, job, ...rest });
  return answer;
}
let notReady;
function stop() {
  const error = new Error("The check stopped. Load this page again, or try another browser.");
  notReady(error);
  for (const { reject } of waiting.values()) reject(error);
  waiting.clear();
}
const ready = new Promise((resolve, reject) => {
  notReady = reject;
  worker.addEventListener("message", ({ data: { ready, broken, id, read, result, error } }) => {
    if (ready) return resolve();
    if (broken) return stop();
    const job = waiting.get(id);
    if (read) return job?.progress(read);
    waiting.delete(id);
    if (error) job?.reject(new Error(error));
    else job?.resolve(result);
  });
});
worker.addEventListener("error", stop);

// From here on, everything but the question about packages works without internet.
ask("load").then(() => { if (!running) say.textContent = "Ready. Your code stays on this device."; }, () => {});

// check runs all checks. source is what the worker needs to open the project, or a promise of it.
// With { no }, it only says why this can't be checked.
let running = 0;
async function check(source, name) {
  const mine = ++running;
  const still = () => mine === running; // or somebody opened another project
  hero.classList.add("busy");
  face.dataset.mood = "similar";
  say.textContent = `Reading ${name || "the project"} …`;
  note.replaceChildren();
  report.hidden = true;
  try {
    source = await source;
    if (source.no) throw new Error(source.no);
    // The number isn't in say, because a screen reader would read each one.
    const found = await ask("check", { source }, (read) => {
      if (still()) note.textContent = plural(read, "file");
    });
    // An old copy of this page, like after going back, can get newer checks than it can explain.
    if (found.findings?.some(({ id }) => !entry(id))) throw new Error("This page is old. Load it again.");
    if (still()) show(found, found.name || name, source);
  } catch (error) {
    if (!still()) return;
    face.dataset.mood = "unknown";
    say.textContent = error.message;
    note.replaceChildren();
  }
  if (still()) hero.classList.remove("busy");
}

// entry is a security check of the handbook. The page has a template for each one.
const entry = (id) => document.getElementById(id);

// show writes the report.
function show(found, name, source) {
  const all = found.findings ?? [];
  const isSecret = ({ id }) => id.startsWith("security/secrets/");
  const [secrets, risky] = [all.filter(isSecret), all.filter((f) => !isSecret(f))];
  const { packages } = found;
  const code = found.files > 0 || secrets.length > 0;
  const of = name ? ` ${name}` : " the project";

  if (all.length) say.textContent = `Found ${plural(all.length, "possible problem")} in${of}.`;
  else if (code) say.textContent = `Found no known problems in the code of${of}. That doesn't mean it is secure.`;
  else if (packages.list) say.textContent = `Found ${plural(packages.list.length, "package")}. See below.`;
  else if (packages.files) say.textContent = `Found no package to look up in${of}.`;
  else say.textContent = `Found no code and no list of packages in${of} that Oopsdex knows. Open the main folder of a project, a ZIP of it, or a file like package-lock.json.`;
  face.dataset.mood = all.length ? "found" : "";
  hero.classList.add("done");
  note.textContent = code ? `${found.frameworks ? `${found.frameworks.join(", ")}. ` : ""}Read ${plural(found.files, "code file")}${found.others ? ` and ${plural(found.others, "other file")}` : ""}. Tests and installed packages are left out.` : "";
  if (source.folder) {
    const again = node("button", { type: "button", className: "plain", textContent: "Check again" });
    again.addEventListener("click", () => check(source, name));
    note.append(" ", again);
  }

  // The surest results come first.
  const parts = [];
  if (secrets.length) parts.push(part("Passwords and keys", secrets.map(finding)));
  if (packages.files) parts.push(packagePart(packages));
  if (risky.length) parts.push(part("Code to look at", risky.map(finding)));
  if (found.unread) {
    parts.push(node("p", {}, `Couldn't read ${plural(found.unread.length, "file or folder", "files or folders")}, for example `,
      node("code", {}, found.unread[0]), "."));
  }
  if (all.length || packages.list) {
    const copy = node("button", { type: "button", className: "button second", textContent: "Copy the report" });
    copy.addEventListener("click", async () => {
      try {
        await navigator.clipboard.writeText(markdown(all, found, name));
        copy.textContent = "Copied";
      } catch {
        copy.textContent = "Not allowed";
      }
      setTimeout(() => { copy.textContent = "Copy the report"; }, 2000);
    });
    const hint = node("p", {}, "Look at each one: Oopsdex reads single lines, so some are fine. If one is, add the comment ",
      node("code", {}, "oopsdex:ignore"), " and the reason to its line. Not your project? Tell its owner in private.");
    parts.push(node("section", { className: "after" }, ...(all.length ? [hint] : []), copy));
  }
  report.replaceChildren(...parts);
  report.hidden = parts.length === 0;
  report.querySelector(".rows details")?.setAttribute("open", "");
}

const part = (title, rows) => node("section", {}, node("h2", {}, title), node("div", { className: "rows" }, ...rows));

// code shows a line with a plaster over every password. Oopsdex has already hidden it.
const code = (text) => node("code", {}, ...text.split("[hidden]").flatMap((piece, i) => (i ? [node("span", { className: "hid" }, "hidden"), piece] : [piece])));

const MOST = 5; // of a list, until somebody wants to see more

// most puts the first ones into a list, and a button for the others.
function most(list, items, what, count = MOST) {
  if (items.length === count + 1) count++; // never "Show 1 more"
  list.append(...items.slice(0, count));
  if (items.length <= count) return list;
  const button = node("button", { type: "button", className: "plain", textContent: `Show ${items.length - count} more ${what}` });
  const place = node(list.tagName === "UL" ? "li" : "div", {}, button);
  button.addEventListener("click", () => {
    place.replaceWith(...items.slice(count));
    items[count].querySelector("a, summary")?.focus();
  });
  list.append(place);
  return list;
}

function finding({ id, places }) {
  const lines = places.map(({ file, line, text }) => node("li", {}, node("span", {}, `${file}:${line}`), code(text)));
  return node("details", {},
    node("summary", {}, node("strong", {}, entry(id).dataset.title), node("small", {}, plural(places.length, "place"))),
    most(node("ul", { className: "places" }), lines, "places"),
    node("div", { className: "text" }, entry(id).content.cloneNode(true)));
}

function packagePart(packages) {
  const list = packages.list ?? [];
  const files = packages.files.length > 2 ? `${packages.files.length} lists` : packages.files.join(" and ");
  const section = node("section", {}, node("h2", {}, "Packages"));
  const left = [];
  if (packages.elsewhere) left.push(`${plural(packages.elsewhere, "package")} from another place, like a private registry`);
  if (packages.unclear) left.push(`${plural(packages.unclear, "package")} without an exact version`);
  // The answer and the copied report say this too, because "not checked" is never fine.
  packages.left = left.length ? `Left out, and not sent: ${left.join(", and ")}.` : "";
  if (!list.length) {
    section.append(node("p", {}, `There is nothing to look up in ${files}. ${packages.left}`));
    return section;
  }
  const both = list.some((p) => p.ecosystem === "Packagist");
  const button = node("button", { type: "button", className: "button", textContent: `Ask OSV.dev${both ? " and Packagist" : ""}` });
  const said = node("p", { role: "status" });
  const sent = node("details", {}, node("summary", {}, `Show the ${plural(list.length, "name")} first`),
    node("p", { className: "names" }, list.map((p) => `${p.name} ${p.version}`).join(", ")));
  const question = node("div", { className: "question" },
    node("p", {}, `${files} ${packages.files.length === 1 ? "has" : "have"} ${plural(list.length, "package")}. `,
      `To know which have security problems, this page must ask ${both ? "two public lists" : "a public list"}. `,
      `${both ? "They get" : "It gets"} the names and versions of these packages, and nothing else.`),
    ...(packages.left ? [node("p", {}, packages.left)] : []),
    node("p", {}, "Do you use private packages? Look at the names first, because this page can't know all of them."),
    button, said, sent);
  button.addEventListener("click", async () => {
    button.disabled = true;
    said.textContent = "Asking …";
    try {
      packages.results = await ask("ask", { list });
      const [first, ...others] = answers(packages.results, list.length, packages);
      question.replaceWith(first, ...others);
      first.tabIndex = -1;
      first.focus({ preventScroll: true }); // so that a screen reader reads it
    } catch (error) {
      said.textContent = `${error.message[0].toUpperCase()}${error.message.slice(1)}.`;
      button.disabled = false;
    }
  });
  section.append(question);
  return section;
}

function answers(results, all, { direct, left }) {
  const partly = direct ? [node("p", {}, `${direct.join(" and ")} only has the packages that your code uses directly.`)] : [];
  if (left) partly.push(node("p", {}, left));
  if (!results.length) return [node("p", {}, `Found no known problems in ${plural(all, "package")} today. New ones are found every day.`), ...partly];
  const count = results.reduce((sum, r) => sum + r.problems.length, 0);
  const rows = results.map((r) => {
    const problems = r.problems.map((p) => node("li", {}, level(p.severity), node("a", { href: p.link, target: "_blank", rel: "noreferrer" }, p.title)));
    return node("details", {},
      node("summary", {}, level(r.problems[0].severity), node("strong", {}, `${r.name} ${r.version}`), node("small", {}, plural(problems.length, "problem"))),
      node("div", { className: "todo" }, node("p", {}, r.todo.replace("\n", " ")),
        ...(r.updates ? [node("div", { className: "code" }, node("pre", {}, node("code", {}, r.updates.join("\n"))))] : []),
        ...(r.else ? [node("p", {}, r.else)] : []),
        ...(r.files.length > 1 || r.files[0].includes("/") ? [node("p", {}, `It is in ${r.files.slice(0, 3).join(", ")}${r.files.length > 3 ? " and more" : ""}.`)] : [])),
      most(node("ul", { className: "problems" }), problems, "problems"));
  });
  return [
    node("p", {}, `${results.length} of ${plural(all, "package")} ${results.length === 1 ? "has" : "have"} known security problems, ${count.toLocaleString("en")} in total. Your app may not use the part with the problem, so begin with the critical and high ones.`),
    ...partly, most(node("div", { className: "rows" }), rows, "packages", 10)];
}

const level = (severity) => node("span", { className: `level ${severity}` }, severity);

// markdown makes a text for an issue or a chat.
function markdown(findings, { packages: { list, results, left }, unread }, name) {
  const safe = (text) => `\`${text.replace(/[`\r\n]+/g, "'")}\``; // these would end the code
  const lines = [`## Oopsdex checked ${name ? safe(name) : "a project"}`, ""];
  for (const { id, places } of findings) {
    lines.push(`### ${entry(id).dataset.title}`, "", ...places.slice(0, 20).map((p) => `- ${safe(`${p.file}:${p.line}`)} ${safe(p.text)}`));
    if (places.length > 20) lines.push(`- and ${places.length - 20} more`);
    lines.push("", `[Risk and fix](${new URL(`../${id}/`, import.meta.url).href})`, "");
  }
  if (list) lines.push("### Packages with known security problems", "");
  if (list && !results?.length) lines.push(results ? "None today." : "Not checked.");
  for (const { name, version, problems, todo, updates } of results ?? []) {
    lines.push(`- ${safe(`${name} ${version}`)} (${problems[0].severity}, ${plural(problems.length, "problem")}): ${todo.replace("\n", " ")} ${(updates ?? []).map(safe).join(" or ")}`.trimEnd());
  }
  if (left) lines.push("", left);
  if (unread) lines.push("", `Couldn't read ${plural(unread.length, "file or folder", "files or folders")}.`);
  return `${lines.join("\n").trim()}\n`;
}

// Opening a project

// openFiles is for chosen files, and for browsers that give us all files of a folder at once.
function openFiles(list) {
  if (!list.length) return;
  const { folder, files } = withPaths(list);
  if (folder) return check({ files }, folder);
  if (files.length === 1) return check({ zip: files[0][1], files }, files[0][0]);
  if (files.some(([path]) => /\.zip$/i.test(path))) return check({ no: "Open one ZIP at a time, without other files." });
  check({ files }, plural(files.length, "file"));
}

for (const input of [$("folders"), $("files")]) {
  input.addEventListener("change", () => {
    openFiles(input.files);
    input.value = ""; // so that the same one can be opened again
  });
}
$("file").addEventListener("click", () => $("files").click());
$("folder").addEventListener("click", async () => {
  if (!window.showDirectoryPicker) return $("folders").click();
  try {
    const folder = await window.showDirectoryPicker();
    check({ folder }, folder.name);
  } catch (error) {
    if (error.name !== "AbortError") $("folders").click(); // the computer doesn't allow the other way
  }
});
if (!window.showDirectoryPicker) {
  note.textContent = "Your browser may call it “upload”, but your files stay on this device. Safari hides files like .env from this page. To check them too, open a ZIP.";
}
buttons.hidden = false;
$("example").parentElement.hidden = false;
$("example").addEventListener("click", (event) => {
  event.preventDefault();
  check({ example: true }, "the example");
});
if (location.search === "?example") check({ example: true }, "the example");

// A folder or a file can be dropped anywhere on the page.
const hasFile = (event) => event.dataTransfer?.types.includes("Files");
let inside = 0;
addEventListener("dragenter", (event) => { if (hasFile(event)) box.classList.toggle("over", ++inside > 0); });
addEventListener("dragleave", (event) => { if (hasFile(event)) box.classList.toggle("over", --inside > 0); });
addEventListener("dragover", (event) => { if (hasFile(event)) event.preventDefault(); });
addEventListener("drop", (event) => {
  if (!hasFile(event)) return;
  event.preventDefault();
  inside = 0;
  box.classList.remove("over");
  // All of this must be asked before the first await, because the browser then forgets it.
  const items = [...event.dataTransfer.items].filter((item) => item.kind === "file");
  const files = [...event.dataTransfer.files];
  const handle = items[0]?.getAsFileSystemHandle?.();
  const entries = items.map((item) => item.webkitGetAsEntry?.());
  if (!entries.some((entry) => entry?.isDirectory)) return openFiles(files);
  if (entries.length > 1) return check({ no: "Open one folder at a time, without other files." });
  const chosen = async () => {
    const folder = await handle?.catch(() => null);
    return folder ? { folder } : { files: await filesIn(entries[0]) };
  };
  check(chosen(), entries[0].name);
});

// filesIn lists a dropped folder in browsers that can't give it to the worker. What can't be
// read is null, so the report can say it.
async function filesIn(folder) {
  const out = [];
  const visit = async (entry, path) => {
    if (HEAVY.test(`${path}/`)) return;
    if (entry.isFile) {
      out.push([path, await new Promise((resolve) => entry.file(resolve, () => resolve(null)))]);
      return;
    }
    const reader = entry.createReader();
    for (;;) { // it gives at most 100 at a time
      const some = await new Promise((resolve) => reader.readEntries(resolve, () => { out.push([path || folder.name, null]); resolve([]); }));
      if (!some.length) return;
      await Promise.all(some.map((child) => visit(child, path ? `${path}/${child.name}` : child.name)));
    }
  };
  await visit(folder, "");
  return out;
}

// Oopsie looks at the mouse, like on the start page.
const limit = (value) => Math.max(-1, Math.min(1, value));
addEventListener("pointermove", (event) => {
  if (event.pointerType !== "mouse") return;
  const at = face.getBoundingClientRect();
  face.style.setProperty("--x", limit((event.clientX - at.left - at.width / 2) / 420));
  face.style.setProperty("--y", Math.min(0.6, limit((event.clientY - at.bottom) / 260)));
});
