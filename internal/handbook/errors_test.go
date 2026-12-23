package handbook

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

func loadAll(t testing.TB) []Entry {
	t.Helper()
	entries, err := LoadErrors(os.DirFS("../.."))
	if err != nil {
		t.Fatalf("problems in handbook/errors/:\n%v", err)
	}
	return entries
}

var validEntryID = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*(/[a-z0-9]+(-[a-z0-9]+)*)+$`)

// TestHandbook checks every file in handbook/errors/, so contributors learn about a
// mistake from CI, with a message that says what to change.
func TestHandbook(t *testing.T) {
	entries := loadAll(t)
	if len(entries) == 0 {
		t.Fatal("the handbook is empty")
	}
	titles := map[string]string{}
	for i := range entries {
		e := &entries[i]
		t.Run(e.ID, func(t *testing.T) {
			if !validEntryID.MatchString(e.ID) {
				t.Error("put the file in a folder for its stack, and use only lowercase letters, numbers and dashes in names")
			}
			if other, ok := titles[e.Title]; ok {
				t.Errorf("title is the same as in %s", other)
			}
			titles[e.Title] = e.ID
			if len([]rune(e.Title)) > 70 {
				t.Error("title is longer than 70 characters")
			}
			for _, p := range e.Patterns {
				used := false
				for _, ex := range e.Examples {
					used = used || p.re.MatchString(ex)
				}
				if !used {
					t.Errorf("no example matches '%s'; add a real error line that does", p.re)
				}
			}
			for _, ex := range e.Examples {
				if e.Find([]byte(ex)) < 0 {
					t.Errorf("no match finds this example: %s", ex)
				}
				for j := range entries {
					if j != i && entries[j].Find([]byte(ex)) >= 0 {
						t.Errorf("this example is also found by %s; make one of the two patterns more specific: %s", entries[j].ID, ex)
					}
				}
			}
			for n, line := range strings.Split(e.Cause+"\n"+e.Fix, "\n") {
				if len([]rune(line)) > 90 {
					t.Errorf("line %d of the text is longer than 90 characters, which is hard to read in a terminal: %s", n+1, line)
				}
			}
		})
	}
}

func TestTemplateIsValid(t *testing.T) {
	data, err := os.ReadFile("../../handbook/errors/_template.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse("template", string(data)); err != nil {
		t.Errorf("handbook/errors/_template.md: %v", err)
	}
	for _, e := range loadAll(t) {
		if strings.Contains(e.ID, "_template") {
			t.Error("the template must not be part of the handbook")
		}
	}
}

const goodEntry = `---
title: Something broke
match:
  - 'it''s broken: \d+'
  - 'totally broken'
example: 'it''s broken: 42'
links:
  - https://example.com/a
---

## Cause
Because.

## Fix
1. Do this:
   ` + "```sh\n   ## not a heading\n   ```" + `
2. Done.
`

func TestParseEntry(t *testing.T) {
	for name, text := range map[string]string{
		"unix":    goodEntry,
		"windows": strings.ReplaceAll(goodEntry, "\n", "\r\n"),
	} {
		e, err := Parse("x/y", text)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if e.Title != "Something broke" || len(e.Patterns) != 2 || e.Examples[0] != "it's broken: 42" || len(e.Links) != 1 {
			t.Errorf("%s: header read wrongly: %+v", name, e)
		}
		if e.Cause != "Because." || !strings.HasSuffix(e.Fix, "2. Done.") {
			t.Errorf("%s: body read wrongly: %q, %q", name, e.Cause, e.Fix)
		}
		if e.Find([]byte("oh, it's broken: 7")) != 4 {
			t.Errorf("%s: the pattern doesn't work", name)
		}
	}
}

func TestParseEntryMistakes(t *testing.T) {
	tests := []struct{ name, old, new, want string }{
		{"no header", "---\ntitle", "title", `must start with`},
		{"header not closed", "example.com/a\n---", "example.com/a", `must end with`},
		{"no title", "title: Something broke\n", "", "title is missing"},
		{"title with colon", "Something broke", "Something: broke", "title can't contain"},
		{"unknown key", "title:", "titel:", `unknown key "titel"`},
		{"key twice", "title: Something broke", "title: a\ntitle: b", "there twice"},
		{"match without quotes", `'totally broken'`, `totally broken`, "single quotes"},
		{"quote not doubled", `it''s broken: 42`, `it's broken: 42`, "twice"},
		{"bad expression", "totally broken", "totally (broken", "not a valid regular expression"},
		{"too general", "totally broken", `.*err.*`, "too general"},
		{"short alternative", "totally broken", `totally broken|bad`, "too general"},
		{"http link", "https://example", "http://example", "https://"},
		{"no cause", "Because.", "", `"## Cause" section is missing`},
		{"no fix", "## Fix", "## Fixes", "unknown section"},
		{"code not closed", "   ```\n2.", "2.", "never closed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := strings.Replace(goodEntry, tt.old, tt.new, 1)
			if text == goodEntry {
				t.Fatal("the test doesn't change the entry")
			}
			_, err := Parse("x/y", text)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got error %v, want one that contains %q", err, tt.want)
			}
		})
	}
}

func TestLoadHandbookReportsAllProblems(t *testing.T) {
	_, err := LoadErrors(fstest.MapFS{
		"handbook/errors/a/one.md":  {Data: []byte("nothing")},
		"handbook/errors/a/two.md":  {Data: []byte("nothing")},
		"handbook/errors/a/good.md": {Data: []byte(goodEntry)},
	})
	if err == nil || !strings.Contains(err.Error(), "one.md") || !strings.Contains(err.Error(), "two.md") {
		t.Errorf("both broken files should be reported, got %v", err)
	}
}
