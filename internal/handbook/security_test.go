package handbook

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func loadChecks(t testing.TB) []Check {
	t.Helper()
	checks, err := LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatalf("problems in handbook/security/:\n%v", err)
	}
	return checks
}

// TestHandbookSecurity checks every file in handbook/security/: it must find its
// unsafe code and leave its safe code alone.
func TestHandbookSecurity(t *testing.T) {
	checks := loadChecks(t)
	if len(checks) == 0 {
		t.Fatal("there are no security checks")
	}
	titles := map[string]string{}
	for i := range checks {
		c := &checks[i]
		t.Run(c.ID, func(t *testing.T) {
			if !validEntryID.MatchString(c.ID) || strings.Count(c.ID, "/") < 2 {
				t.Error("put the file in a folder for its stack, and use only lowercase letters, numbers and dashes in names")
			}
			if other, ok := titles[c.Title]; ok {
				t.Errorf("title is the same as in %s", other)
			}
			titles[c.Title] = c.ID
			if len([]rune(c.Title)) > 70 {
				t.Error("title is longer than 70 characters")
			}
			for _, line := range c.Unsafe {
				if !c.Finds([]byte(line)) {
					t.Errorf("the check doesn't find this unsafe code: %s", line)
				}
			}
			for _, line := range c.Safe {
				if c.Finds([]byte(line)) {
					t.Errorf("the check reports this safe code: %s", line)
				}
			}
			for _, p := range c.Patterns {
				used := false
				for _, line := range c.Unsafe {
					used = used || p.re.MatchString(line)
				}
				if !used {
					t.Errorf("no unsafe example matches '%s'; add one that does", p.re)
				}
			}
			for _, re := range c.Except {
				used := false
				for _, line := range c.Safe {
					used = used || re.MatchString(line)
				}
				if !used {
					t.Errorf("no safe example needs the except '%s'; add one or remove it", re)
				}
			}
			for n, line := range strings.Split(c.Risk+"\n"+c.Fix, "\n") {
				if len([]rune(line)) > 90 {
					t.Errorf("line %d of the text is longer than 90 characters, which is hard to read in a terminal: %s", n+1, line)
				}
			}
			// Unsafe code for one check must not be safe advice in another.
			for j := range checks {
				if j == i || !sameLanguage(c, &checks[j]) {
					continue
				}
				for _, line := range checks[j].Safe {
					if c.Finds([]byte(line)) {
						t.Errorf("%s calls this safe, but this check reports it: %s", checks[j].ID, line)
					}
				}
			}
		})
	}
}

func sameLanguage(a, b *Check) bool {
	return strings.Split(a.ID, "/")[1] == strings.Split(b.ID, "/")[1]
}

func TestSecurityTemplateIsValid(t *testing.T) {
	data, err := os.ReadFile("../../handbook/security/_template.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseCheck("template", string(data)); err != nil {
		t.Errorf("handbook/security/_template.md: %v", err)
	}
}

func TestReads(t *testing.T) {
	c := Check{Files: []string{"*.blade.php", "config/app.php"}}
	for name, want := range map[string]bool{
		"resources/views/a.blade.php": true,
		"a.blade.php":                 true,
		"a.php":                       false,
		"config/app.php":              true,
		"backend/config/app.php":      true,
		"app.php":                     false,
		"myconfig/app.php":            false,
	} {
		if got := c.Reads(name); got != want {
			t.Errorf("Reads(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestExcept(t *testing.T) {
	c := Check{Except: []*regexp.Regexp{regexp.MustCompile("clean")}}
	c.Patterns, _ = newPatterns([]string{`print\(`}, 3)
	if !c.Finds([]byte("print(x)")) || c.Finds([]byte("print(clean(x))")) {
		t.Error("except should switch the check off for that line")
	}
}

func TestParseCheckMistakes(t *testing.T) {
	const good = "---\ntitle: a\nfiles: '*.go'\nmatch: 'abc'\nunsafe: 'abc'\nsafe: 'x'\n---\n## Risk\na\n## Fix\nb\n"
	if _, err := ParseCheck("go/a", good); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ old, new, want string }{
		{"files: '*.go'\n", "", "files is missing"},
		{"'*.go'", "'*'", "which files"},
		{"'*.go'", "'[.go'", "can't read"},
		{"safe: 'x'\n", "", "safe is missing"},
		{"match: 'abc'", "match: 'a'", "too general"},
		{"safe: 'x'", "safe: 'x'\nexcept: '('", "not a valid regular expression"},
		{"## Risk", "## Cause", `use "## Risk" and "## Fix"`},
		{"title: a", "title: a\nexample: 'x'", "unknown key"},
	} {
		text := strings.Replace(good, tt.old, tt.new, 1)
		if tt.old == "safe: 'x'\n" { // not the end of "unsafe"
			text = strings.Replace(good, "\nsafe: 'x'\n", "\n", 1)
		}
		if _, err := ParseCheck("go/a", text); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%q: got error %v, want one that contains %q", tt.new, err, tt.want)
		}
	}
}
