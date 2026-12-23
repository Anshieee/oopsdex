# Oopsdex

**A community-written handbook of error messages from every stack.**

Laravel, Django, Node, Docker, Go… Each error gets a short explanation of
its cause and how to fix it. Paste an error, or point Oopsdex at a log, and
get the answer.

> 🚧 **Early stage.** `oopsdex explain` works, and the handbook is small but
> growing. [Add an error you have solved](CONTRIBUTING.md#adding-an-error).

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

oopsdex list                                 # every error in the handbook
oopsdex list laravel                         # only one stack
oopsdex show missing-app-key                 # one entry
```

For scripts and CI, add `--json`. The exit code is 0 if a known error was found,
1 if not, and 2 if something went wrong.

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

## The handbook: written by developers, for developers

Oopsdex's knowledge lives in small, reviewed files in this repo, organized
by stack, like [tldr-pages](https://github.com/tldr-pages/tldr):

```
errors/
  php/laravel/sqlstate-2002-connection-refused.md
  php/composer/requirements-could-not-be-resolved.md
  python/module-not-found.md
  js/npm/eresolve.md
  docker/pull-rate-limit.md
  go/missing-go-sum-entry.md
```

Each file describes one error: the message, its cause and the fix. For
example, see
[missing-app-key.md](errors/php/laravel/missing-app-key.md?plain=1).

**You don't need to know Go to contribute.** Hit an error at work and solved
it? Add an entry so the next developer doesn't lose the same hours. Laravel
developers cover Laravel, Django developers cover Django, and translators can
make the explanations readable in other languages.

Every entry is reviewed before it's merged, so the handbook stays accurate.

## Roadmap

- [x] Entry format and contributor guide
- [ ] The first 50 entries (22 so far) across Laravel, PHP, Node/npm, Python, Docker and Go
- [x] `oopsdex explain`: find and explain errors in a log file, piped output or a pasted error
- [x] Reading huge log files
- [x] Downloads for people without Go
- [ ] Hide secrets and personal data when sharing an excerpt
- [ ] Translations of entries
- [ ] Integrations: VS Code, GitHub Actions, popular log viewers
- [ ] Outage check: when an error involves an external service (npm, Docker Hub, Stripe…), check its status page. An early prototype is already in this repo.

### Future ideas (not planned yet)

- **Security checks.** Oopsdex would read your project's code (for example a
  Laravel app) and point out common vulnerabilities such as SQL injection,
  explaining each one the same way as errors: what the risk is, where it is in
  your code, and how to fix it. Like errors, the checks would be written by
  the community, one reviewed file per vulnerability pattern for each stack.

Have an opinion on what should come first? Tell us in
[Discussions](../../discussions).

## Outage check (prototype)

Sometimes the error isn't yours. This finds the cloud services a project uses
(GitHub, npm, Docker Hub, Vercel, OpenAI, Stripe…) and asks their public status
pages whether they are down. Unlike `explain`, it needs internet.

```sh
oopsdex scan path/to/your/project   # check the services a project uses
oopsdex status                      # check every service Oopsdex knows
oopsdex serve                       # dashboard at http://localhost:8080
```

## Contributing

All contributions are welcome. Start with [CONTRIBUTING.md](CONTRIBUTING.md),
look for issues labeled
[`good first issue`](../../issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22),
or share your ideas in [Discussions](../../discussions).

## License

[MIT](LICENSE)
