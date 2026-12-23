package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/internal/update"
)

// copyOf runs a copy of Oopsdex with this version and age. The newest release is v0.6.0.
func copyOf(t *testing.T, version string, days int, args ...string) (code int, stdout, stderr string, asked int) {
	t.Helper()
	github := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		http.Redirect(w, r, "/ultradevx/oopsdex/releases/tag/v0.6.0", http.StatusFound)
	}))
	defer github.Close()
	var out, errOut bytes.Buffer
	app := App{
		Handbook: os.DirFS("../.."),
		Program:  update.Program{Version: version, Installed: time.Now().Add(-time.Duration(days) * 24 * time.Hour)},
		Releases: github.URL,
		Stdin:    strings.NewReader(""), Stdout: &out, Stderr: &errOut,
	}
	code = app.Run(args)
	return code, out.String(), errOut.String(), asked
}

func TestUpdate(t *testing.T) {
	const command = "go install github.com/ultradevx/oopsdex@v0.6.0"
	for version, want := range map[string]struct {
		code    int
		text    string
		command bool
	}{
		"v0.5.0":                               {exitProblem, "You have v0.5.0. The newest version is v0.6.0.", true},
		"v0.6.0":                               {exitOK, "You have the newest version, v0.6.0.", false},
		"v0.6.1-0.20270101000000-4d621a6ab74d": {exitOK, "newer than the newest release", false},
		"(development)":                        {exitProblem, "You built this copy from the code.", true},
	} {
		code, out, errOut, _ := copyOf(t, version, 0, "update")
		if code != want.code || !strings.Contains(out, want.text) || strings.Contains(out, command) != want.command || errOut != "" {
			t.Errorf("%s: exit code %d, output %q, error %q", version, code, out, errOut)
		}
	}
	if code, _, errOut, asked := copyOf(t, "v0.5.0", 0, "update", "now"); code != exitFailure || errOut == "" || asked != 0 {
		t.Errorf("an extra word: exit code %d, error %q, asked %d times", code, errOut, asked)
	}
}

func TestAgeHint(t *testing.T) {
	const hint = "Your copy of Oopsdex is 45 days old."
	const unknown = "Error: the flux capacitor is empty"
	for _, tt := range []struct {
		name string
		days int
		args []string
		want bool
	}{
		{"unknown error, old copy", 45, []string{"explain", unknown}, true},
		{"unknown error, new copy", 5, []string{"explain", unknown}, false},
		{"known error", 45, []string{"explain", "npm error code ERESOLVE"}, false},
		{"no error at all", 45, []string{"explain", "all is well"}, false},
		{"JSON", 45, []string{"explain", "--json", unknown}, false},
		{"version, old copy", 45, []string{"--version"}, true},
		{"version, new copy", 5, []string{"--version"}, false},
	} {
		_, out, errOut, asked := copyOf(t, "v0.5.0", tt.days, tt.args...)
		if got := strings.Contains(out+errOut, hint); got != tt.want {
			t.Errorf("%s: got %q %q", tt.name, out, errOut)
		}
		if asked != 0 {
			t.Errorf("%s: used the internet", tt.name)
		}
	}
	// Scripts read the version, so the hint must not be in the same place.
	if _, out, _, _ := copyOf(t, "v0.5.0", 45, "--version"); out != "oopsdex v0.5.0\n" {
		t.Errorf("version: %q", out)
	}
}
