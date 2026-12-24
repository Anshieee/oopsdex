# Contributing to Oopsdex

Thanks for helping! Oopsdex is built to be easy to contribute to, even if
this is your first open-source pull request or you've never written Go.

The main ways to help are **adding an error you have solved**, **adding a security
check** and **adding a service**. Each is one small text file, and you don't need Go for it.
A service is the smallest: a good first pull request.

**Do you use Claude Code?** Install the
[Oopsdex skills](README.md#skills-for-claude-code) and say "add this error to oopsdex"
after you solved one. It writes the file, tests it and asks you before it shares
anything. Read the result yourself before you agree: your name is on it.

Stuck, or not sure where to start? Ask on [Discord](https://discord.gg/KgAMnmDbje).

## Adding an error

1. **Check that it's new.** Look in the [`handbook/errors/`](handbook/errors)
   folder.
2. **Create a file** `handbook/errors/<stack>/<short-name>.md`, for example
   `handbook/errors/php/laravel/missing-app-key.md`. Use only lowercase letters, numbers
   and dashes. You can do this on GitHub: open the folder, then **Add file**.
3. **Copy [`_template.md`](handbook/errors/_template.md) into it** and fill it in:

   ```markdown
   ---
   title: Laravel has no application key
   match: 'No application encryption key has been specified'
   example: 'local.ERROR: No application encryption key has been specified.'
   links: https://laravel.com/docs/encryption
   ---

   ## Cause
   Why it happens, in one to four short lines.

   ## Fix
   1. The most likely fix first, with the exact command: `php artisan key:generate`
   2. The next one to try.
   ```

4. **Open a pull request.** The tests check your entry and say what to change.

The header:

| Key | What to write |
| --- | --- |
| `title` | What is wrong, in plain words. At most 70 characters. |
| `match` | The part of the message that is always the same. It is a [regular expression](https://pkg.go.dev/regexp/syntax), so put `\` before `. [ ] ( ) * + ? $`, and use `\d+` for a number that changes. |
| `example` | A real line that contains the error. Remove passwords, names and private paths. |
| `links` | Optional: the official page about it. |

- Put `match` and `example` in `'single quotes'`. Write a quote inside them
  twice: `'can''t'`.
- For several values, use a list, with `  - 'value'` on each line.

**What makes a good entry**

- The fix works. You have used it, or it comes from the official docs.
- It explains why, not only what to type.
- It warns about a fix that is dangerous or only hides the problem.
- It uses short lines (at most 90 characters) and simple words. Many readers
  aren't native English speakers.

Did a tool help you write it? That's fine, but try the fix yourself first. We
don't merge entries that nobody has checked.

## Adding a security check

A security check finds risky code. It is one file in
[`handbook/security/`](handbook/security). Copy
[`_template.md`](handbook/security/_template.md) to
`handbook/security/<stack>/<short-name>.md`, for example
`handbook/security/php/laravel/mass-assignment.md`:

```markdown
---
title: Go doesn't check who it is talking to
files: '*.go'
match: 'InsecureSkipVerify\s*[:=]+\s*true'
unsafe: 'config.InsecureSkipVerify = true'
safe: 'config.RootCAs = pool'
links: https://pkg.go.dev/crypto/tls#Config
---

## Risk
What an attacker could do, in one to four short lines.

## Fix
1. The best way to do it safely, with real code.
```

| Key | What to write |
| --- | --- |
| `title` | The possible problem, in plain words. At most 70 characters. |
| `files` | Which files to read, like `*.php` or `config/app.php`. |
| `match` | A regular expression for the risky code. It is tried on one line at a time. |
| `except` | Optional: lines that match this are fine, for example because they call a cleaning function. |
| `unsafe` | Real code that the check must find. Add one for each `match`. |
| `safe` | Similar code that it must **not** report, like the fixed version. |
| `links` | Optional: the official page about it. |

The tests run your check on the `unsafe` and `safe` code. Values follow the same
quoting rules as errors.

**Try it on a real project before you open the pull request:**
`go run . check <folder>`. A check that reports a lot of good code does more harm
than good, because people stop reading the results.

**Looking for an idea?** `go test -v -run TestMistakes ./internal/check` shows typical
mistakes that no check finds yet.

### Passwords and keys

Checks for passwords and keys go into `handbook/security/secrets/`. They work like the others,
with a few differences:

- `files: '*'` is allowed here, and means every text file.
- They also read comments. Files that Git ignores are left out.
- What they find is hidden. Without a group `( )`, that is everything that `match` finds. With
  one, it is only what the group finds: `password: "([^"]+)"`
- **Never use a real key as an example**, also not an old one. Make one up, like
  `AKIA0123456789ABCDEF`.

## Adding a service

`oopsdex watch` shows who an app talks to. For that, it must know who runs an address.
Copy [`_template.md`](handbook/services/_template.md) to
`handbook/services/<name>.md` and fill it in. That is the whole file:

```markdown
---
title: Mailgun
hosts:
  - 'api.mailgun.net'
  - 'smtp.mailgun.org'
about: sends emails
links: https://documentation.mailgun.com/docs/mailgun/api-reference/api-overview
---
```

| Key | What to write |
| --- | --- |
| `title` | The name of the service. |
| `hosts` | The addresses that apps use, without `https://`. `*.example.com` means every name that ends with `.example.com`. |
| `about` | What it is for, in a few words. |
| `links` | An official page that names these addresses. We check it. |
| `shared` | Write `yes` if anybody can get an address or an account there, like `my-files.s3.amazonaws.com`. Otherwise leave it out. |
| `warning` | Only for a service that a finished app shouldn't use, like one that shows everything it receives. Say why, in at most 120 characters. |

Use `*` only if the company controls every name behind it, or add `shared: yes`. Otherwise a
stranger's address would be shown as known. Try it with `go run . watch <folder>`.

## Adding a list of packages

`oopsdex packages` reads files like `composer.lock`. Yours is missing, for example the one of
Ruby, C#, Java or Dart? This needs some Go. Look at `readComposer` in
[`internal/packages/formats.go`](internal/packages/formats.go), and add a function like it, a
line in the table `formats` and an example in `formats_test.go`. Two things matter:

- Leave out packages that aren't from the public place (`elsewhere`), so that private names
  are never sent. If the list doesn't say it, read the settings, see `settings.go`.
- Give an error if the file isn't readable, so that it doesn't look like one without problems.

## Setup for working on the code

1. Install [Go](https://go.dev/dl/) 1.24+ and [Git](https://git-scm.com/).
2. Fork this repo on GitHub (the **Fork** button, top right), then clone
   **your fork**:
   ```sh
   git clone https://github.com/<your-username>/oopsdex.git
   cd oopsdex
   ```
3. Check that everything works:
   ```sh
   go test ./...
   go run . explain internal/cli/testdata/laravel.log
   go run . check .
   ```

[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) shows where things are, the rules we
follow and what is planned.

## Making a change

1. Create a branch: `git checkout -b feat/short-description`
   (use `fix/` for bug fixes, `docs/` for documentation).
2. Make your change and commit it.
3. Push the branch to your fork: `git push -u origin feat/short-description`
4. On GitHub, open a pull request from your branch to `main` in
   `ultradevx/oopsdex`.
5. CI runs the tests automatically. A maintainer reviews and merges your PR.

## Adding a service to the outage check

1. **Find the status page.** Most companies have one, like
   `https://status.example.com`.
2. **Check that it uses the standard format.** Open
   `https://status.example.com/api/v2/status.json` in your browser. If you see
   JSON with `"status":{"indicator":...}`, it works with Oopsdex. If not, say so
   in the issue, because that service needs a new checker (a bigger task).
3. **Add one entry to `internal/outage/services.go`:**
   ```go
   {
       ID: "example", Name: "Example", Page: "https://status.example.com",
       Files:    []string{"example.config.json"},     // files that mean "this project uses Example"
       Keywords: []string{"example-sdk", "EXAMPLE_API_KEY"}, // text found in package.json, requirements.txt, .env.example…
   },
   ```
   - `ID`: lowercase, no spaces, unique.
   - `Page`: starts with `https://`, with no trailing `/`.
   - Add at least one `Files` or `Keywords` entry so `oopsdex scan` can detect
     the service. Pick specific keywords like the SDK's package name, not
     common words that cause false matches.
4. **Test it:**
   ```sh
   go test ./...
   go run . status
   ```
   Your service should appear with a real status.
5. **Open a pull request.** Mention the issue it closes, e.g. `Closes #12`.

## Other ways to help

- Fix a bug or pick an issue labeled `good first issue` or `help wanted`.
- Improve detection (new manifest files, fewer false positives).
- Prove a handbook entry on a real app: add a case to the [labs](labs/README.md).
- Improve a [skill](skills), or add one. Each skill does one job. Try it with a real
  Claude Code session, with `claude --plugin-dir .`, and say in the pull request what
  you asked and what happened.
- Improve docs, the dashboard design or error messages.
- Report a service that shows the wrong status.

For bigger changes, please open an issue first so we can agree on the
approach before you write a lot of code.

## Pull request checklist

- [ ] `go test ./...` passes
- [ ] Code is formatted with `gofmt -w .`
- [ ] One topic per pull request

## Code of conduct

Be kind and patient. Everyone here is volunteering their time. See
[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
