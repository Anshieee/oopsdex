<p align="center"><img src="docs/logo.svg" alt="" width="120"></p>

<h1 align="center">Oopsdex</h1>

<p align="center"><b>Find out what is wrong with your app, why, and how to fix it.</b></p>

Oopsdex is a handbook of problems written by developers, for every stack:
Laravel, Django, Node, Docker, Go, Rust… Point it at a log or paste an error, and
get the cause and the fix. Point it at your project, and it shows possible
security problems in the code, known ones in the packages it installs, and the
outside addresses that it talks to.

> 🚧 **Early stage.** `oopsdex explain`, `check`, `packages`, `watch` and `dashboard` work, and the
> handbook is small but growing. [Add an error you have solved](CONTRIBUTING.md#adding-an-error).

**[Paste your error](https://ultradevx.github.io/oopsdex/)** or **[check your project](https://ultradevx.github.io/oopsdex/check/)** on our website, without installing anything. Your code stays on your device.
**[Join us on Discord](https://discord.gg/KgAMnmDbje)** to ask questions, share an error or build with us.

## Install

The [install page](https://ultradevx.github.io/oopsdex/install/) has one command for each system.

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

**To update,** run `oopsdex update`. It asks GitHub for the newest version and shows the
command for your computer.

## Use

```sh
oopsdex explain storage/logs/laravel.log     # a log file
oopsdex explain laravel.log.2.gz             # also a compressed one
npm run build 2>&1 | oopsdex explain         # what a command prints
oopsdex explain "npm error code ERESOLVE"    # an error you paste
oopsdex explain "circular import"            # or search with a few words

oopsdex check                                # possible security problems in this folder
oopsdex check path/to/project                # or in another one
oopsdex check --since main                   # only on lines that changed since your branch left main

oopsdex packages                             # known security problems in installed packages (needs internet)

oopsdex watch                                # the outside addresses in this folder's code
oopsdex watch -- npm run dev                 # start your app and see which ones it contacts

oopsdex dashboard                            # errors and security problems, in one screen
oopsdex dashboard --app 8000                 # also the requests to your app on this port

oopsdex list                                 # everything in the handbook
oopsdex list laravel                         # only one stack
oopsdex show missing-app-key                 # one entry

oopsdex update                               # is there a newer version? (needs internet)
```

**To complete commands and entries with the Tab key,** add one line to the settings of your
shell, and open a new terminal. Then `oopsdex show missing-a` + Tab gives `missing-app-key`.

| Shell | File | Line |
| --- | --- | --- |
| Bash | `~/.bashrc` | `eval "$(oopsdex completion bash)"` |
| Zsh | `~/.zshrc` | `eval "$(oopsdex completion zsh)"` |
| fish | `~/.config/fish/config.fish` | `oopsdex completion fish \| source` |
| PowerShell | the file that `$PROFILE` shows | `oopsdex completion powershell \| Out-String \| Invoke-Expression` |

For scripts and CI, add `--json` to `explain`, `check`, `packages` or `watch`. `explain` exits with 0 if
it knows the error and 1 if not, also if it only found a similar one. `check` exits with 0 if it found nothing and 1 if
it found possible problems, and `packages` does the same. `watch` exits with 1 if there is an address that you should
look at. 2 always means that something went wrong.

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
- **Finds similar errors** if the message is a bit different or has a typing mistake. It
  always says when it isn't sure.
- **Runs on your computer.** The handbook is built into the program, so
  `explain` works offline. Your logs never leave your machine.

## Security checks

```
$ oopsdex check

Found: Express, Node.js
Read 12 code files. Tests and installed packages are left out.
Looked for passwords and keys in 9 other files too.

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

There are checks for Laravel/PHP, Node.js/React, Django/Python, Go and Rust, for problems
like SQL injection, unescaped HTML and system commands built from input.

**[Do the same in your browser](https://ultradevx.github.io/oopsdex/check/)**, without installing
anything. Open a folder, a ZIP or a file like `package-lock.json`. Your code stays on your device:

![The page shows an AWS key in the code, with the key hidden, the risk and the fix](docs/check.png)

**Passwords and keys** are found in every language and in settings files: keys of AWS, Stripe,
GitHub and AI services, private keys, and passwords in the code. Oopsdex never shows them,
only the place:

```
⚠️  Possible problem: An AWS access key is in the code
   src/upload.js:3
     const s3 = new S3Client({ credentials: { accessKeyId: "AKIA[hidden]", …
```

A file that Git ignores, like your own `.env`, is fine. If Git does **not** ignore it, Oopsdex
tells you. It only reads the files as they are now, not the old commits.

**Only what you changed:** a big old project can have many results on the first day.
`oopsdex check --since main` shows only those on lines that are new or changed since your
branch left `main`, also without a commit. It needs Git. In CI, get all commits first, and
use `origin/main`.

**What it can't do:** Oopsdex reads one line at a time. It doesn't know where a value
comes from, so some results are fine, and it misses problems that it has no pattern
for. "Nothing found" doesn't mean that an app is secure. If a result is fine, add a
comment to the line: `oopsdex:ignore` and the reason.

## Packages with known problems

Most of the code in your app isn't yours: it comes from packages. When somebody finds a
security problem in one, it goes on a public list. This shows which of yours are on it:

```
$ oopsdex packages

Found 1 list of packages: package-lock.json
Lists in folders for tests are left out.
Asking OSV.dev about 412 packages. It gets the names and versions, and nothing else.

⚠️  lodash 4.17.15: 5 known security problems
   package-lock.json

     high      Command Injection in lodash
               https://osv.dev/vulnerability/GHSA-35jh-r3h4-6jhm
     …

   Fix:
     Update to 4.18.1 or newer:
     npm update lodash
```

One command for all of these, also if your project has several:

| Language | Lists it reads |
| --- | --- |
| JavaScript | `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`, `bun.lock` |
| PHP | `composer.lock` |
| Python | `requirements.txt`, `uv.lock`, `poetry.lock` |
| Go, Rust | `go.mod`, `Cargo.lock` |

**It needs internet, and it says what it sends:** the names and versions of your packages, to
[OSV.dev](https://osv.dev), a free public list that Google runs. For PHP, it also asks
[Packagist](https://packagist.org), where the packages come from, because new problems are
there days earlier. Your code, your file names and the name of your project stay on your
computer.

**Names of private packages aren't sent** if the list says that they come from another place,
like a private registry, or if your settings say it: `.npmrc`, `.yarnrc.yml`,
`pnpm-workspace.yaml`, `--index-url` in requirements files, and `GOPRIVATE`. With
`--extra-index-url`, nobody can tell which packages come from there, so all names are sent.

## Who does your app talk to?

`oopsdex watch` lists every outside address in your code and settings, with the file
and line:

```
$ oopsdex watch

Read 42 files and found 4 outside addresses.
Tests, documentation, installed packages and links to click are left out.

⚠️  Look at these
   webhook.site  (Webhook.site: shows the requests that it receives)
     Whoever made this address can read everything that is sent to it. It is for tests, not for a finished app.
     app/Jobs/SendReport.php:31

❔ Do you know these?
   api.some-company.com
     app/Services/Rates.php:12
   my-shop.s3.amazonaws.com  (Amazon Web Services: files, databases and servers)
     Anybody can get an address or an account there. Check that this one is yours.
     config/filesystems.php:52

✅ Known
   api.stripe.com  (Stripe: payments)
     app/Services/Payment.php:20
```

It also points out bare IP addresses, `http://` without encryption, and addresses that
are written to look like another one, like `https://api.stripe.com@other.com`. It shows
only the name of the computer, never the whole address, because that can contain a key.

**What it can't do:** it reads only your own code, not installed packages. It can't show an
address that the app puts together while it runs, or one that somebody hides on purpose. If
an address is fine, add `oopsdex:ignore` and the reason in a comment.

### While your app runs

Put `--` and the command that starts your app after it. Then use your app, and stop it as
usual, for example with Ctrl+C:

```
$ oopsdex watch -- npm run dev

oopsdex: ✅ api.stripe.com  (Stripe: payments)
oopsdex: ❔ stats.some-company.com
^C
oopsdex: the app contacted 2 outside addresses.

❔ Do you know these?
   stats.some-company.com
     4 connections
     Not found in your code. An installed package or a tool can be the reason.

✅ Known
   api.stripe.com  (Stripe: payments)
     1 connection
     src/payment.js:20
```

This also shows what **installed packages** contact. It works by giving your app a proxy on
your own computer. It sees which computer the app talks to, but not the content, because
that is encrypted. Nothing is saved or sent to us.

| Works | Doesn't use the proxy, so it isn't shown |
| --- | --- |
| Node.js 22.21, 24 or newer: `fetch`, `http`, `https` | Older versions of Node.js |
| PHP: Laravel's `Http`, Guzzle, `curl` | PHP: `file_get_contents` |
| Python: `requests`, `httpx`, `urllib` | Python: `aiohttp` |
| Go: `net/http`. Rust: `reqwest` | Databases, Java, and what the browser itself loads |

Harmful code can avoid the proxy on purpose. So an empty list doesn't prove that an app is
safe.

The known services are small files in [`handbook/services/`](handbook/services).
[Add one that you use](CONTRIBUTING.md#adding-a-service): it takes five minutes.

## Dashboard

`oopsdex dashboard` finds the logs of your project, and shows the known errors and the
possible security problems in one terminal screen:

![The dashboard shows six errors of the project my-shop, with the file of each one](docs/dashboard.png)

Press Enter to see the cause or risk, the fix and every place. It reads `*.log` in the
project folder and in folders called `log` or `logs` (like Laravel's `storage/logs`),
plus `npm-debug.log` and `yarn-error.log`. It never changes your files and works offline.
Of a very large log, it reads the last 20 MB; `oopsdex explain` reads all of it.

### The requests to your app

Start your app as usual. Then give the dashboard its port, the number at the end of its
address:

```
oopsdex dashboard --app 8000
```

It shows you a second address for your app, like `http://localhost:18000`. Use your app
there, and each request appears in the dashboard. Enter shows what was sent and what the
app answered, laid out to be read:

![A login request that failed. The password is hidden](docs/requests.png)

- **It works with every framework,** and you don't change anything in your app.
- **Secrets are hidden:** what looks like a password, token or cookie. Oopsdex can't know
  every secret, and names or emails stay visible. Look before you share your screen.
- **Nothing is saved.** The newest 200 requests stay in memory until you quit.
- **Only your own computer can open it.** It is for development, not for live websites.

Scripts, styles and images are left out unless they fail. Requests that a page sends
straight to another address, like an API on another port, don't appear.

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
they work without installing Oopsdex. Unlike the `oopsdex` command, which reads
your code on your computer, Claude Code sends the code and logs it reads to its AI model.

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
- [x] [Errors](https://ultradevx.github.io/oopsdex/errors/) for Laravel, PHP, JavaScript, Node, npm, Python, Docker, Git and Go
- [x] `oopsdex check`: [security checks](https://ultradevx.github.io/oopsdex/security/) for Laravel/PHP, Node.js/React, Django/Python, Go and Rust, and passwords and keys in every language
- [x] `oopsdex packages`: known security problems in the packages that a project installs
- [x] `oopsdex watch`: the outside addresses in your code, and the ones that your app
  contacts while it runs
- [x] `oopsdex dashboard`: errors, security problems and the requests to your app in one
  terminal screen, with secrets hidden
- [x] [Test apps](labs) for Laravel, Node.js and React, Django, Flask, Go, Rust, and Git, which prove the handbook with real errors and real attacks
- [x] Four skills for Claude Code
- [x] Downloads for Windows, macOS and Linux
- [x] [A website](https://ultradevx.github.io/oopsdex/) with one page per error and security check
- [x] [The same security check in the browser](https://ultradevx.github.io/oopsdex/check/), also on a phone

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
