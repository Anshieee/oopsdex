// Tells Discord which commands Oopsie has. Only needed after a change in this file:
//
//   DISCORD_TOKEN=... node bot/commands.js
//
// The token of the bot is a password. Don't save it in a file.
export const commands = [
  {
    name: "explain",
    description: "Paste an error and get the cause and the fix. Only you see the answer.",
    options: [{ type: 3, name: "error", description: "A short error. Leave it empty to get a large text box.", max_length: 4000 }],
  },
  {
    name: "check",
    description: "Find possible security problems in your code. Only you see the answer.",
    options: [{
      type: 3,
      name: "language",
      description: "What is the code written in?",
      required: true,
      choices: [
        { name: "PHP, Laravel, Blade", value: "php" },
        { name: "JavaScript, TypeScript, React", value: "js" },
        { name: "Python, Django, Flask", value: "python" },
        { name: "Go", value: "go" },
        { name: "Rust", value: "rust" },
      ],
    }],
  },
  { name: "contribute", description: "Get a beginner task for Oopsdex" },
  // In the menu of a message: hold it (phone) or right-click it, then Apps.
  { name: "Explain this error", type: 3 },
];

const APP = "1585292250471071817";
const SERVER = "1585292852852957276";

if (process.argv[1] === import.meta.filename) {
  const response = await fetch(`https://discord.com/api/v10/applications/${APP}/guilds/${SERVER}/commands`, {
    method: "PUT",
    headers: { Authorization: `Bot ${process.env.DISCORD_TOKEN}`, "Content-Type": "application/json" },
    body: JSON.stringify(commands),
  });
  if (!response.ok) {
    console.error(`Discord said ${response.status}: ${await response.text()}`);
    process.exit(1);
  }
  console.log("Saved:", (await response.json()).map((c) => c.name).join(", "));
}
