// Oopsie, our Discord bot. It runs on Cloudflare Workers: Discord sends each command
// as a web request, and the answer goes back in the response. Nothing is saved.
import handbook from "./handbook.json" with { type: "json" };
import { check, explain, prepare } from "./search.js";
import { checked, explained, form, say, task } from "./reply.js";
import { welcomeAll } from "./welcome.js";

const { errors, checks, similar } = prepare(handbook);
const explainText = (text) => explained({ ...explain(text, errors), similar: similar(text) });

export default {
  async fetch(request, env) {
    if (request.method !== "POST") {
      return new Response("I'm Oopsie, the Discord bot of Oopsdex: https://github.com/ultradevx/oopsdex\n");
    }
    const body = await request.text();
    if (!(await fromDiscord(request, body, env.DISCORD_PUBLIC_KEY))) {
      return new Response("This request isn't from Discord.\n", { status: 401 });
    }
    let reply;
    try {
      reply = await respond(JSON.parse(body));
    } catch (error) {
      // The name says enough. The message could contain what somebody pasted.
      console.error("Failed to answer:", error.name);
      reply = say("Oops, something went wrong on my side. Please tell a Maintainer.");
    }
    return Response.json(reply);
  },

  // Every minute. Without the token, Oopsie still answers commands.
  async scheduled(event, env) {
    if (env.DISCORD_BOT_TOKEN) await welcomeAll(env.DISCORD_BOT_TOKEN);
  },
};

// fromDiscord checks the signature. Without this, anybody could pretend to be Discord.
async function fromDiscord(request, body, publicKey) {
  const signature = bytes(request.headers.get("X-Signature-Ed25519"));
  const time = request.headers.get("X-Signature-Timestamp");
  if (!signature || !time) return false;
  const key = await crypto.subtle.importKey("raw", bytes(publicKey), "Ed25519", false, ["verify"]);
  return crypto.subtle.verify("Ed25519", key, signature, new TextEncoder().encode(time + body));
}

function bytes(hex) {
  if (!/^([0-9a-f]{2})+$/i.test(hex ?? "")) return null;
  return Uint8Array.from(hex.match(/../g), (pair) => parseInt(pair, 16));
}

const PING = 1, COMMAND = 2, FORM = 5;

export async function respond({ type, data }) {
  if (type === PING) return { type: 1 };
  if (type === COMMAND) {
    const option = (name) => data.options?.find((o) => o.name === name)?.value;
    switch (data.name) {
      case "explain":
        if (option("error")) return explainText(option("error"));
        return form("explain", "Explain an error", "Paste the error or a part of the log",
          "Remove passwords, keys and names first.", "npm error code ERESOLVE");
      case "check":
        return form(`check:${option("language")}`, "Check code", "Paste the code",
          "Remove passwords, keys and names first.", "The lines that you want to check");
      case "contribute":
        return task(await beginnerTask());
      case "Explain this error":
        return explainText(textOf(data.resolved.messages[data.target_id]));
    }
  }
  if (type === FORM) {
    const text = data.components.map((c) => c.component?.value ?? "").join("\n");
    const [name, language] = data.custom_id.split(":");
    if (name === "explain") return explainText(text);
    if (name === "check") return checked(check(text, language, checks));
  }
  return say("I don't know this command. Maybe it is new, and I'm not updated yet.");
}

// textOf also reads the cards in a message, where many bots put their text.
function textOf(message) {
  const cards = (message.embeds ?? []).flatMap((e) => [e.title, e.description]);
  return [message.content, ...cards].filter(Boolean).join("\n");
}

// beginnerTask picks an open task that nobody works on. GitHub allows only a few
// requests without an account, and Discord waits three seconds. So if there is no
// answer in time, it returns nothing, and Oopsie shows the link to all tasks.
let known = { tasks: [], until: 0 };

async function beginnerTask() {
  if (Date.now() > known.until) {
    try {
      const response = await fetch(
        "https://api.github.com/repos/ultradevx/oopsdex/issues?labels=good%20first%20issue&state=open&assignee=none&per_page=100",
        { headers: { "User-Agent": "oopsdex-discord-bot", Accept: "application/vnd.github+json" }, signal: AbortSignal.timeout(1500) },
      );
      if (response.ok) {
        const tasks = (await response.json()).filter((issue) => !issue.pull_request);
        known = { tasks, until: Date.now() + 10 * 60 * 1000 };
      }
    } catch {
      // Older tasks are better than none.
    }
  }
  return known.tasks[Math.floor(Math.random() * known.tasks.length)];
}
