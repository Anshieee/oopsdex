# Contributing to Oopsdex

Thanks for helping! Oopsdex is built to be easy to contribute to, even if
this is your first open-source pull request or you've never written Go.

The main way to help is **adding an error you have solved**. That is one small
text file, and you don't need Go for it.

## Adding an error

1. **Check that it's new.** Look in the [`errors/`](errors) folder.
2. **Create a file** `errors/<stack>/<short-name>.md`, for example
   `errors/php/laravel/missing-app-key.md`. Use only lowercase letters, numbers
   and dashes. You can do this on GitHub: open the folder, then **Add file**.
3. **Copy [`errors/_template.md`](errors/_template.md) into it** and fill it in:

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
   go run . explain testdata/laravel.log
   ```

Where things are:

| File | What it does |
| --- | --- |
| `errors/` | The handbook |
| `handbook.go` | Reads and checks the entries |
| `reader.go` | Reads logs of any size and encoding |
| `explain.go` | Finds known errors in a log |
| `output.go` | Prints the results |
| `main.go` | The commands |
| `status.go`, `scan.go`, `services.go` | The outage check |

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
3. **Add one entry to `services.go`:**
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
