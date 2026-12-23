---
name: add-error
description: Turns an error that was just solved into an entry for the Oopsdex handbook, tests it, and opens a pull request if the user agrees. Use when the user wants to add or contribute an error to Oopsdex.
---

# Add an error to the Oopsdex handbook

An entry is one small Markdown file. People will trust it, so write only what you know
is true.

## 1. Collect the facts

You need these three things. Take them from the conversation, or ask:

- the exact error line, as the program printed it
- the cause
- the fix, and whether it was really tried

Never invent an error line. If nobody has tried the fix, it must come from the
official docs, with the link.

## 2. Get the current handbook

If you are already in a copy of `ultradevx/oopsdex`, use it, on a new branch.
Otherwise make one in a temporary folder, never inside the user's project:
`git clone --depth 1 https://github.com/ultradevx/oopsdex`

Don't write into `${CLAUDE_PLUGIN_ROOT}`. An update would delete it.

Search `handbook/errors/` for the message. If an entry already exists, stop and say
so, or improve that one.

## 3. Write it

Read "Adding an error" in `CONTRIBUTING.md` and one entry of the same stack. Then
copy `handbook/errors/_template.md` to `handbook/errors/<stack>/<short-name>.md`.

- `match`: only the part that is the same for everyone. No paths, names or versions.
- Remove everything private from the example and the text: names, domains, addresses,
  keys, paths of the user's computer or company.
- Short sentences and simple words. Many readers aren't native English speakers.

## 4. Test it

With Go installed: `go test -run TestHandbook ./internal/handbook`, then
`go run . explain "<the real error line>"`, which must show the new entry.
Without Go, say that the tests will run on the pull request.

## 5. Share it, only if the user agrees

Show the whole file and say that it will be public. Wait for a clear yes. Then:

- **With `gh` signed in:** fork the repo, push a branch and open a pull request.
  Fill in the pull request template honestly, including whether the fix was tried.
- **Without `gh`:** give the user the file and this link, where they can paste it:
  `https://github.com/ultradevx/oopsdex/new/main?filename=handbook/errors/<stack>/<short-name>.md`

Give the link to the pull request. Never merge it.
