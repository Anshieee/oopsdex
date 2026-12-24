package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, folder, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(folder, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCheck(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "go.mod", "module x")
	writeFile(t, folder, "main.go", strings.Repeat("c.InsecureSkipVerify = true\n", 7))

	code, out, _ := oopsdex("", "check", folder)
	if code != exitProblem {
		t.Errorf("exit code %d, want %d", code, exitProblem)
	}
	for _, want := range []string{
		"Found: Go\n", "Read 1 code file.", "Possible problem: Go doesn't check who it is talking to",
		"main.go:5\n", "and 2 more places", "Risk:", "Fix:", "1 possible problem in 7 places", "oopsdex:ignore",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output misses %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "main.go:6") {
		t.Errorf("too many places are printed:\n%s", out)
	}

	code, out, _ = oopsdex("", "check", "--json", folder)
	var list []jsonProblem
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		t.Fatal(err)
	}
	if code != exitProblem || len(list) != 7 || list[6].Line != 7 || list[0].ID != "security/go/tls-check-off" {
		t.Errorf("exit code %d, JSON %+v", code, list)
	}
}

func TestCheckNothingFound(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "main.go", "package main\n")
	code, out, _ := oopsdex("", "check", folder)
	if code != exitOK || !strings.Contains(out, "doesn't prove") {
		t.Errorf("exit code %d:\n%s", code, out)
	}
	if code, out, _ = oopsdex("", "check", "--json", folder); code != exitOK || strings.TrimSpace(out) != "[]" {
		t.Errorf("JSON: exit code %d, output %q", code, out)
	}
}

func TestCheckMistakes(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "notes.txt", "hello")
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{folder}, "no code"},
		{[]string{filepath.Join(folder, "nope")}, "no folder called"},
		{[]string{filepath.Join(folder, "notes.txt")}, "is a file"},
		{[]string{folder, folder}, "one folder"},
		{[]string{"--jsn"}, "unknown option"},
	} {
		code, out, errOut := oopsdex("", append([]string{"check"}, tt.args...)...)
		if code != exitFailure || !strings.Contains(errOut, tt.want) || out != "" {
			t.Errorf("check %v: exit code %d, output %q, error %q", tt.args, code, out, errOut)
		}
	}
}

func TestShowCheck(t *testing.T) {
	if code, out, _ := oopsdex("", "show", "csrf-exempt"); code != exitOK || !strings.Contains(out, "Unsafe: @csrf_exempt") {
		t.Errorf("exit code %d:\n%s", code, out)
	}
	if code, _, errOut := oopsdex("", "show", "sql-injection"); code != exitFailure || !strings.Contains(errOut, "security/go/sql-injection") {
		t.Errorf("an ID that fits several checks: exit code %d, %s", code, errOut)
	}
	if _, out, _ := oopsdex("", "list", "security"); strings.Count(out, "\n") < 25 {
		t.Errorf("list security:\n%s", out)
	}
}

func TestCheckSince(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git isn't installed")
	}
	folder := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = folder
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	const unsafe = "c.InsecureSkipVerify = true\n"
	git("init", "-q")
	git("symbolic-ref", "HEAD", "refs/heads/main")
	writeFile(t, folder, "old.go", unsafe)
	writeFile(t, folder, "main.go", "package main\n"+unsafe)
	git("add", "-A")
	git("commit", "-q", "-m", "x")
	git("checkout", "-q", "-b", "work")

	code, out, errOut := oopsdex("", "check", "--since", "main", folder)
	if code != exitOK || !strings.Contains(out, "No known problems found on these lines") {
		t.Errorf("nothing changed: exit code %d:\n%s%s", code, out, errOut)
	}
	if code, out, _ = oopsdex("", "check", "--since=main", "--json", folder); code != exitOK || strings.TrimSpace(out) != "[]" {
		t.Errorf("nothing changed, JSON: exit code %d, output %q", code, out)
	}

	writeFile(t, folder, "main.go", "package main\n"+unsafe+unsafe)
	writeFile(t, folder, "new.go", unsafe)
	code, out, _ = oopsdex("", "check", folder, "--since", "main")
	if code != exitProblem || !strings.Contains(out, "since main") || !strings.Contains(out, "main.go:3\n") ||
		!strings.Contains(out, "new.go:1\n") || !strings.Contains(out, "in 2 places") {
		t.Errorf("exit code %d:\n%s", code, out)
	}

	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"check", folder, "--since"}, "name of a branch"},
		{[]string{"check", folder, "--since="}, "name of a branch"},
		{[]string{"check", "--since", "--json", folder}, "name of a branch"},
		{[]string{"check", "--since", "nope", folder}, "no branch or commit"},
		{[]string{"check", "--since", "main", t.TempDir()}, "isn't in a Git repository"},
		{[]string{"watch", "--since=main", folder}, "unknown option"},
	} {
		if code, out, errOut := oopsdex("", tt.args...); code != exitFailure || !strings.Contains(errOut, tt.want) || out != "" {
			t.Errorf("%v: exit code %d, output %q, error %q", tt.args, code, out, errOut)
		}
	}
}
