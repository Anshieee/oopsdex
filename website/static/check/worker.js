// The worker checks a project beside the page, so the page doesn't freeze. report.js starts it.
import { fromFiles, fromFolder, fromZip, isZip } from "./files.js";
import { load, run } from "./run.js";

const get = async (name) => {
  const response = await fetch(new URL(name, import.meta.url));
  if (!response.ok) throw new Error(`status ${response.status}`);
  return response.arrayBuffer();
};
let loading;
const loaded = () => {
  loading ??= load(() => get("program.wasm.gz"), () => get("data.json")).catch(() => {
    loading = undefined; // so that the next click tries again
    throw new Error("The check couldn't be loaded. Look at your connection and try again.");
  });
  return loading;
};

// open turns what somebody chose into a tree of files.
async function open({ folder, files, zip, example }) {
  if (example) return { tree: (await loaded()).example, name: "" };
  if (folder) return { tree: fromFolder(folder), name: folder.name };
  if (zip && await isZip(zip)) return fromZip(zip);
  return { tree: fromFiles(files), name: "" };
}

const jobs = {
  load: async () => void await loaded(),
  check: async ({ source }, opened) => {
    const { tree, name } = await open(source);
    return { ...await run("check", await loaded(), tree, opened), name };
  },
  // list is what the page has shown. The project isn't read again.
  ask: async ({ list }) => (await run("ask", await loaded(), fromFiles([["packages.json", new Blob([JSON.stringify(list)])]]))).results,
};

addEventListener("message", async ({ data: { id, job, ...rest } }) => {
  let read = 0;
  let told = 0;
  const opened = () => {
    read++;
    if (Date.now() - told < 100) return;
    told = Date.now();
    postMessage({ id, read });
  };
  try {
    postMessage({ id, result: await jobs[job](rest, opened) });
  } catch (error) {
    postMessage({ id, error: error.message });
  }
});

// If the program itself breaks, nobody else would tell the page, and it would wait forever.
for (const kind of ["error", "unhandledrejection"]) {
  addEventListener(kind, (event) => postMessage({ broken: String(event.reason ?? event.message) }));
}
postMessage({ ready: true });
