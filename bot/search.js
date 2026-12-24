// Finds errors and possible security problems in text that somebody pasted. It
// follows the same rules as internal/explain and internal/check. The tests compare
// both, so a pattern that works only in Go can't slip through.

// regexp turns a pattern of the handbook into one for JavaScript, which writes (?i) as a flag.
const regexp = (text) => text.startsWith("(?i)") ? new RegExp(text.slice(4), "i") : new RegExp(text);

// prepare makes the handbook ready for searching.
export function prepare(handbook) {
  const ready = (entry) => ({
    ...entry,
    match: entry.match.map(regexp),
    except: (entry.except ?? []).map(regexp),
  });
  const inErrors = similarTo(handbook.errors), inChecks = similarTo(handbook.checks);
  return {
    errors: handbook.errors.map(ready),
    checks: handbook.checks.map(ready),
    similar: (text) => best(inErrors(text)),
    // For a few words like "api key", which can be about an error or about security.
    similarInAll: (text) => best([...inErrors(text), ...inChecks(text)]),
  };
}

// Some patterns become slow on extremely long lines. The start is enough here.
const MAX_LINE = 1000;

function lines(text) {
  return text.split(/\r\n|\r|\n/).map((line) =>
    line
      .replace(/\x1b\[[^@-~]*[@-~]?/g, "") // terminal colors
      .replace(/[\x00-\x08\x0b-\x1f\x7f-\x9f]/g, "")
      .slice(0, MAX_LINE),
  );
}

// find returns where an entry starts in a line, or -1.
function find(entry, line) {
  for (const pattern of entry.match) {
    const at = line.search(pattern);
    if (at >= 0) return at;
  }
  return -1;
}

// The same as looksLikeError in internal/explain/explain.go.
const ERROR_WORDS = ["error", "Error", "ERR", "xception", "fatal", "Fatal", "FATAL", "panic:", "SQLSTATE"];
const MISSING_CLASS = /Class \S+ not found/;
const looksLikeError = (line) => ERROR_WORDS.some((word) => line.includes(word)) || MISSING_CLASS.test(line);

// explain returns the known errors in the order they appear. If there are none,
// unknown has up to three lines that look like an error.
export function explain(text, errors) {
  const found = new Map();
  const unknown = new Set();
  for (const line of lines(text)) {
    for (const entry of errors) {
      if (found.has(entry)) continue;
      const at = find(entry, line);
      if (at >= 0) found.set(entry, line.slice(at));
    }
    if (looksLikeError(line)) unknown.add(line.trim());
  }
  return {
    findings: [...found].map(([entry, line]) => ({ entry, line })),
    unknown: found.size > 0 ? [] : [...unknown].slice(0, 3),
  };
}

// Finds errors that look similar, for text that no pattern matches. It works like a search
// engine: a word that few entries have, like "circular", says more than one that many have.
// internal/explain/similar.go does the same in Go. If you change one, change both.

// Words that say nothing about an error, because they are everywhere.
const COMMON = new Set(("a an the of to in on is are was be by for with and or not it this that from at as has have " +
  "can cannot cant could no my your you after they its does doesn don t s if when " +
  "error errors exception fatal failed warning problem something nothing app code page").split(" "));

// wordsOf returns the words of a text: "java.lang.NullPointerException" is one word, and
// also gives java, lang, null and pointer.
function wordsOf(text) {
  const parts = text.replace(/([a-z])([A-Z])/g, "$1 $2").toLowerCase().match(/[a-z0-9]+/g) ?? [];
  const whole = text.toLowerCase().match(/[a-z0-9_.]*[a-z0-9]/g) ?? [];
  const words = [...parts, ...whole].filter((word) => word.length > 1 && !COMMON.has(word));
  return new Set(words.map((word) => word.length > 4 ? word.replace(/(ing|ed|es|s)$/, "") : word));
}

// sameWithTypo says whether only one letter is wrong, missing, extra or swapped.
function sameWithTypo(a, b) {
  if (Math.min(a.length, b.length) < 5 || Math.abs(a.length - b.length) > 1) return false;
  let i = 0;
  while (i < a.length && a[i] === b[i]) i++;
  const x = a.slice(i), y = b.slice(i);
  return x.slice(1) === y || x === y.slice(1) || x.slice(1) === y.slice(1) ||
    (x[0] === y[1] && x[1] === y[0] && x.slice(2) === y.slice(2));
}

const MAX_SIMILAR = 3;
const MAX_WORDS = 60; // of one line
const ENOUGH = 0.45; // how much of the text must be in the entry, from 0 to 1

function similarTo(errors) {
  // Where a word is in an entry says how much it counts.
  const entries = errors.map((entry) => {
    const words = new Map();
    const add = (text, weight) => {
      for (const word of wordsOf(text)) words.set(word, Math.max(weight, words.get(word) ?? 0));
    };
    add(entry.match.join(" ").replace(/\\./g, " "), 1);
    add(entry.found.join(" "), 0.9);
    add(`${entry.title} ${entry.id.replace(/[/-]/g, " ")}`, 0.8);
    add(`${entry.why} ${entry.fix}`, 0.35);
    return { entry, words };
  });
  const count = new Map(); // how many entries have a word
  for (const { words } of entries) {
    for (const word of words.keys()) count.set(word, (count.get(word) ?? 0) + 1);
  }
  const known = [...count.keys()];
  const rare = (word) => Math.log(1 + entries.length / (count.get(word) ?? 0.6));

  // similar returns the entries that fit, each with its score.
  return function similar(text) {
    const all = lines(text).filter((line) => line.trim() !== "");
    const pieces = [...new Set(all.filter(looksLikeError).map((line) => line.trim()))].slice(0, 3);
    if (all.length <= 5) pieces.push(all.map((line) => line.trim()).join(" ")); // people also search with a few words
    const found = new Map();
    for (const piece of pieces) {
      const words = [...wordsOf(piece)].slice(0, MAX_WORDS).map((word) =>
        count.has(word) ? [word, 1] : [known.find((other) => sameWithTypo(word, other)) ?? word, 0.8]);
      const total = words.reduce((sum, [word]) => sum + rare(word), 0);
      for (const { entry, words: has } of entries) {
        const score = words.reduce((sum, [word, sure]) => sum + (has.get(word) ?? 0) * sure * rare(word), 0) / total;
        if (score >= ENOUGH && score > (found.get(entry) ?? 0)) found.set(entry, score);
      }
    }
    return [...found];
  };
}

// best returns up to three entries, the best one first.
function best(scores) {
  const sorted = scores.sort((a, b) => b[1] - a[1]);
  return sorted.filter(([, score]) => score > sorted[0][1] * 0.6).slice(0, MAX_SIMILAR).map(([entry]) => entry);
}

const COMMENT_STARTS = ["//", "/*", "* ", "# ", "<!--", "{{--", "{/*"];
const IGNORE = "oopsdex:ignore";

// check returns the possible security problems in code. language is the folder in
// handbook/security, like "php".
export function check(code, language, checks) {
  const use = checks.filter((entry) => entry.id.startsWith(`security/${language}/`));
  const found = new Map();
  let ignoreNext = false;
  for (const line of lines(code)) {
    const ignore = ignoreNext;
    ignoreNext = line.includes(IGNORE);
    if (ignore || ignoreNext || COMMENT_STARTS.some((start) => line.trim().startsWith(start))) continue;
    for (const entry of use) {
      if (found.has(entry) || find(entry, line) < 0 || entry.except.some((e) => e.test(line))) continue;
      found.set(entry, line.trim());
    }
  }
  return [...found].map(([entry, line]) => ({ entry, line }));
}
