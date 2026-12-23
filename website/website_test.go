package main

import (
	"encoding/xml"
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
