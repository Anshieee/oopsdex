// Writes Oopsie's answers in the format of Discord.

const REPO = "https://github.com/ultradevx/oopsdex";
const SITE = "https://ultradevx.github.io/oopsdex";
export const TASKS = `${REPO}/issues?q=is%3Aopen+label%3A%22good+first+issue%22`;

const RED = 0xff4a36;
const YELLOW = 0xffcf33;

// Discord's limits, a little lower to be safe.
const MAX_CARDS = 3;
const MAX_CARD = 1800;

// answer is a message that only the person who asked can see.
function answer({ text, cards = [], buttons = [] }) {
  return {
    type: 4,
    data: {
      content: text,
      embeds: cards,
      components: buttons.length === 0 ? [] : [{
        type: 1,
        components: buttons.map(([label, url]) => ({ type: 2, style: 5, label, url })),
      }],
      flags: 64, // only for this person
      allowed_mentions: { parse: [] },
    },
  };
}

export const say = (text, ...buttons) => answer({ text, buttons });

const cut = (text, max) => (text.length > max ? text.slice(0, max - 1).trimEnd() + "…" : text);

// quote shows a line that somebody pasted. Backticks would end the code block early.
const quote = (line) => "```\n" + cut(line.replaceAll("`", "'"), 200) + "\n```\n";

// The handbook breaks its lines after about 80 characters. Discord would show these
// breaks, so the lines of a paragraph or a step are put together again.
export function flow(markdown) {
  const out = [];
  let inCode = false;
  for (const line of markdown.split("\n")) {
    const fence = line.trim().startsWith("```");
    const starts = /^\s*([-*]|\d+\.)\s/.test(line);
    const previous = out.at(-1);
    if (inCode || fence || starts || line.trim() === "" || !previous || previous.trim() === "" || previous.trim().endsWith("```")) {
      out.push(line);
    } else {
      out[out.length - 1] = `${previous.trimEnd()} ${line.trim()}`;
    }
    if (fence) inCode = !inCode;
  }
  return out.join("\n").trim();
}

function card({ entry, line }, why, color) {
  const page = `${SITE}/${entry.id}/`; // the website has one page per entry
  const text = `${quote(line)}**${why}**\n${flow(entry.why)}\n\n**Fix**\n${flow(entry.fix)}`;
  const more = (entry.links ?? []).map((link) => `[${new URL(link).hostname}](${link})`).join(" · ");
  return {
    title: cut(entry.title, 250),
    url: page,
    color,
    description: text.length > MAX_CARD ? `${cut(text, MAX_CARD)}\n[Read all of it](${page})` : more ? `${text}\n\n${more}` : text,
  };
}

const plural = (count, word) => `${count} ${word}${count === 1 ? "" : "s"}`;

export function explained({ findings, unknown, similar = [] }) {
  if (findings.length > 0) {
    const cards = findings.slice(0, MAX_CARDS).map((f) => card(f, "Cause", RED));
    const left = findings.length - cards.length;
    return answer({
      text: findings.length === 1 ? "I know this one!" : `I found ${plural(findings.length, "known error")}.` +
        (left > 0 ? ` These are the first ${cards.length}. For all of them, use Oopsdex on your computer.` : ""),
      cards,
    });
  }
  const buttons = [["Add this error", `${REPO}/issues/new?template=add_error.yml`], ["All errors", `${SITE}/errors/`]];
  if (similar.length > 0) {
    const links = similar.map((entry) => `- [${entry.title}](${SITE}/${entry.id}/)`).join("\n");
    return answer({
      text: `I'm not sure, but ${similar.length === 1 ? "this looks" : "these look"} similar:\n${links}\n` +
        "If it is something else, ask in the help channel.",
      buttons,
    });
  }
  if (unknown.length === 0) {
    return answer({ text: "I can't see an error in this text. Paste the lines that contain words like \"error\" or \"exception\".", buttons: buttons.slice(1) });
  }
  return answer({
    text: `I don't know this error yet:\n${quote(unknown[0])}` +
      "Ask in the help channel. When you have solved it, add it to the handbook: then I can help the next person.",
    buttons,
  });
}

export function checked(findings) {
  if (findings.length === 0) {
    return answer({
      text: "I found no known problem in this code. That doesn't prove it is secure: I only know the patterns in the handbook, and I read one line at a time.",
      buttons: [["What I can find", `${SITE}/security/`]],
    });
  }
  const cards = findings.slice(0, MAX_CARDS).map((f) => card(f, "Risk", YELLOW));
  return answer({
    text: `I found ${plural(findings.length, "possible problem")}${findings.length > cards.length ? `. These are the first ${cards.length}` : ""}. ` +
      "I can't know where a value comes from, so look at the code before you change it.",
    cards,
  });
}

export function task(issue) {
  if (!issue) {
    return say("Here are all open beginner tasks. Most are one small text file, and you don't need Go for them.", ["Show the tasks", TASKS]);
  }
  return say(
    `**${cut(issue.title.replace(/([\\*_~`|<>[\]])/g, "\\$1"), 300)}**\n` +
      "Want it? Write a comment on the task, so that nobody else starts with it too. You get the Contributor role when your pull request is merged.",
    ["Open this task", issue.html_url],
    ["All tasks", TASKS],
  );
}

// form opens a window with one large text box. A command itself has only one line.
export function form(id, title, label, description, placeholder) {
  return {
    type: 9,
    data: {
      custom_id: id,
      title,
      components: [{
        type: 18, // a label with a text box
        label,
        description,
        component: { type: 4, custom_id: "text", style: 2, required: true, max_length: 4000, placeholder },
      }],
    },
  };
}
