# How Oopsdex is built

> **Oopsdex tells you what is wrong with your app, why, and how to fix it.**

Every feature works the same way:

```
read something  →  check it against the handbook  →  report what was found
```

`oopsdex explain` reads logs. `oopsdex check` reads code. `oopsdex dashboard` does both
for a whole project.

## Folders

| Folder | What is in it |
| --- | --- |
| `handbook/errors/` | One file per error message. **This is what most people contribute.** |
| `handbook/security/` | One file per security check |
| `skills/` | Instructions that let Claude Code use Oopsdex, one job per skill |
| `.claude-plugin/` | Lets people install the skills from this repo |
| `labs/` | Test apps that prove the handbook, and the evidence |
| `bot/` | Oopsie, the bot of our Discord server |
| `main.go` | Starts the program and builds the handbook into it |
| `internal/cli/` | The commands and what they print |
| `internal/handbook/` | Reads the entries and checks them for mistakes |
| `internal/logs/` | Reads logs of any size and encoding |
| `internal/explain/` | Finds known errors in a log, or in all logs of a project |
| `internal/check/` | Finds possible security problems in code |
| `internal/dashboard/` | Shows the results of both in one terminal screen |
| `internal/project/` | Knows which files are a project's own code, and its frameworks |
| `internal/outage/` | Checks whether services like GitHub or npm are down |
| `scripts/` | Building releases, creating starter issues, and news for our Discord server |

Each folder in `internal/` has one job and its own tests. `cli` uses the others,
and they never use `cli`:

```
main → cli ─→ dashboard → explain, check, project
           ├→ explain   → handbook, logs, project
           ├→ check     → handbook, logs, project
           └→ outage    → project
```

## Rules

1. **Knowledge goes in the handbook, not in Go code.** Someone who knows Django
   but not Go must be able to add a Django error.
2. **Adding a framework means adding files.** If it needs a change in the
   program, the program is missing something general.
3. **What Oopsdex reads stays on the user's computer.** `explain` and `check` never
   use the network. A command that needs it says so in its help.
4. **Say only what we know.** Oopsdex reports a "possible problem". It never says
   that an app is secure.
5. **No empty folders.** A folder is added together with the first thing in it.
6. **Few dependencies.** Today there is one: `golang.org/x/term` from the Go team, which
   reads single keys on every system. A new one needs a good reason in its pull request.

## How `oopsdex check` works

It reads a project's own code line by line and tries the checks for that kind of
file. That is simple, fast, and lets anyone add a check, but it can't follow a value
through the program. So every check proves two things in the tests: it finds its
`unsafe` code and leaves its `safe` code alone. New checks are also tried on real
projects, because false alarms make people stop reading.

## How `oopsdex dashboard` works

It doesn't find anything itself. `explain` and `check` do, and the dashboard shows what
they return. The package has three parts:

- `content.go` turns the results into two lists.
- `screen.go` and `draw.go` hold the state and draw it as rows of text. They don't know
  about a terminal, so the tests press keys and read the screen.
- `run.go` and `terminal.go` connect that to a real terminal. They put it back as it was
  at the end, also after a signal or a crash.

Log lines and file names come from outside and could contain codes that control the
terminal. So text is cleaned before it is laid out, and `encode` cleans it once more: it
is the only function that writes terminal codes.

## How the skills work

A skill is a Markdown file that Claude Code reads when it fits the user's question.
Oopsdex finds a problem, and the skill tells Claude how to confirm it and fix it in
that project. Skills never repeat what the handbook says. They read it, so one skill
works for every framework.

`plugin.json` has no `version` on purpose. Claude Code then treats every commit on
`main` as a new version, so people get new handbook entries when the plugin updates.

## How the labs work

[`labs/`](../labs) has one small app per framework. It installs the newest official
version; we don't fork or copy frameworks. `labs/run.sh` causes each error on purpose,
checks that Oopsdex recognizes it, applies the fix from the handbook and checks that the
error is gone. For a security check it attacks the app before and after the fix. The
commands, output and versions are saved in `labs/evidence/`.

They run on GitHub when a pull request changes them, and every Monday with the newest
versions, because messages change: older npm versions wrote `npm ERR!`, newer ones write
`npm error`. They aren't required for merging, so a new framework version can't block a
pull request that has nothing to do with it.

A framework is called **supported** once its lab passes. New entries don't need a case,
but they stay marked as "not tested yet" until they have one.

## How the Discord bot works

[`bot/`](../bot) answers commands like `/explain` in our Discord server. Discord sends
each command as a web request to Cloudflare Workers, a free service that runs small
programs. So there is no server that has to stay on, and nothing that people paste is saved.

It is written in JavaScript, because Go programs are too large for the free plan. Both
use the same handbook: `go run ./bot` turns it into JSON. The tests check that every
example gives the same result in JavaScript, so the answers can't drift apart.

## What comes next

These parts don't exist yet. They are written down so that new work fits them.

### Live requests: `oopsdex watch`

First, a list of the outside addresses that a project's code talks to. Then, live:
each request and response of an app while you develop it, with a mark on
destinations that you haven't approved. It can say that an address is unknown,
not that it belongs to an attacker. Requests contain passwords and personal data,
so they stay on the computer, secrets are hidden, and old ones are deleted.
