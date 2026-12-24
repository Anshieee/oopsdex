package cli

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestComplete(t *testing.T) {
	for _, tt := range []struct {
		words string // separated by spaces, the last one is where the cursor is
		want  string
	}{
		{"sh", "show"},
		{"s", "scan serve show status"},
		{"--", "--help --version"},
		{"__", ""},
		{"check --", "--help --json --since"},
		{"pack", "packages"},
		{"packages --", "--help --json"},
		{"dashboard --a", "--app"},
		{"show missing-a", "missing-app-key"},
		{"show php/laravel/missing-a", "php/laravel/missing-app-key"},
		{"show sql-inj", ""}, // several entries have this name
		{"show missing-app-key missing-a", ""},
		{"show --help", "--help"},
		{"list lar", "laravel"},
		{"list php/l", "php/laravel"},
		{"list security/php/l", "security/php/laravel"},
		{"list serv", "services"},
		{"completion ", "bash fish powershell zsh"},
		{`completion ""`, "bash fish powershell zsh"}, // from PowerShell
		// The shell completes file names if there is nothing.
		{"explain ", ""},
		{"explain READ", ""},
		{"check ", ""},
		{"watch -- npm --", ""},
	} {
		code, out, errOut := oopsdex("", append([]string{"__complete"}, strings.Split(tt.words, " ")...)...)
		if got := strings.Join(strings.Fields(out), " "); code != exitOK || got != tt.want || errOut != "" {
			t.Errorf("%q: exit code %d, got %q, want %q, error %q", tt.words, code, got, tt.want, errOut)
		}
	}
	if _, out, _ := oopsdex("", "__complete", "show", ""); strings.Count(out, "missing-app-key") != 1 {
		t.Errorf("without a letter, every entry should be there once:\n%s", out)
	}
	if code, out, _ := oopsdex("", "__complete"); code != exitOK || out != "" {
		t.Errorf("without words: exit code %d, got %q", code, out)
	}
}

// TestCompleteKnowsEveryCommand compares the commands with the ones in the help.
func TestCompleteKnowsEveryCommand(t *testing.T) {
	for _, m := range regexp.MustCompile(`(?m)^  oopsdex (\w+)`).FindAllStringSubmatch(usage, -1) {
		if _, ok := commands[m[1]]; !ok {
			t.Errorf("the Tab key doesn't know the command %s", m[1])
		}
	}
	for name, options := range commands {
		for _, option := range append(options, name) {
			if name != "help" && name != "version" && !strings.Contains(usage, option) {
				t.Errorf("the help doesn't mention %s", option)
			}
		}
	}
}

func TestCompletionScripts(t *testing.T) {
	_, shells, _ := oopsdex("", "__complete", "completion", "")
	for _, shell := range strings.Fields(shells) {
		code, out, _ := oopsdex("", "completion", shell)
		if code != exitOK || !strings.Contains(out, "oopsdex __complete") {
			t.Errorf("%s: exit code %d\n%s", shell, code, out)
		}
		_, _, errOut := oopsdex("", "completion")
		if !slices.Contains(regexp.MustCompile(`\w+`).FindAllString(errOut, -1), shell) {
			t.Errorf("the error doesn't name %s: %s", shell, errOut)
		}
	}
	if code, _, errOut := oopsdex("", "completion", "cmd"); code != exitFailure || !strings.Contains(errOut, `"cmd"`) {
		t.Errorf("unknown shell: exit code %d, error %q", code, errOut)
	}
}
