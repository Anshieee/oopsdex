---
name: add-security-check
description: Writes a new security check for the Oopsdex handbook, tests it on unsafe and safe code and on a real project, and opens a pull request if the user agrees. Use when the user wants to add or contribute a security check to Oopsdex.
---

# Add a security check to the Oopsdex handbook

A check is one small Markdown file with a pattern for risky code. A check that reports
good code does harm, because people stop reading the results.

## 1. Agree on the problem

You need one clear problem in one language: the risky code, what an attacker could do
with it, and the safe way from the official docs. Look the safe way up. Don't write it
from memory.

A check sees **one line at a time**. If the problem can't be seen in one line, say so
and stop. It doesn't fit.

## 2. Get the current handbook

If you are already in a copy of `ultradevx/oopsdex`, use it, on a new branch.
Otherwise make one in a temporary folder, never inside the user's project:
`git clone --depth 1 https://github.com/ultradevx/oopsdex`

Don't write into `${CLAUDE_PLUGIN_ROOT}`. An update would delete it.

Search `handbook/security/` for the problem. If a check exists, improve that one.

## 3. Write it

Read "Adding a security check" in `CONTRIBUTING.md` and one check of the same
language. Then copy `handbook/security/_template.md` to
`handbook/security/<stack>/<short-name>.md`.

- `unsafe`: the different ways people really write the mistake, one for each `match`.
- `safe`: the fixed version, and good code that looks similar.
- Never use code from a private project as an example. Write your own.
- For a password or key, use `handbook/security/secrets/` and read "Passwords and keys" in
  `CONTRIBUTING.md`. Make up the example, never use a real key.

## 4. Test it

1. `go test -run TestHandbook ./internal/handbook`
2. `go run . check <folder>` on at least one real project in that language, like the
   user's own or a well-known open-source one. Read every result of the new check.
   If more than about half are fine code, make the pattern stricter and repeat.

Without Go, say that step 2 wasn't done.

## 5. Share it, only if the user agrees

Show the whole file and say that it will be public. Wait for a clear yes. Then:

- **With `gh` signed in:** fork the repo, push a branch and open a pull request. Fill
  in the pull request template honestly. Say which kind of project you tried it on
  and how many results were real, but don't name a private project.
- **Without `gh`:** give the user the file and this link, where they can paste it:
  `https://github.com/ultradevx/oopsdex/new/main?filename=handbook/security/<stack>/<short-name>.md`

Give the link to the pull request. Never merge it.

If you found a real problem in somebody else's project, don't write about it in
public. Tell the user to report it privately to that project.
