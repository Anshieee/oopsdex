package handbook

import (
	"os"
	"strings"
	"testing"
)

// anybody has names where everyone can get an address. "*.vercel.app" says nothing
// about who receives the data, so such a service needs "shared" or a warning.
var anybody = []string{
	"amazonaws.com", "cloudfront.net", "workers.dev", "pages.dev", "r2.dev", "vercel.app", "netlify.app", "herokuapp.com",
	"github.io", "githubusercontent.com", "web.app", "firebaseapp.com", "firebaseio.com", "azurewebsites.net", "windows.net",
	"googleapis.com", "run.app", "appspot.com", "onrender.com", "fly.dev", "up.railway.app", "supabase.co", "ngrok.io",
}

// TestHandbookServices checks every file in handbook/services/.
func TestHandbookServices(t *testing.T) {
	services, err := LoadServices(os.DirFS("../.."))
	if err != nil {
		t.Fatalf("problems in handbook/services/:\n%v", err)
	}
	if len(services) == 0 {
		t.Fatal("there are no services")
	}
	owner := map[string]string{}
	for _, s := range services {
		t.Run(s.ID, func(t *testing.T) {
			if !validEntryID.MatchString(s.ID) || strings.Count(s.ID, "/") != 1 {
				t.Error("put the file directly in handbook/services/, and use only lowercase letters, numbers and dashes in its name")
			}
			if len([]rune(s.About)) > 60 {
				t.Error("about is longer than 60 characters")
			}
			if len([]rune(s.Warning)) > 120 {
				t.Error("warning is longer than 120 characters")
			}
			for _, host := range s.Hosts {
				if other, ok := owner[host]; ok {
					t.Errorf("%s is also in %s", host, other)
				}
				owner[host] = s.ID
				for _, end := range anybody {
					if host == "*."+end && !s.Shared && s.Warning == "" {
						t.Errorf(`anybody can get an address like %s, so add "shared: yes"`, host)
					}
				}
			}
		})
	}
}

func TestServiceTemplateIsValid(t *testing.T) {
	data, err := os.ReadFile("../../handbook/services/_template.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseService("template", string(data)); err != nil {
		t.Errorf("handbook/services/_template.md: %v", err)
	}
}

func TestRuns(t *testing.T) {
	s := Service{Hosts: []string{"shop.com", "*.cdn.com", "169.254.169.254"}}
	for host, want := range map[string]bool{
		"shop.com":         true,
		"api.shop.com":     false,
		"a.cdn.com":        true,
		"a.b.cdn.com":      true,
		"cdn.com":          false,
		"evilcdn.com":      false,
		"a.cdn.com.evil.x": false,
		"169.254.169.254":  true,
	} {
		if got := s.Runs(host); got != want {
			t.Errorf("Runs(%q) = %v, want %v", host, got, want)
		}
	}
}

func TestParseServiceMistakes(t *testing.T) {
	const good = "---\ntitle: a\nhosts: 'a.com'\nabout: b\nlinks: https://a.com\n---\n"
	if _, err := ParseService("a", good); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseService("a", strings.TrimSuffix(good, "\n")); err != nil {
		t.Errorf("without a line break at the end: %v", err)
	}
	for _, tt := range []struct{ old, new, want string }{
		{"hosts: 'a.com'\n", "", "hosts is missing"},
		{"about: b\n", "", "about is missing"},
		{"links: https://a.com\n", "", "links is missing"},
		{"'a.com'", "a.com", "'single quotes'"},
		{"'a.com'", "'https://a.com'", "without https://"},
		{"'a.com'", "'A.com'", "lowercase"},
		{"'a.com'", "'*.com'", "write"},
		{"'a.com'", "'a.*.com'", "write"},
		{"about: b", "about: b\nshared: no", "leave it out"},
		{"about: b", "about: for this: that", "about can't contain"},
		{"---\n", "---\ntext", "text after the header"},
	} {
		text := strings.Replace(good, tt.old, tt.new, 1)
		if tt.old == "---\n" {
			text = good + "text"
		}
		if _, err := ParseService("a", text); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%q: got error %v, want one that contains %q", tt.new, err, tt.want)
		}
	}
}
