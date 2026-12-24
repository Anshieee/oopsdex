package packages

import (
	"strings"
	"testing"
)

func TestFixText(t *testing.T) {
	r := Result{Package: Package{Name: "x", Version: "1.0.0", Files: []string{"package-lock.json", "b/yarn.lock", "c/bun.lock", "d/bun.lock", "e/bun.lock"}}}
	for _, tt := range []struct {
		updateTo, above string
		noFix           int
		todo, updates   string
		rest            string
	}{
		{"1.2.0", "", 0, "Update to 1.2.0 or newer:", "npm update x|in b: delete the part of x in yarn.lock, then run: yarn install|in c: bun update x|and the same for the other lists that have it", ""},
		{"2.0.0", "", 1, "Update to 2.0.0 or newer. That is a big step, so read first what changed.", "", "For 1 of the problems, no fixed version is known. Look at the links."},
		{"", "", 1, "No fixed version is known. Look at the links, or use another package.", "", ""},
		{"1.2.0", "2.0.0", 1, "Versions up to 2.0.0 have a problem. If there is a newer one, update to it.\nThat is a big step, so read first what changed.", "", "If there is none, look at the links, or use another package."},
	} {
		r.UpdateTo, r.Above, r.NoFix = tt.updateTo, tt.above, tt.noFix
		if got := r.Fix(); got.Todo != tt.todo || strings.Join(got.Updates, "|") != tt.updates || got.Else != tt.rest {
			t.Errorf("update to %q, above %q: got %+v", tt.updateTo, tt.above, got)
		}
	}
	r.Problems = []Problem{{ID: "MAL-1", Malicious: true}}
	if got := r.Fix(); !strings.Contains(got.Todo, "Remove it now") || got.Updates != nil || got.Else != "" {
		t.Errorf("a package that attacks people: got %+v", got)
	}
}
