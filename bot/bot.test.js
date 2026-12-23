// Run in the main folder:
//   go run ./bot > bot/handbook.json && node --test bot/bot.test.js
import assert from "node:assert/strict";
import { test } from "node:test";
import handbook from "./handbook.json" with { type: "json" };
import searches from "../internal/explain/testdata/searches.json" with { type: "json" };
import { commands } from "./commands.js";
import { checked, explained, flow, task } from "./reply.js";
import { check, explain, prepare } from "./search.js";
import { waiting, welcome, welcomeAll } from "./welcome.js";
import worker, { respond } from "./worker.js";

const { errors, checks, similar } = prepare(handbook);
const language = (entry) => entry.id.split("/")[1];
const command = (name, options = []) => respond({ type: 2, data: { name, options } });
const form = (id, value) => respond({ type: 5, data: { custom_id: id, components: [{ type: 18, component: { type: 4, value } }] } });

// JavaScript and Go read a few regular expressions differently. If this fails for a
// new entry, write its "match" in a simpler way.
test("finds what the handbook says", () => {
  for (const entry of errors) {
    for (const line of entry.found) {
      assert.ok(explain(line, errors).findings.some((f) => f.entry === entry), `${entry.id} doesn't find: ${line}`);
    }
  }
  for (const entry of checks) {
    const finds = (line) => check(line, language(entry), checks).some((f) => f.entry === entry);
    for (const line of entry.found) assert.ok(finds(line), `${entry.id} doesn't find: ${line}`);
    for (const line of entry.ignored) assert.ok(!finds(line), `${entry.id} reports good code: ${line}`);
  }
});

test("reads a real log", () => {
  const log = "npm error code ERESOLVE\r\n\x1b[31mnpm error code ERESOLVE\x1b[0m\r\nSQLSTATE[HY000] [2002] Connection refused";
  assert.deepEqual(explain(log, errors).findings.map((f) => f.entry.id),
    ["errors/js/npm/eresolve", "errors/php/laravel/sqlstate-2002-connection-refused"]);
  assert.deepEqual(explain("all good\nTypeError: x is wrong\nTypeError: x is wrong", errors),
    { findings: [], unknown: ["TypeError: x is wrong"] });
});

// internal/explain/explain_test.go has the same lines.
test("sees an error that was pasted without a word like \"error\"", () => {
  const unknown = (line) => explain(line, []).unknown;
  for (const line of [
    "SQLSTATE[42S02]: Base table or view not found: 1146 Table 'app.posts' doesn't exist",
    'Class "App\\Models\\Post" not found',
    "Class 'App\\Post' not found",
    "Class AppModelsPost not found",
  ]) assert.deepEqual(unknown(line), [line]);
  for (const line of [
    "GET /missing 404 Not Found",
    'cache key "posts" not found',
    'Class "App\\Models\\Post" loaded',
  ]) assert.deepEqual(unknown(line), []);
});

// These tests look at all searches together, so a new entry in the handbook can't break them.
// If one fails, look at similarTo in search.js.
test("finds errors that are written differently", () => {
  const lost = searches.find.filter(({ search, entry }) => !similar(search).some((e) => e.id === entry));
  assert.ok(lost.length <= searches.find.length * 0.1, `lost ${lost.length}: ${JSON.stringify(lost)}`);
  assert.equal(similar("cannot import name 'price' from partially initialized module 'shop.prices' (most likely due to a circular import)")[0].id,
    "errors/python/circular-import");
  assert.equal(similar("Vite manifset not found")[0].id, "errors/php/laravel/vite-manifest-not-found", "a typing mistake");
});

test("finds the same similar errors as the program", () => {
  const all = Object.entries(handbook.similar);
  assert.ok(all.length >= searches.find.length);
  for (const [search, want] of all) {
    const found = explain(search, errors).findings.length > 0 ? [] : similar(search);
    assert.deepEqual(found.map((entry) => entry.id), want, search);
  }
});

test("rarely guesses when it doesn't know an error", () => {
  const unknown = searches.unknown.filter((line) => explain(line, errors).findings.length === 0);
  const guesses = unknown.filter((line) => similar(line).length > 0);
  assert.ok(guesses.length <= unknown.length * 0.35, `${guesses.length} of ${unknown.length}: ${JSON.stringify(guesses)}`);
  for (const text of ["", "hello", "error", "Error: something failed", "GET /api/posts 200 12ms"]) assert.deepEqual(similar(text), [], text);
});

test("looks for similar errors only in the lines that look like one", () => {
  const log = [...Array(20).fill("[info] docker daemon is running, composer install done"), "Error: listen EADDRINUSE :::3000", ...Array(20).fill("[info] ok")];
  assert.deepEqual(similar(log.join("\n")).map((e) => e.id), ["errors/js/node/address-already-in-use"]);
  assert.deepEqual(similar(log.filter((line) => !line.startsWith("Error")).join("\n")), []);
});

test("leaves comments and ignored code alone", () => {
  const code = "User::create($request->all());";
  assert.equal(check(code, "php", checks).length, 1);
  assert.equal(check(`// ${code}`, "php", checks).length, 0);
  assert.equal(check(`// oopsdex:ignore only admins\n${code}`, "php", checks).length, 0);
  assert.equal(check(code, "go", checks).length, 0);
});

test("every answer fits in a Discord message", () => {
  const all = [
    ...errors.map((entry) => explained({ findings: [{ entry, line: "x".repeat(5000) }], unknown: [] })),
    ...checks.map((entry) => checked([{ entry, line: "`".repeat(5000) }])),
    explained({ findings: errors.map((entry) => ({ entry, line: "x".repeat(5000) })), unknown: [] }),
    checked(checks.map((entry) => ({ entry, line: "x".repeat(5000) }))),
    explained({ findings: [], unknown: ["x".repeat(5000)] }),
    explained({ findings: [], unknown: [] }),
    explained({ findings: [], unknown: [], similar: errors.toSorted((a, b) => b.title.length - a.title.length).slice(0, 3) }),
    checked([]),
    task(),
    task({ title: "x".repeat(5000), html_url: "https://example.com" }),
  ];
  for (const { data } of all) {
    assert.equal(data.flags, 64, "only the person who asked may see it");
    assert.deepEqual(data.allowed_mentions, { parse: [] });
    assert.ok(data.content.length <= 2000);
    assert.ok(data.embeds.every((e) => e.title.length <= 256 && e.description.length <= 4096));
    assert.ok(data.embeds.reduce((sum, e) => sum + e.title.length + e.description.length, 0) <= 6000);
  }
});

test("pasted text can't break out of its box", async () => {
  const { data } = await form("explain", "Error: ``` @everyone [x](https://evil.example)");
  assert.equal(data.content.match(/```/g).length, 2);
});

test("joins the lines of a paragraph, but not steps and code", () => {
  assert.equal(flow("One\ntwo.\n\n1. A\n   b\n   - c\n2. D\n```\nx\ny\n```\nEnd"), "One two.\n\n1. A b\n   - c\n2. D\n```\nx\ny\n```\nEnd");
});

test("answers every command", async () => {
  assert.deepEqual(await respond({ type: 1 }), { type: 1 });
  assert.equal((await command("explain")).type, 9);
  assert.equal((await command("explain", [{ name: "error", value: "npm error code ERESOLVE" }])).data.embeds.length, 1);
  for (const { value } of commands.find((c) => c.name === "check").options[0].choices) {
    assert.equal((await command("check", [{ name: "language", value }])).data.custom_id, `check:${value}`);
    assert.ok(checks.some((entry) => language(entry) === value), `no checks for ${value}`);
  }
  assert.equal((await form("check:php", "User::create($request->all());")).data.embeds.length, 1);
  assert.match((await form("check:php", "echo 1;")).data.content, /doesn't prove/);
  const message = { type: 2, data: { name: "Explain this error", target_id: "5", resolved: { messages: { 5: { content: "", embeds: [{ description: "npm error code ERESOLVE" }] } } } } };
  assert.equal((await respond(message)).data.embeds.length, 1);
  const { data } = await command("explain", [{ name: "error", value: "circular import" }]);
  assert.match(data.content, /not sure.*similar:\n- \[Two Python files import each other\]\(https:\S+\/errors\/python\/circular-import\/\)/);
  assert.match((await command("new")).data.content, /don't know this command/);
});

test("follows Discord's rules for commands and forms", async () => {
  for (const c of commands) {
    assert.ok(c.type === 3 ? c.name.length <= 32 : /^[a-z]{1,32}$/.test(c.name));
    for (const part of [c, ...(c.options ?? [])]) assert.ok((part.description ?? "").length <= 100, part.description);
  }
  for (const reply of [await command("explain"), await command("check", [{ name: "language", value: "go" }])]) {
    const [label] = reply.data.components;
    assert.ok(reply.data.title.length <= 45 && label.label.length <= 45 && label.description.length <= 100 && label.component.placeholder.length <= 100);
  }
});

test("answers contribute even without GitHub", async (t) => {
  t.mock.method(globalThis, "fetch", async () => { throw new Error("offline"); });
  assert.match((await command("contribute")).data.content, /all open beginner tasks/);
  globalThis.fetch.mock.mockImplementation(async () => Response.json([
    { title: "A pull request", html_url: "https://example.com/1", pull_request: {} },
    { title: "Add error: E0382", html_url: "https://example.com/2" },
  ]));
  assert.match((await command("contribute")).data.content, /E0382/);
});

test("only answers Discord", async () => {
  const { publicKey, privateKey } = await crypto.subtle.generateKey("Ed25519", true, ["sign", "verify"]);
  const hex = (data) => Buffer.from(data).toString("hex");
  const env = { DISCORD_PUBLIC_KEY: hex(await crypto.subtle.exportKey("raw", publicKey)) };
  const send = async (body, headers) => worker.fetch(new Request("https://bot.example", { method: "POST", body, headers }), env);

  const time = "1700000000";
  const body = JSON.stringify({ type: 1 });
  const signature = hex(await crypto.subtle.sign("Ed25519", privateKey, Buffer.from(time + body)));
  const headers = { "X-Signature-Ed25519": signature, "X-Signature-Timestamp": time };

  const good = await send(body, headers);
  assert.equal(good.status, 200);
  assert.deepEqual(await good.json(), { type: 1 });
  assert.equal((await send(body + " ", headers)).status, 401);
  assert.equal((await send(body, { ...headers, "X-Signature-Timestamp": "1700000001" })).status, 401);
  assert.equal((await send(body, { ...headers, "X-Signature-Ed25519": "zz" })).status, 401);
  assert.equal((await send(body, {})).status, 401);
});

test("stays fast with hostile text", () => {
  const texts = ["SELECT  FROM ", "\"SELECT x FROM ", "`UPDATE  SET ", "${", "exec('", "eval( ", "npm error ", " ".repeat(20), "format!(\"SELECT FROM ", "((((", "fmt.Sprintf("]
    .map((piece) => piece.repeat(4000).slice(0, 4000));
  for (const text of texts) {
    for (const lang of ["php", "js", "python", "go", "rust"]) {
      const start = performance.now();
      check(text, lang, checks);
      explain(text, errors);
      similar(text);
      const took = performance.now() - start;
      assert.ok(took < 200, `${lang} took ${Math.round(took)} ms for ${text.slice(0, 20)}`);
    }
  }
});

const OOPSIE = "1585292250471071817";
const joined = (id, minutesAgo, author = {}) =>
  ({ id, type: 7, timestamp: new Date(Date.now() - minutesAgo * 60_000).toISOString(), author: { id: `person${id}`, ...author } });
const written = (id, author, to) => ({ id, type: 19, timestamp: new Date().toISOString(), author: { id: author }, message_reference: { message_id: to } });

test("welcomes every new person once", () => {
  const messages = [ // the newest first, like Discord sends them
    joined("8", 1),
    written("7", "somebody", "6"), // a person said hi, but Oopsie didn't
    joined("6", 2),
    written("5", OOPSIE, "4"),
    joined("4", 3),
    joined("3", 4, { bot: true }),
    { ...joined("2", 5), type: 0 }, // a normal message
    joined("1", 61), // before Oopsie could do this
  ];
  assert.deepEqual(waiting(messages, Date.now()).map((m) => m.id), ["6", "8"]);
  assert.equal(waiting(Array.from({ length: 50 }, (_, i) => joined(String(i), 1)), Date.now()).length, 5);

  const message = welcome(joined("8", 1));
  assert.ok(message.content.includes("<@person8>") && message.content.length < 2000);
  assert.deepEqual(message.allowed_mentions, { users: ["person8"] });
  assert.equal(message.message_reference.message_id, "8");
});

test("only welcomes with a token, and tries again after a problem", async (t) => {
  const sent = [];
  let status = 200;
  t.mock.method(globalThis, "fetch", async (url, { method, headers, body }) => {
    assert.equal(headers.Authorization, "Bot secret");
    if (method === "POST") sent.push(JSON.parse(body));
    return Response.json(method === "GET" ? [joined("1", 1)] : {}, { status });
  });
  await worker.scheduled({}, {});
  assert.equal(fetch.mock.callCount(), 0);
  await worker.scheduled({}, { DISCORD_BOT_TOKEN: "secret" });
  assert.equal(sent.length, 1);
  status = 500;
  await assert.rejects(welcomeAll("secret"), /^Error: Discord said 500$/);
});
