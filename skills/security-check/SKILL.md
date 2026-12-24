---
name: security-check
description: Finds possible security problems in a project's code with Oopsdex, decides which ones are real, and fixes those. Use when the user asks for a security check, or whether their code has vulnerabilities such as SQL injection, XSS or command injection, passwords and keys in the code, or packages with known problems. Works for PHP and Laravel, Node.js and React, Python and Django, Go, and Rust.
---

# Check a project for security problems

## 1. Run the check

Use the first way that works:

1. `oopsdex check --json <folder>`. If it says "Unknown command", it is too old.
2. With Go installed:
   `go run -C "${CLAUDE_PLUGIN_ROOT}" . check --json <absolute path of the folder>`
3. Read the files for the project's languages in
   `${CLAUDE_PLUGIN_ROOT}/handbook/security/`, and search the code for each `match`.

Exit code 1 means that it found something. It isn't a failure. Don't install Oopsdex
without asking.

Then look for packages with known problems: `oopsdex packages --json <folder>`. It sends the
names and versions of the packages to OSV.dev, and for PHP to Packagist. So tell the user
first, and leave it out if they don't want that. If it doesn't work, use the tool of the
project, like `npm audit` or `composer audit`.

## 2. Judge every result

Oopsdex reads one line at a time, so many results are fine. For each one, read the
code around it and follow the value back to where it comes from:

- **Real:** a visitor, another system or stored user content can control the value,
  and nothing makes it safe on the way.
- **Fine:** the value is fixed, comes from a fixed list, or is checked or escaped
  before. Name the line that makes it safe.
- **Unsure:** you couldn't follow it to the end. Say what is missing.

Never call a result real or fine only because of how the line looks.

Results from `security/secrets/` are passwords and keys. The line shows `[hidden]` on
purpose. Decide from the file and the names around it whether it is a real one or made up
for a demo, and never print the value.

Results of `packages` are known problems, but the app may not use the part that has it. Read
the link, search the code for that part, and say which one it is. If `malicious` is true, it
is always real: the package was made to attack people.

When one is real, look for the same mistake in the rest of the project. The check
misses code that is spread over several lines.

## 3. Report

Show the real ones first, the most dangerous at the top. For each: the file and
line, what an attacker could do in this app, and the fix. Then the unsure ones. Then
the fine ones in one line each, with the reason.

Never say that the project is secure. Say what was checked.

If the user only asked for a check, stop here and ask which ones to fix.

## 4. Fix

- Use the `fix` of the result, adapted to how the project already does things.
- Change only what the problem needs. Keep the behavior for normal users the same.
- Run the project's tests and then the check again.
- Never use `oopsdex:ignore` for a real problem. For a fine one, offer to add it
  with the reason: `oopsdex:ignore column comes from a fixed list`.

For a package, update to `update_to` with the package manager of the project, never by
changing the lock file by hand, and run the tests. If there is `newer_than` instead, look
whether a newer version than that exists. If there is neither, no fix is known: say so. A new first number can break code, so read
what changed and ask before that.

For a password or key, move it into a setting and don't repeat it in your answer. Tell the
user to replace it, because removing it from the code isn't enough: old commits still have
it. Only the user can do that. Never rewrite the history of the repository without asking.
