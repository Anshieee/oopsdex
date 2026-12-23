package outage

import (
	"regexp"
	"strings"
	"testing"
)

var validID = regexp.MustCompile(`^[a-z0-9-]+$`)

// TestServiceEntries catches common mistakes in services.go, so contributors
// get a clear message in CI instead of a broken service.
func TestServiceEntries(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range services {
		if !validID.MatchString(s.ID) {
			t.Errorf("service %q: ID must be lowercase letters, numbers or dashes", s.ID)
		}
		if seen[s.ID] {
			t.Errorf("service %q: ID is used twice", s.ID)
		}
		seen[s.ID] = true

		if s.Name == "" {
			t.Errorf("service %q: Name is empty", s.ID)
		}
		if !strings.HasPrefix(s.Page, "https://") {
			t.Errorf("service %q: Page must start with https://", s.ID)
		}
		if strings.HasSuffix(s.Page, "/") {
			t.Errorf("service %q: Page must not end with /", s.ID)
		}
		if len(s.Files) == 0 && len(s.Keywords) == 0 {
			t.Errorf("service %q: add at least one Files or Keywords entry so oopsdex scan can detect it", s.ID)
		}
		for _, kw := range s.Keywords {
			if len(kw) < 4 {
				t.Errorf("service %q: keyword %q is too short and will cause false matches", s.ID, kw)
			}
		}
	}
}
