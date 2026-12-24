// Tests the part of the page check/ that works without a page. Run it from the main folder:
//   go run ./website && node --test website/check.test.js website/browser.test.js
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import { deflateRawSync } from "node:zlib";
import { fromFiles, fromZip, isZip, withPaths } from "./static/check/files.js";
import { load, run } from "./public/check/run.js";

const main = fileURLToPath(new URL("..", import.meta.url));
const loaded = await load(async () => new Uint8Array(readFileSync(join(main, "website/public/check/program.wasm.gz"))).buffer,
  async () => new Uint8Array(readFileSync(join(main, "website/public/check/data.json"))).buffer);

const KEY = "AKIA" + "0123456789ABCDEF"; // in two parts, so no scanner takes it for a real one
const UPLOAD = `const s3 = new S3Client({ credentials: { accessKeyId: "${KEY}" } });\n`;
const PROJECT = {
  "src/upload.js": UPLOAD,
  "src/ignored.js": UPLOAD.replace("\n", " // oopsdex:ignore for a test\n"),
  "src/sum.js": "// eval(old)\nconst total = eval(req.body.formula);\n",
  "src/<img src=x onerror=alert(1)>.js": "eval(a);\n",
  "src/wide.js": Buffer.from("\ufeffeval(b);\n", "utf16le"),
  "tests/sum.js": "eval(test);\n",
  "node_modules/x/index.js": "eval(x);\n",
  "picture.png": Buffer.from([0x89, 0x50, 0, 0, 1]),
  ".env": `AWS_ACCESS_KEY_ID=${KEY}\n`,
  ".git/HEAD": "ref: refs/heads/main\n",
  "local/.env": `AWS_ACCESS_KEY_ID=${KEY}\n`,
  ".gitignore": "/local/\n",
  "package.json": `{"dependencies": {"express": "5"}}`,
  "package-lock.json": `{"lockfileVersion": 3, "packages": {"node_modules/lodash": {"version": "4.17.15"}, "node_modules/@company/secret": {"version": "1.0.0", "resolved": "https://npm.company.example/x.tgz"}}}`,
  "old/composer.lock": "<<<<<<< HEAD",
};
const blobs = (files) => Object.entries(files).map(([name, data]) => [name, new Blob([data])]);

test("the browser finds the same as the program", async () => {
  const dir = mkdtempSync(join(tmpdir(), "oopsdex-"));
  const names = Object.keys(PROJECT).filter((name) => process.platform !== "win32" || !name.includes("<"));
  for (const name of names) {
    mkdirSync(join(dir, dirname(name)), { recursive: true });
    writeFileSync(join(dir, name), PROJECT[name]);
  }
  const program = JSON.parse(execFileSync("go", ["run", "./website/browser", "check", ".", dir], { cwd: main, encoding: "utf8" }));
  const files = Object.fromEntries(names.map((name) => [name, PROJECT[name]]));
  const browser = await run("check", loaded, fromFiles(blobs(files)));
  assert.deepEqual(browser, program);

  const places = Object.fromEntries(browser.findings.map(({ id, places }) => [id, places.map((p) => p.file).sort()]));
  assert.deepEqual(places["security/secrets/aws-access-key"], [".env", "src/upload.js"]);
  assert.equal(places["security/js/node/eval"].length, names.length === Object.keys(PROJECT).length ? 3 : 2);
  assert.ok(!JSON.stringify(browser).includes(KEY), "the key must be hidden");
  assert.deepEqual(browser.packages.list, [{ ecosystem: "npm", name: "lodash", version: "4.17.15", files: ["package-lock.json"] }]);
  assert.equal(browser.packages.elsewhere, 1);
  assert.deepEqual(browser.unread, ["old/composer.lock"]);
});

test("the example has every kind of problem", async () => {
  const { findings, packages, unread } = await run("check", loaded, loaded.example);
  assert.deepEqual(findings.map(({ id }) => id).sort(), ["security/php/laravel/debug-mode-on", "security/php/sql-injection",
    "security/secrets/aws-access-key", "security/secrets/stripe-live-key"]);
  assert.deepEqual([...new Set(packages.list.map((p) => p.ecosystem))].sort(), ["Packagist", "npm"]);
  assert.equal(packages.list.length, 6);
  assert.equal(packages.elsewhere, 0);
  assert.equal(unread, null);
});

test("a file that can't be read doesn't stop the others", async () => {
  const files = blobs({ "changed.js": "eval(a);", "gone.js": "eval(a);", "good.js": "eval(b);" });
  files[0][1].arrayBuffer = async () => { throw new DOMException("changed", "NotReadableError"); };
  files[1][1].arrayBuffer = async () => { throw new DOMException("gone", "NotFoundError"); };
  const { findings, unread } = await run("check", loaded, fromFiles([...files, ["never opened.js", null]]));
  assert.deepEqual(unread, ["changed.js", "gone.js", "never opened.js"]);
  assert.equal(findings[0].places[0].file, "good.js");
});

test("chosen files get a path", () => {
  const paths = (...names) => {
    const { folder, files } = withPaths(names.map((name) => ({ name: name.split("/").at(-1), webkitRelativePath: name.includes("/") ? name : "" })));
    return [folder, ...files.map(([path]) => path)];
  };
  assert.deepEqual(paths("vendor/a.js", "vendor/src/b.js", "vendor/vendor/x.js", "vendor/node_modules/y/z.js"), ["vendor", "a.js", "src/b.js"]);
  // A second download still is a lock file, and no file may replace another one.
  assert.deepEqual(paths("composer (1).lock", "package-lock.json", "package-lock (1).json", "package-lock 2.json"),
    ["", "composer.lock", "package-lock.json", "other/package-lock.json", "other/other/package-lock.json"]);
  assert.deepEqual(paths("pay 1.js", "pay 2.js", "index.js", "index.js", "report 2024.txt"),
    ["", "pay 1.js", "pay 2.js", "index.js", "other/index.js", "report 2024.txt"]);
});

test("only files of the project are counted", async () => {
  let read = 0;
  await run("check", loaded, fromFiles(blobs({ "a.js": "eval(a);" })), () => { read++; });
  assert.equal(read, 1);
});

test("folders with installed packages are never opened", async () => {
  const opened = [];
  const folder = (entries) => ({ list: async () => new Map(Object.entries(entries)) });
  const watched = (name) => ({ list: async () => { opened.push(name); return new Map(); } });
  await run("check", loaded, folder({ node_modules: watched("node_modules"), vendor: watched("vendor"), src: watched("src"), ".git": watched(".git") }));
  assert.deepEqual([...new Set(opened)], ["src"]);
});

// Go sometimes leaves a timer. It would throw an error later, and the page would think that
// the check broke.
test("a timer that Go leaves does no harm", async () => {
  const { Go } = globalThis;
  globalThis.Go = class extends Go {
    run(instance) {
      this._scheduledTimeouts.set(-1, setTimeout(() => this._resume(), 1000));
      return super.run(instance);
    }
  };
  try {
    await run("check", loaded, fromFiles([]));
  } finally {
    globalThis.Go = Go;
  }
  await new Promise((done) => setTimeout(done, 1200)); // an error in here makes the test fail
});

// The question about packages is the only thing that this page sends.
test("only names and versions are sent, and only for ask", async (t) => {
  const sent = [];
  t.mock.method(globalThis, "fetch", async (address, { method, body, credentials, redirect }) => {
    const text = new TextDecoder().decode(body);
    sent.push(`${method} ${address} ${text}`);
    assert.equal(credentials, "omit");
    assert.equal(redirect, "error");
    if (address.endsWith("/v1/querybatch")) return Response.json({ results: [{ vulns: [{ id: "GHSA-1" }] }] });
    if (text.includes("4.17.21")) return Response.json({});
    return Response.json({ vulns: [{ id: "GHSA-1", summary: "Bad", affected: [{ package: { name: "lodash", ecosystem: "npm" },
      ranges: [{ type: "SEMVER", events: [{ introduced: "0" }, { fixed: "4.17.21" }] }] }] }] });
  });
  const { packages } = await run("check", loaded, fromFiles(blobs(PROJECT)));
  assert.deepEqual(sent, []);

  // The page gives back the list that it has shown. The project isn't read again.
  const list = fromFiles(blobs({ "packages.json": JSON.stringify(packages.list) }));
  const { results } = await run("ask", loaded, list);
  const about = (version) => `{"package":{"name":"lodash","ecosystem":"npm"},"version":"${version}"}`;
  assert.deepEqual(sent, [`POST https://api.osv.dev/v1/querybatch {"queries":[${about("4.17.15")}]}`,
    `POST https://api.osv.dev/v1/query ${about("4.17.15")}`, `POST https://api.osv.dev/v1/query ${about("4.17.21")}`]);
  assert.equal(results.length, 1);
  assert.equal(results[0].todo, "Update to 4.17.21 or newer:");
  assert.deepEqual(results[0].updates, ["npm update lodash"]);
  assert.deepEqual(results[0].files, ["package-lock.json"]);

  globalThis.fetch = async () => { throw new TypeError("Failed to fetch"); };
  await assert.rejects(run("ask", loaded, list), /can't reach OSV.dev, so the packages weren't checked/);
  globalThis.fetch = async () => new Response("busy", { status: 503 });
  await assert.rejects(run("ask", loaded, list), /status 503, so the packages weren't checked/);
});

// zip writes a ZIP file. An entry can change what the file says about itself.
function zip(entries, { comment = "", count = entries.length } = {}) {
  const parts = [];
  const list = [];
  let at = 0;
  for (const { name, data = "", method = 8, flags = 0, full, mode = 0o100644 } of entries) {
    const raw = Buffer.from(data);
    const packed = method === 8 ? deflateRawSync(raw) : raw;
    const label = Buffer.from(name);
    const head = Buffer.alloc(30);
    head.writeUInt32LE(0x04034b50, 0);
    head.writeUInt16LE(label.length, 26);
    head.writeUInt16LE(3, 28); // extra bytes that are only here
    const entry = Buffer.alloc(46);
    entry.writeUInt32LE(0x02014b50, 0);
    entry.writeUInt8(3, 5); // made on Unix
    entry.writeUInt16LE(flags, 8);
    entry.writeUInt16LE(method, 10);
    entry.writeUInt32LE(packed.length, 20);
    entry.writeUInt32LE(full ?? raw.length, 24);
    entry.writeUInt16LE(label.length, 28);
    entry.writeUInt32LE((mode << 16) >>> 0, 38);
    entry.writeUInt32LE(at, 42);
    parts.push(head, label, Buffer.alloc(3), packed);
    list.push(entry, label);
    at += head.length + label.length + 3 + packed.length;
  }
  const size = list.reduce((sum, part) => sum + part.length, 0);
  const end = Buffer.alloc(22);
  end.writeUInt32LE(0x06054b50, 0);
  end.writeUInt16LE(count, 10);
  end.writeUInt32LE(size, 12);
  end.writeUInt32LE(at, 16);
  end.writeUInt16LE(comment.length, 20);
  return new Blob([...parts, ...list, end, comment]);
}

test("ZIP files", async () => {
  const commit = "0123456789abcdef0123456789abcdef01234567";
  const file = zip([
    { name: `shop-${commit}/` },
    { name: `shop-${commit}/src/packed.js`, data: "eval(a);" },
    { name: `shop-${commit}/src/plain.js`, data: "eval(b);", method: 0 },
    { name: `shop-${commit}/src/empty.js` },
    { name: `shop-${commit}/link.js`, data: "src/packed.js", mode: 0o120777 },
    { name: `shop-${commit}/.env`, data: `AWS_ACCESS_KEY_ID=${KEY}` },
    { name: `shop-${commit}/password.js`, data: "eval(c);", flags: 1 },
    { name: `shop-${commit}/other.js`, data: "eval(c);", method: 0 },
    { name: `shop-${commit}/lies.js`, data: "eval(c);".repeat(1000), full: 8 },
    { name: `shop-${commit}/lies-too.js`, data: "eval(c);", full: 1000 },
    { name: `shop-${commit}/huge.js`, data: "eval(c);", full: 0xfffffff0 },
    { name: `shop-${commit}/../../outside.js`, data: "eval(c);" },
  ], { comment: commit });
  assert.ok(await isZip(file));
  const { tree, name } = await fromZip(file);
  assert.equal(name, "shop");
  const { findings, unread, files } = await run("check", loaded, tree);
  const places = findings.map(({ id, places }) => `${id.split("/").at(-1)}: ${places.map((p) => p.file).sort()}`);
  // A ZIP from GitHub only has what is in Git, so the .env is a problem.
  assert.deepEqual(places.sort(), ["aws-access-key: .env", "eval: other.js,src/packed.js,src/plain.js", "settings-file-in-git: .env"]);
  assert.deepEqual(unread, ["lies-too.js", "lies.js", "password.js"]);
  assert.equal(files, 3); // an empty one has nothing to read

  // Without that comment, nothing says that the .env is shared.
  const mine = await fromZip(zip([{ name: ".env", data: `AWS_ACCESS_KEY_ID=${KEY}` }, { name: "src\\a.js", data: "eval(a);" }, { name: "__MACOSX/a.js", data: "eval(a);" }]));
  assert.equal(mine.name, "");
  const report = await run("check", loaded, mine.tree);
  assert.deepEqual(report.findings.map(({ id }) => id), ["security/js/node/eval"]);
  assert.equal(report.findings[0].places[0].file, "src/a.js");

  // The number of files is wrong if there are more than 65,535.
  const many = await fromZip(zip([{ name: "a.js", data: "eval(a);" }, { name: "b.js", data: "eval(b);" }], { count: 1 }));
  assert.equal((await run("check", loaded, many.tree)).files, 2);

  // Windows can write Arabic names with one byte per letter. They may not become the same name.
  const old = await fromZip(zip([{ name: Buffer.from([0xab, 0xe9, 0xa1]), data: "eval(a);" }, { name: Buffer.from([0xa0, 0xef, 0xa2]), data: "" }, { name: "سلة.js" }]));
  assert.deepEqual([...(await old.tree.list()).keys()].length, 3);
  assert.ok((await old.tree.list()).has("سلة.js"));
});

test("broken ZIP files give a message", async () => {
  const good = zip([{ name: "a.js", data: "eval(a);" }, { name: "b.js", data: "eval(b);" }]);
  await assert.rejects(fromZip(good.slice(0, good.size - 30)), /damaged or incomplete/);
  await assert.rejects(fromZip(good.slice(20)), /damaged or incomplete/);
  const wrong = Buffer.from(await good.arrayBuffer());
  wrong[wrong.indexOf(Buffer.from([0x50, 0x4b, 1, 2])) + 31] = 1; // the length of a part in the list
  await assert.rejects(fromZip(new Blob([wrong])), /damaged or incomplete/);
  await assert.rejects(fromZip(new Blob(["PK\x03\x04 and nothing else"])), /damaged or incomplete/);
  const huge = Buffer.from(await zip([]).arrayBuffer());
  huge.writeUInt32LE(0xffffffff, 16);
  await assert.rejects(fromZip(new Blob([huge])), /too large/);
  assert.equal((await run("check", loaded, (await fromZip(zip([]))).tree)).files, 0);
  assert.equal(await isZip(new Blob(["PK"])), false);
  assert.equal(await isZip(new Blob([])), false);
});
