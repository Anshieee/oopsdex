package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"os"
	"path"
	"regexp"
	"strings"
	"testing"
)

const testURL = "https://example.com/oopsdex/"

func buildSite(t *testing.T) (*site, map[string][]byte) {
	t.Helper()
	s, err := load(os.DirFS(".."), testURL)
	if err != nil {
		t.Fatal(err)
	}
	files, err := s.build()
	if err != nil {
		t.Fatal(err)
	}
	return s, files
}

var (
	link = regexp.MustCompile(`(?:href|src)="([^"]+)"`)
	id   = regexp.MustCompile(` id="([^"]+)"`)
)

// TestLinks checks that every link inside the website leads to a page that exists.
func TestLinks(t *testing.T) {
	_, files := buildSite(t)
	for name, data := range files {
		if path.Ext(name) != ".html" {
			continue
		}
		for _, m := range link.FindAllStringSubmatch(string(data), -1) {
			target, anchor, _ := strings.Cut(m[1], "#")
			target, _, _ = strings.Cut(target, "?") // like "?v=1a2b3c4d" or "?find=laravel"
			file, ours := strings.CutPrefix(target, testURL)
			switch {
			case ours:
			case strings.HasPrefix(target, "https://"):
				continue
			case target == "":
				file = name
			case name == "404.html":
				t.Errorf("404.html needs full links, not %s", m[1])
				continue
			default:
				file = path.Join(path.Dir(name), target)
			}
			if target == testURL || strings.HasSuffix(target, "/") {
				file = path.Join(file, "index.html")
			}
			page, ok := files[file]
			if !ok {
				t.Errorf("%s links to %s, which doesn't exist", name, m[1])
				continue
			}
			if anchor != "" && !strings.Contains(string(page), ` id="`+anchor+`"`) {
				t.Errorf("%s links to %s, but the page has no such part", name, m[1])
			}
		}
		seen := map[string]bool{}
		for _, m := range id.FindAllStringSubmatch(string(data), -1) {
			if seen[m[1]] {
				t.Errorf("%s has the id %q twice", name, m[1])
			}
			seen[m[1]] = true
		}
	}
}

// TestEntries checks that every handbook entry has a page and a good title.
func TestEntries(t *testing.T) {
	s, files := buildSite(t)
	titles := map[string]string{}
	for _, e := range append(append([]entry{}, s.Errors...), s.Checks...) {
		page := string(files[e.Path+"/index.html"])
		if !strings.Contains(page, "<h1>") || !strings.Contains(page, "<h2>Fix</h2>") {
			t.Errorf("%s has no complete page", e.Path)
		}
		title := page[strings.Index(page, "<title>"):strings.Index(page, "</title>")]
		if other, ok := titles[title]; ok {
			t.Errorf("%s and %s have the same title: %s", e.Path, other, title)
		}
		titles[title] = e.Path
		if !strings.Contains(e.Example, e.Message) {
			t.Errorf("%s: the message isn't part of the example", e.Path)
		}
		for _, html := range []string{string(e.Why), string(e.Fix)} {
			checkTags(t, e.Path, html)
			if strings.Contains(html, "`") {
				t.Errorf("%s: a ` is left in %s", e.Path, html)
			}
		}
	}
}

// checkTags checks that every tag is closed in the right order.
func checkTags(t *testing.T, name, html string) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader("<all>" + html + "</all>"))
	for {
		if _, err := dec.Token(); err == io.EOF {
			return
		} else if err != nil {
			t.Errorf("%s: %v in %s", name, err, html)
			return
		}
	}
}

// TestSitemap checks that search engines find every page, and only pages that exist.
func TestSitemap(t *testing.T) {
	_, files := buildSite(t)
	var list struct {
		URLs []string `xml:"url>loc"`
	}
	if err := xml.Unmarshal(files["sitemap.xml"], &list); err != nil {
		t.Fatal(err)
	}
	pages := map[string]bool{}
	for name := range files {
		if path.Base(name) == "index.html" {
			pages[testURL+strings.TrimSuffix(name, "index.html")] = true
		}
	}
	for _, u := range list.URLs {
		if !pages[u] {
			t.Errorf("%s is in the sitemap twice or doesn't exist", u)
		}
		delete(pages, u)
	}
	for u := range pages {
		t.Errorf("%s is missing in the sitemap", u)
	}
}

// TestSharedLinks checks what other websites show for a link to ours.
func TestSharedLinks(t *testing.T) {
	_, files := buildSite(t)
	page := string(files["errors/php/laravel/missing-app-key/index.html"])
	for _, want := range []string{
		`property="og:title" content="No application encryption key has been specified"`,
		`property="og:url" content="` + testURL + `errors/php/laravel/missing-app-key/"`,
		`property="og:image" content="` + testURL + `preview.png"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page has no %s", want)
		}
	}
	if len(files["preview.png"]) == 0 {
		t.Error("preview.png is missing")
	}
	if strings.Contains(string(files["404.html"]), "og:") {
		t.Error("404.html must not look like a page to share")
	}
}

// TestFileVersion checks that a new version of the website never uses files that a browser kept
// from the old one.
func TestFileVersion(t *testing.T) {
	_, files := buildSite(t)
	_, rest, _ := strings.Cut(string(files["index.html"]), "style.css?v=")
	version, _, _ := strings.Cut(rest, `"`)
	if len(version) != 8 {
		t.Fatalf("the start page asks for style.css with the version %q", version)
	}
	for name, data := range files {
		var want []string
		switch {
		case path.Ext(name) == ".html":
			want = []string{"style.css", "page.js"}
		case name == "page.js":
			want = []string{"search.js", "search.json"}
		case name == "check/report.js":
			want = []string{"files.js", "worker.js"}
		case name == "check/worker.js":
			want = []string{"files.js", "run.js", "data.json", "program.wasm.gz"}
		case name == "check/run.js":
			want = []string{"files.js", "wasm_exec.js"}
		}
		for _, file := range want {
			if !strings.Contains(string(data), file+"?v="+version+`"`) {
				t.Errorf("%s asks for %s without the version", name, file)
			}
		}
	}

	files["style.css"] = append(files["style.css"], "body { color: red }"...)
	files["index.html"] = []byte(`<link href="style.css">`)
	addVersion(files)
	if strings.Contains(string(files["index.html"]), version) {
		t.Error("the version stays the same after a change")
	}
}

// TestLists checks that every language and every entry can be reached from a list, and
// that the menu shows where the reader is.
func TestLists(t *testing.T) {
	s, files := buildSite(t)
	for name, entries := range map[string][]entry{"errors": s.Errors, "security": s.Checks} {
		page := string(files[name+"/index.html"])
		for _, g := range groups(entries) {
			link := fmt.Sprintf(`<a href="#%s">%s <b>%d</b></a>`, g.ID, g.Title, len(g.Entries))
			if !strings.Contains(page, link) || !strings.Contains(page, `<section id="`+g.ID+`">`) {
				t.Errorf("%s: the language %s is missing", name, g.Title)
			}
		}
		for _, e := range entries {
			if !strings.Contains(page, `<li><a href="../`+e.Path+`/">`) {
				t.Errorf("%s: no link to %s", name, e.Path)
			}
		}
		for _, p := range []string{name + "/", entries[0].Path + "/"} {
			if html := string(files[p+"index.html"]); !strings.Contains(html, name+`/" aria-current="page">`) || strings.Count(html, "aria-current") != 1 {
				t.Errorf("%s: the menu doesn't show that this page belongs to %s", p, name)
			}
		}
	}
}

// TestDownloads checks that the install page offers every file that a release has.
func TestDownloads(t *testing.T) {
	s, _ := buildSite(t)
	s.Version = "v9.8.7"
	files, err := s.build()
	if err != nil {
		t.Fatal(err)
	}
	page := string(files["install/index.html"])
	if !strings.Contains(page, s.Version) {
		t.Error("the page doesn't show the version")
	}
	script, err := os.ReadFile("../scripts/build-release.sh")
	if err != nil {
		t.Fatal(err)
	}
	built := regexp.MustCompile(`(windows|darwin|linux)/(amd64|arm64)`).FindAllStringSubmatch(string(script), -1)
	if len(built) == 0 {
		t.Fatal("can't find the systems in build-release.sh")
	}
	for _, b := range built {
		file := "oopsdex_" + b[1] + "_" + b[2]
		if b[1] == "windows" {
			file += ".exe"
		}
		if !strings.Contains(page, `href="`+newest+file+`"`) {
			t.Errorf("there is no button for %s", file)
		}
	}
	// page.js and style.css know the systems by their names.
	for _, system := range systems {
		if !strings.Contains(string(files["index.html"]), `data-file="`+system.Files[0].URL()+`"`) {
			t.Errorf("the start page has no download for %s", system.Name)
		}
		for _, name := range []string{"page.js", "style.css"} {
			if !strings.Contains(string(files[name]), `"`+system.ID+`"`) {
				t.Errorf("%s doesn't know %s", name, system.ID)
			}
		}
	}
}

// TestScript checks that the pages have every part that page.js asks for by its name.
func TestScript(t *testing.T) {
	_, files := buildSite(t)
	var pages strings.Builder
	for name, data := range files {
		if path.Ext(name) == ".html" {
			pages.Write(data)
		}
	}
	names := regexp.MustCompile(`getElementById\("([^"]+)"\)`).FindAllStringSubmatch(string(files["page.js"]), -1)
	if len(names) < 5 {
		t.Fatalf("found only %d names in page.js", len(names))
	}
	for _, m := range names {
		if !strings.Contains(pages.String(), ` id="`+m[1]+`"`) {
			t.Errorf("page.js asks for %q, but no page has it", m[1])
		}
	}
}

// TestNear checks the entries at the end of a page. They must help somebody with a similar error.
func TestNear(t *testing.T) {
	s, files := buildSite(t)
	for _, e := range append(append([]entry{}, s.Errors...), s.Checks...) {
		for _, n := range e.Near {
			if n.Path == e.Path || n.IsCheck() != e.IsCheck() {
				t.Errorf("%s leads to %s", e.Path, n.Path)
			}
		}
	}
	page := string(files["errors/docker/port-already-allocated/index.html"])
	_, near, _ := strings.Cut(page, "Not your error?")
	if !strings.Contains(near, "errors/js/node/address-already-in-use/") {
		t.Error("the Docker error about a port doesn't lead to the one of Node.js")
	}
}

// TestSearch checks that every page has exactly one search.
func TestSearch(t *testing.T) {
	_, files := buildSite(t)
	for name, data := range files {
		if path.Ext(name) != ".html" {
			continue
		}
		count := 0
		for _, id := range []string{"quick", "find", "text"} {
			count += strings.Count(string(data), ` id="`+id+`"`)
		}
		if count != 1 {
			t.Errorf("%s has %d searches, want 1", name, count)
		}
	}
}

func TestMarkdown(t *testing.T) {
	code := func(s string) string { return `<div class="code"><pre><code>` + s + "</code></pre></div>\n" }
	for _, tt := range []struct{ name, in, want string }{
		{"lines are joined", "One\ntwo.\n\nThree.", "<p>One two.</p>\n<p>Three.</p>\n"},
		{"code", "Use `a` and `b`.", "<p>Use <code>a</code> and <code>b</code>.</p>\n"},
		{"command at the end", "Run it: `go test`", "<p>Run it:</p>\n" + code("go test")},
		{"command on the next line", "Run it:\n`go test`", "<p>Run it:</p>\n" + code("go test")},
		{"names are not commands", "`cv2`: `opencv-python`", "<p><code>cv2</code>: <code>opencv-python</code></p>\n"},
		{"HTML stays text", "A <script> & `<b>`.", "<p>A &lt;script&gt; &amp; <code>&lt;b&gt;</code>.</p>\n"},
		{"list in a list", "1. One:\n   - a\n   - b\n2. Two\n   lines\n\nEnd.",
			"<ol><li><p>One:</p>\n<ul><li><p>a</p>\n</li>\n<li><p>b</p>\n</li></ul>\n</li>\n<li><p>Two lines</p>\n</li></ol>\n<p>End.</p>\n"},
		{"block in a list", "1. One\n   ```sh\n   a\n     b\n   ```\n2. Two",
			"<ol><li><p>One</p>\n" + code("a\n  b") + "</li>\n<li><p>Two</p>\n</li></ol>\n"},
	} {
		got := string(markdown(tt.in))
		if got != tt.want {
			t.Errorf("%s:\n got %q\nwant %q", tt.name, got, tt.want)
		}
		checkTags(t, tt.name, got)
	}
}

// TestCheckPolicy is strict on purpose. The page check/ gets the code of other people, and this
// rule blocks requests to other websites. If you must change it, explain why in the pull request.
func TestCheckPolicy(t *testing.T) {
	_, files := buildSite(t)
	page := html.UnescapeString(string(files["check/index.html"]))
	policy := `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'self' 'wasm-unsafe-eval'; ` +
		`worker-src blob:; connect-src 'self' https://api.osv.dev https://packagist.org; ` +
		`style-src 'self'; img-src 'self'; font-src 'self'; base-uri 'none'; form-action 'none'">`
	before, _, ok := strings.Cut(page, policy)
	if !ok {
		t.Fatalf("the page doesn't have this rule:\n%s", policy)
	}
	for _, tag := range []string{"<script", "<link", "<img", "<body"} {
		if strings.Contains(before, tag) {
			t.Errorf("there is a %s before the rule, so it doesn't count for that", tag)
		}
	}
	if strings.Contains(string(files["index.html"]), "Content-Security-Policy") {
		t.Error("the rule is made for the page check/ and could break the others")
	}
}

// TestCheckPage checks that the page knows every security check, and that the example works.
func TestCheckPage(t *testing.T) {
	s, files := buildSite(t)
	page := string(files["check/index.html"])
	var data struct{ Handbook, Example map[string]string }
	if err := json.Unmarshal(files["check/data.json"], &data); err != nil {
		t.Fatal(err)
	}
	for _, c := range s.Checks {
		if !strings.Contains(page, `<template id="`+c.Path+`"`) {
			t.Errorf("the page doesn't explain %s", c.Path)
		}
		if data.Handbook["handbook/"+c.Path+".md"] == "" {
			t.Errorf("the program in the browser doesn't get %s", c.Path)
		}
	}
	for name, text := range data.Example {
		if strings.Contains(text, "{security/") {
			t.Errorf("%s in the example asks for a check that doesn't exist:\n%s", name, text)
		}
	}
	// The scripts of the page ask for each other by these names.
	for _, name := range []string{"report.js", "worker.js", "run.js", "files.js", "data.json"} {
		if len(files["check/"+name]) == 0 {
			t.Errorf("check/%s is missing", name)
		}
	}
}
