# The website

**https://ultradevx.github.io/oopsdex/**

It has one page for each error and each security check in the [handbook](../handbook), and a
box to paste an error or open a log file. Nobody has to write a page: add an entry to the
handbook, and its page goes online a few minutes after the merge.

## Work on it

You only need Go. Run this from the main folder:

```sh
go run ./website -serve   # shows the website on http://localhost:8080
go run ./website -serve -online   # also with the newest version and the contributors
go test ./website
```

After a change, stop it with Ctrl+C and start it again.

The page [check/](https://ultradevx.github.io/oopsdex/check/) has its own tests. They need
Node.js 22 or newer, and Chrome:

```sh
go run ./website
node --test website/check.test.js website/browser.test.js
```

| File | What is in it |
| --- | --- |
| `main.go` | Writes the website into `website/public`, and shows it |
| `site.go` | Reads the handbook and fills the pages |
| `install.go` | The files and commands on the install page |
| `near.go` | Finds the similar errors for the end of each page |
| `github.go` | Asks GitHub for the newest version, everybody who helped, and who added each entry |
| `markdown.go` | Turns the text of an entry into HTML |
| `check.go` | What the page `check/` needs: the program, the handbook, an example and its strict rule |
| `browser/` | The Go program that this page runs in the browser |
| `pages/` | The HTML of each kind of page |
| `static/` | The style, the script, the fonts and the preview picture for shared links |
| `preview.html` | The source of that picture |

The box uses the same search as our Discord bot, [bot/search.js](../bot/search.js). If no error
matches exactly, it shows up to three that look similar. The search runs in
the browser, so what people paste or open is never sent anywhere. The page `check/` works the
same way, and only asks two public lists about packages after a click. How it works is in
[ARCHITECTURE.md](../docs/ARCHITECTURE.md#how-the-check-on-the-website-works). Please keep it that
way: no tracking, and no files from other websites. That's why the pictures of the contributors are
copied when the website is built.

## Publish it

After a merge, [website.yml](../.github/workflows/website.yml) publishes it on GitHub Pages.
This needs one setting in the repository: **Settings** > **Pages** > **Source**: GitHub Actions.

The fonts are [Rubik](static/fonts/rubik-LICENSE.txt) and
[JetBrains Mono](static/fonts/jetbrains-mono-LICENSE.txt), both under the SIL Open Font License.
