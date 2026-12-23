<img src="docs/logo.svg" alt="" width="110" align="right">

# Oopsdex

**Find out what is wrong with your app, why, and how to fix it.**

Oopsdex is a handbook of problems written by developers, for every stack:
Laravel, Django, Node, Docker, Go, Rust… Point it at a log or paste an error, and
get the cause and the fix. Point it at your project, and it shows possible
security problems in the code.

> 🚧 **Early stage.** `oopsdex explain`, `check` and `dashboard` work, and the handbook
> is small but growing. [Add an error you have solved](CONTRIBUTING.md#adding-an-error).

**[Join us on Discord](https://discord.gg/KgAMnmDbje)** to ask questions, share an error or build with us.

## Install

**Download it** (you don't need Go):

| System | File |
| --- | --- |
| Windows | [oopsdex_windows_amd64.exe](https://github.com/ultradevx/oopsdex/releases/latest/download/oopsdex_windows_amd64.exe) |
| macOS, Apple chip (M1 or newer) | [oopsdex_darwin_arm64](https://github.com/ultradevx/oopsdex/releases/latest/download/oopsdex_darwin_arm64) |
| macOS, Intel chip | [oopsdex_darwin_amd64](https://github.com/ultradevx/oopsdex/releases/latest/download/oopsdex_darwin_amd64) |
| Linux | [oopsdex_linux_amd64](https://github.com/ultradevx/oopsdex/releases/latest/download/oopsdex_linux_amd64) |

Rename the file to `oopsdex` (`oopsdex.exe` on Windows) and put it in a folder
that is in your `PATH`. On macOS and Linux, also run `chmod +x oopsdex`. The
files aren't signed yet, so Windows or macOS may warn you the first time. ARM
versions and checksums are on the
[releases page](https://github.com/ultradevx/oopsdex/releases/latest).

**Or install it with [Go](https://go.dev/dl/)** 1.24 or newer:

```sh
go install github.com/ultradevx/oopsdex@latest
```

## Use

```sh
oopsdex explain storage/logs/laravel.log     # a log file
npm run build 2>&1 | oopsdex explain         # what a command prints
oopsdex explain "npm error code ERESOLVE"    # an error you paste

oopsdex check                                # possible security problems in this folder
oopsdex check path/to/project                # or in another one

oopsdex dashboard                            # both for this folder, in one screen

oopsdex list                                 # everything in the handbook
oopsdex list laravel                         # only one stack
oopsdex show missing-app-key                 # one entry
```

For scripts and CI, add `--json` to `explain` or `check`. `explain` exits with 0 if
it knows the error and 1 if not. `check` exits with 0 if it found nothing and 1 if
it found possible problems. 2 always means that something went wrong.

## The problem

Every developer loses hours to errors like these:

```
SQLSTATE[HY000] [2002] Connection refused
npm error code ERESOLVE
ModuleNotFoundError: No module named 'cv2'
toomanyrequests: You have reached your pull rate limit
```

The fix is usually known. Someone, somewhere, already solved it. But the
answer is scattered across Stack Overflow threads, GitHub issues and old blog
posts, and the real error is often buried in a long build log or a huge log
file.

## How Oopsdex helps

```
$ oopsdex explain storage/logs/laravel.log

❌ Laravel can't reach the database server
   SQLSTATE[HY000] [2002] Connection refused (Connection: mysql, Host: 127.0.0.1, …
   (line 1,204, seen on 37 lines, last on line 9,881)

   Cause:
     Nothing is listening on the database host and port from your settings. The
     database is stopped, or `DB_HOST` or `DB_PORT` is wrong.

   Fix:
     1. Check that the database is running.
     2. Check `DB_HOST` and `DB_PORT` in `.env`. The error message shows the values
        Laravel really used.
     …
```

- **Works with any failure output:** error logs, build logs, CI logs, test
  output, or an error you paste in.
- **Reads huge log files** without loading them into memory, and shows an error
  that repeats 1,000 times only once.
- **Explains each error:** what it means, why it happens and how to fix it.
- **Runs on your computer.** The handbook is built into the program, so
  `explain` works offline. Your logs never leave your machine.

## Security checks

```
$ oopsdex check

Found: Express, Node.js
Read 12 files. Tests and installed packages are left out.

⚠️  Possible problem: A JavaScript variable is put directly into an SQL query
   core/appHandler.js:10
     var query = "SELECT name,id FROM Users WHERE login='" + req.body.login + "'";

   Risk:
     If the variable comes from a visitor, they can change the query. They could
     read other people's data, log in as someone else or delete tables.

   Fix:
     1. Write a placeholder and pass the value separately:
     …
```

There are five checks for each of Laravel/PHP, Node.js/React,
Django/Python, Go and Rust, for problems like SQL injection, unescaped HTML and
system commands built from input.

**What it can't do:** Oopsdex reads one line at a time. It doesn't know where a value
comes from, so some results are fine, and it misses problems that it has no pattern
for. "Nothing found" doesn't mean that an app is secure. If a result is fine, add a
comment to the line: `oopsdex:ignore` and the reason.

## Dashboard

`oopsdex dashboard` finds the logs of your project, and shows the known errors and the
possible security problems in one terminal screen:

![The dashboard shows six errors of the project my-shop, with the file of each one](docs/dashboard.png)

Press Enter to see the cause or risk, the fix and every place. It reads `*.log` in the
project folder and in folders called `log` or `logs` (like Laravel's `storage/logs`),
plus `npm-debug.log` and `yarn-error.log`. It never changes your files and works offline.
Of a very large log, it reads the last 20 MB; `oopsdex explain` reads all of it.

## Skills for Claude Code

If you use [Claude Code](https://code.claude.com), it can use Oopsdex for you:

```
/plugin marketplace add ultradevx/oopsdex
/plugin install oopsdex@oopsdex
```

| Skill | Its one job |
| --- | --- |
| [`explain-error`](skills/explain-error/SKILL.md) | Finds the cause of an error and fixes it |
| [`security-check`](skills/security-check/SKILL.md) | Runs the security checks, decides which results are real, and fixes those |
| [`add-error`](skills/add-error/SKILL.md) | Turns an error you solved into a handbook entry |
| [`add-security-check`](skills/add-security-check/SKILL.md) | Writes a new security check and tests it |

Claude picks the right one when you ask, for example "why does this fail?". You can
also start one yourself: `/oopsdex:security-check`. The skills include the handbook, so
they work without installing Oopsdex. Unlike the `oopsdex` command, which works
offline, Claude Code sends the code and logs it reads to its AI model.

## The handbook: written by developers, for developers

Oopsdex's knowledge lives in small, reviewed files in this repo, organized
by stack, like [tldr-pages](https://github.com/tldr-pages/tldr):

```
handbook/errors/
  php/laravel/sqlstate-2002-connection-refused.md
  php/composer/requirements-could-not-be-resolved.md
  python/module-not-found.md
  js/npm/eresolve.md
  docker/pull-rate-limit.md
  go/missing-go-sum-entry.md
```

Each file describes one error: the message, its cause and the fix. For
example, see
[missing-app-key.md](handbook/errors/php/laravel/missing-app-key.md?plain=1).

**You don't need to know Go to contribute.** Hit an error at work and solved
it? Add an entry so the next developer doesn't lose the same hours. Laravel
developers cover Laravel, Django developers cover Django, and translators can
make the explanations readable in other languages.

Every entry is reviewed before it's merged. Many are also proven: we cause the error in
a real app, apply the fix and check that the error is gone. For security checks, we attack
the app before and after the fix. **[See the evidence](labs/evidence/README.md).**

## Roadmap

**Works today**

- [x] `oopsdex explain`: finds and explains errors in logs, command output or pasted text
- [x] 22 errors for Laravel, PHP, Node, npm, Python, Docker and Go
- [x] `oopsdex check`: 27 security checks for Laravel/PHP, Node.js/React, Django/Python, Go and Rust
- [x] `oopsdex dashboard`: errors and security problems in one terminal screen
- [x] [Test apps](labs) for Laravel, Node.js and React, Django, Go, and Rust, which prove the handbook with real errors and real attacks
- [x] Four skills for Claude Code
- [x] Downloads for Windows, macOS and Linux

**Next, in this order**

- [ ] `oopsdex watch`: shows your app's requests and responses while you develop,
  and marks unknown destinations
- [ ] A website with one page per error

**Later:** translations, hiding secrets when you share a log, and integrations with
VS Code and GitHub Actions.

[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) explains how it all fits together.
Have an opinion on what should come first? Tell us in
[Discussions](../../discussions).

## Outage check (prototype)

Sometimes the error isn't yours. This finds the cloud services a project uses
(GitHub, npm, Docker Hub, Vercel, OpenAI, Stripe…) and asks their public status
pages whether they are down. Unlike `explain`, it needs internet.

```sh
oopsdex scan path/to/your/project   # check the services a project uses
oopsdex status                      # check every service Oopsdex knows
oopsdex serve                       # the same as a web page at http://localhost:8080
```

## Contributing

All contributions are welcome. Start with [CONTRIBUTING.md](CONTRIBUTING.md),
look for issues labeled
[`good first issue`](../../issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22),
or share your ideas in [Discussions](../../discussions).

## License

[MIT](LICENSE)
