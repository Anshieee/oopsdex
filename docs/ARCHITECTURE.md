# How Oopsdex is built

> **Oopsdex tells you what is wrong with your app, why, and how to fix it.**

Every feature works the same way:

```
read something  →  check it against the handbook  →  report what was found
```

`oopsdex explain` reads logs. `oopsdex check` and `oopsdex watch` read code. `oopsdex
packages` is the exception: it reads lists of packages, and checks them against public lists.
`oopsdex dashboard` does the first two for a whole project.

## Folders

| Folder | What is in it |
| --- | --- |
| `handbook/errors/` | One file per error message. **This is what most people contribute.** |
| `handbook/security/` | One file per security check |
| `handbook/services/` | One file per online service, with its addresses |
| `skills/` | Instructions that let Claude Code use Oopsdex, one job per skill |
| `.claude-plugin/` | Lets people install the skills from this repo |
| `labs/` | Test apps that prove the handbook, and the evidence |
| `bot/` | Oopsie, the bot of our Discord server |
| `website/` | Turns the handbook into our website, with one page per entry |
| `website/browser/` | The part of Oopsdex that the page `check/` runs in the browser |
| `main.go` | Starts the program and builds the handbook into it |
| `internal/cli/` | The commands and what they print |
| `internal/handbook/` | Reads the entries and checks them for mistakes |
| `internal/logs/` | Reads logs of any size and encoding |
| `internal/explain/` | Finds known errors in a log, or in all logs of a project |
| `internal/check/` | Finds possible security problems in code |
| `internal/changes/` | Asks Git which lines are new or changed, for `check --since` |
| `internal/watch/` | Finds the outside addresses in code and settings |
| `internal/packages/` | Finds the packages of a project that have known security problems |
| `internal/requests/` | Passes requests on to an app, and hides the secrets in what it shows |
| `internal/dashboard/` | Shows errors, security problems and requests in one terminal screen |
| `internal/project/` | Reads a project's own code, and knows its frameworks |
| `internal/outage/` | Checks whether services like GitHub or npm are down |
| `internal/update/` | Finds out whether this copy of Oopsdex is old |
| `scripts/` | Building releases, creating starter issues, and news for our Discord server |

Each folder in `internal/` has one job and its own tests. `cli` uses the others,
and they never use `cli`:

```
main → cli ─→ dashboard → explain, check, project, requests
           ├→ explain   → handbook, logs, project
           ├→ check     → handbook, logs, project
           ├→ changes
           ├→ watch     → handbook, project
           ├→ packages  → project
           ├→ outage    → project
           └→ update

website/browser → check, packages, project, handbook

project → logs
```

## Rules

1. **Knowledge goes in the handbook, not in Go code.** Someone who knows Django
   but not Go must be able to add a Django error.
2. **Adding a framework means adding files.** If it needs a change in the
   program, the program is missing something general.
3. **What Oopsdex reads stays on the user's computer.** This is also true for the website. `explain`, `check`
   and `watch` never use the network. `watch -- <command>` only passes on what the app sends. A command that needs it says so in its help. `packages` also says what it
   sends before the result. The page `check/` asks about packages only after a click.
   So Oopsdex never looks for updates by itself: only `oopsdex update` asks GitHub. The hint
   that a copy is old comes from the date of the program file.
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

`mistakes_test.go` in `internal/check` has a list of typical mistakes. It shows how many we
find, and fails if one is no longer found.

With `--since`, it reads the project as before. Then it leaves out every place on a line that
`internal/changes` doesn't know as new. That package starts Git, so the website can't use it.

The checks in `handbook/security/secrets/` look for passwords and keys, and differ a little:

- They read every text file, also comments.
- `gitignore.go` in `internal/project` knows which files Git ignores. Those stay on this
  computer, so a password in them is fine. Its test asks Git about the same files.
- A secret never leaves `internal/check`. `hideSecrets` cleans each line before it goes into
  the report, so the terminal, the dashboard and `--json` can't show one by mistake.

## How `oopsdex packages` works

Thousands of people keep public lists of security problems in packages. We use those and
don't copy them into the handbook, because they change every hour.

- `packages.go` finds the lists of a project, like `package-lock.json`. Its table `formats`
  has every kind. To support a new one, add a line there and a function in `formats.go`.
- `settings.go` decides which packages are private. Many lists don't say it, so it reads the
  settings of the package manager, like `.npmrc`, also in the home folder.
- `osv.go` asks OSV.dev, and `packagist.go` asks Packagist about PHP packages. Both have some
  problems under different names, and `merge` makes one out of them. Then it asks about the
  version that it wants to suggest, because that can have problems of its own.
- `version.go` compares versions, to pick the update. For npm, Python, Go and Rust, OSV.dev
  itself decides which versions have a problem. For Packagist we do, because it answers with
  ranges like `>=7.4.0,<7.4.27`.

Three rules keep it honest:

- **Send as little as possible.** Only names and versions. The name of a private package can
  be a secret, so it stays here if the list or the settings say where the package comes from.
  `TestSent` compares every byte that is sent, and `TestPrivateNames` has the ways to use a
  private registry.
- **Not checked is never fine.** Without internet or without anything to check, the exit code
  is 2. A list that can't be read is always named, and the exit code is 2, or 1 if another
  list has problems.
- **Use what the package manager reads.** A lock file has the exact versions, also of the
  packages that other packages need. `package.json` has only wishes like `^4.17.0`.

## How the check on the website works

The page [check/](https://ultradevx.github.io/oopsdex/check/) runs `internal/check` and
`internal/packages` in the browser. Nothing is written twice, so a new security check is there
a few minutes after the merge. It finds the same as in the terminal, if people open the main
folder of a project: a browser can't see a `.git` or `.gitignore` in a folder above.

- `website/browser/main.go` is a normal program that prints JSON. `website/check.go` compiles
  it to WebAssembly, which browsers can run.
- `static/check/files.js` shows it a folder, a ZIP or a file as a disk. Go asks for each file,
  so JavaScript doesn't need to know which ones are read, and `node_modules` is never opened.
- `static/check/worker.js` runs it beside the page, so the page doesn't freeze. After a click on
  "Ask", it sends exactly the list of packages that the page has shown.
- `static/check/report.js` shows the result. Text from a project is always text there, never
  HTML.
- `send_js.go` in `internal/packages` asks with the browser's `fetch`. With `net/http`, the
  download would be twice as large.

People give this page their code. So a rule in the page, `checkPolicy`, makes the browser block
requests to other websites, except to OSV.dev and Packagist. `browser.test.js` tries to get out in
nine ways, once with the rule and once without it. Three details matter there:

- The worker must start from a `blob:` address. One from a normal file doesn't get the rule.
- `TestCheckPolicy` compares the rule word for word, so nobody weakens it by accident.
- The rule can't stop a script that opens another page or uses WebRTC. So look closely at every
  change of the scripts in `static/check/`, and of `static/page.js`.

The page only sees what people open, so no `.npmrc` in the home folder or in a folder above, and
Safari hides all files that start with a dot. That's why it warns about private packages, and can
show all names before it sends them.

## How `oopsdex watch` works

It reads the same files as `check`, plus settings like `.env`:

- `line.go` finds the addresses in one line of code.
- `judge.go` decides what to say about an address: look at it, unknown or known.
- `watch.go` does that for a whole project.

Two rules keep it honest. If it isn't sure whether something is an address, it shows it:
one too many is better than a hidden one. And it keeps only the host name and the place,
never the line, because an address can contain a password.

With a command (`oopsdex watch -- npm run dev`), it starts the app and watches it:

- `live.go` starts the app with settings like `HTTPS_PROXY`, collects what it contacts and
  looks up each address in the code. One that isn't there often comes from a package.
- `proxy.go` passes the requests on. It listens only on this computer, and it uses the proxy
  of the computer itself if there is one.

Encrypted requests stay encrypted. To read them, people would have to trust a certificate
of ours, and a mistake there could make their computer less safe. The app's own output and
exit code stay as they are; Oopsdex writes to the error output.

## How `oopsdex dashboard` works

It doesn't find anything itself. `explain`, `check` and `requests` do, and the dashboard
shows what they return. The package has three parts:

- `content.go` and `requests.go` turn the results into lists.
- `screen.go` and `draw.go` hold the state and draw it as rows of text. They don't know
  about a terminal, so the tests press keys and read the screen.
- `run.go` and `terminal.go` connect that to a real terminal. They put it back as it was
  at the end, also after a signal or a crash.

Log lines and file names come from outside and could contain codes that control the
terminal. So text is cleaned before it is laid out, and `encode` cleans it once more: it
is the only function that writes terminal codes.

### The requests to an app

With `--app 8000`, `internal/requests` opens a second port on this computer and passes
everything on to the app. The browser and the app get exactly what the other one sent.

- `recorder.go` passes requests on and keeps the newest 200 in memory. It refuses requests
  under another name than this computer's, so a website can't use it to read the app.
- `body.go` lays out JSON, forms and text. JSON that was cut at the end works too.
- `hide.go` hides secrets **before** a request gets into the list. It goes by the name
  (`password`, `X-Api-Key`), by the look (`ghp_…`), and by what it has seen: a password
  that the app sends back in its answer is hidden there too.

If you find a secret that isn't hidden, add its name to `secretNames` and an example to
`hide_test.go`.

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

## How similar errors are found

First, `explain` tries the patterns of the handbook. A match is a sure answer. If there is
none, it looks for entries that use the same words, like a search engine:

- A word that few entries have, like `circular`, counts more than one that many have.
- A word in the pattern counts more than one in the explanation.
- One wrong letter in a word is fine.

This is only a guess. So we always say "looks similar", and `--json` leaves it out. In a log,
only lines that look like an error are searched, because healthy lines use the same words.

On the website, a search with a few words also looks through the security checks.

`similar.go` does this in the program, and `bot/search.js` does the same for the bot and the
website. The searches in [`searches.json`](../internal/explain/testdata/searches.json) test
how good it is, and that both find the same. If a search doesn't find what it should, add
it there.

## How the Discord bot works

[`bot/`](../bot) answers commands like `/explain` in our Discord server. Discord sends
each command as a web request to Cloudflare Workers, a free service that runs small
programs. So there is no server that has to stay on, and nothing that people paste is saved.

It is written in JavaScript, because Go programs are too large for the free plan. Both
use the same handbook: `go run ./bot` turns it into JSON. The tests check that every
example gives the same result in JavaScript, so the answers can't drift apart.
