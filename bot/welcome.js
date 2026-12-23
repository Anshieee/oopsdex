// Welcomes new people. Discord writes a message when somebody joins, and Oopsie answers it.
// Cloudflare starts this every minute (see wrangler.toml), because a Worker can't listen all
// the time.
const API = "https://discord.com/api/v10";
const APP = "1585292250471071817";
const CHANNEL = "1585292855315013746"; // #introductions, where Discord tells who joined

const JOINED = 7; // the type of Discord's message
const HOUR = 60 * 60 * 1000;
const MOST = 5; // in one minute, so a wave of fake accounts can't fill the channel

const text = (person) => `👋 **Welcome to Oopsdex, <@${person}>!** We're happy that you're here.

We collect errors and their fixes, so nobody has to lose hours on the same problem twice.

💬 **Say hi:** what do you build, and with which language?
🩹 **Stuck on an error?** Type </explain:1585308848502349824> and paste it.
🌱 **Want to help?** </contribute:1585308848502349826> gives you a small first task. You don't need to know Go, and your first pull request ever is welcome here.`;

// waiting returns the messages about new people that Oopsie hasn't answered. So nothing has
// to be saved, and nobody is forgotten if Cloudflare or Discord has a short problem.
export function waiting(messages, now) {
  const answered = new Set(messages.filter((m) => m.author.id === APP).map((m) => m.message_reference?.message_id));
  return messages
    .filter((m) => m.type === JOINED && !m.author.bot && !answered.has(m.id) && now - Date.parse(m.timestamp) < HOUR)
    .reverse() // Discord sends the newest first
    .slice(0, MOST);
}

export const welcome = (message) => ({
  content: text(message.author.id),
  message_reference: { message_id: message.id, fail_if_not_exists: false },
  allowed_mentions: { users: [message.author.id] },
});

export async function welcomeAll(token) {
  const discord = async (method, body) => {
    const response = await fetch(`${API}/channels/${CHANNEL}/messages${method === "GET" ? "?limit=100" : ""}`, {
      method,
      headers: { Authorization: `Bot ${token}`, "Content-Type": "application/json", "User-Agent": "DiscordBot (https://github.com/ultradevx/oopsdex, 1)" },
      body: body && JSON.stringify(body),
      signal: AbortSignal.timeout(10_000),
    });
    if (!response.ok) throw new Error(`Discord said ${response.status}`);
    return response.json();
  };
  // If something fails, the next minute tries it again.
  for (const message of waiting(await discord("GET"), Date.now())) {
    await discord("POST", welcome(message));
  }
}
