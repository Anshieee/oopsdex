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
  return { errors: handbook.errors.map(ready), checks: handbook.checks.map(ready) };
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
