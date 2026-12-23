package cli

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
)

func entries(t testing.TB) []handbook.Entry {
	t.Helper()
	list, err := handbook.LoadErrors(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// oopsdex runs the program like a user would.
func oopsdex(stdin string, args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	app := App{Handbook: os.DirFS("../.."), Stdin: strings.NewReader(stdin), Stdout: &out, Stderr: &errOut}
	code = app.Run(args)
	return code, out.String(), errOut.String()
}

func explainJSON(t *testing.T, stdin string, args ...string) []jsonFinding {
	t.Helper()
	_, out, errOut := oopsdex(stdin, append([]string{"explain", "--json"}, args...)...)
	var list []jsonFinding
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		t.Fatalf("output isn't JSON: %v\n%s%s", err, out, errOut)
	}
	return list
}

// The logs in testdata/ come from real failures; only paths were changed.
func TestExplainRealLogs(t *testing.T) {
	got := explainJSON(t, "", "testdata/laravel.log")
	want := []struct {
		id    string
		count int
	}{
		{"php/laravel/vite-manifest-not-found", 0}, // Laravel repeats this one in the trace
		{"php/laravel/route-not-defined", 3},
		{"php/laravel/target-class-does-not-exist", 1},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d findings, want %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i].ID != w.id {
			t.Errorf("finding %d is %s, want %s", i, got[i].ID, w.id)
		}
		// Laravel writes the message twice on one line. That counts once.
		if w.count > 0 && got[i].Count != w.count {
			t.Errorf("%s: counted %d times, want %d", w.id, got[i].Count, w.count)
		}
	}
	if got[1].Text[:len("Route [nope] not defined")] != "Route [nope] not defined" {
		t.Errorf("text should start at the error, got %q", got[1].Text)
	}

	got = explainJSON(t, "", "testdata/npm-eresolve.log")
	if len(got) != 1 || got[0].ID != "js/npm/eresolve" || got[0].FirstLine != 1 {
		t.Errorf("npm log: got %+v", got)
	}
}

func TestExplainInputs(t *testing.T) {
	const msg = "npm error code ERESOLVE"
	file := filepath.Join(t.TempDir(), "my build.log")
	if err := os.WriteFile(file, []byte("ok\n"+msg+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, tt := range map[string]struct {
		stdin string
		args  []string
		line  int
	}{
		"pasted text":       {"", []string{msg}, 1},
		"pipe":              {"a\nb\n" + msg, nil, 3},
		"dash":              {msg, []string{"-"}, 1},
		"file with a space": {"", []string{file}, 2},
	} {
		got := explainJSON(t, tt.stdin, tt.args...)
		if len(got) != 1 || got[0].FirstLine != tt.line {
			t.Errorf("%s: got %+v", name, got)
		}
	}
}

func TestExplainCompressedLog(t *testing.T) {
	var data bytes.Buffer
	w := gzip.NewWriter(&data)
	fmt.Fprintln(w, "ok\nnpm error code ERESOLVE")
	w.Close()
	folder := t.TempDir()
	writeFile(t, folder, "build.log.2.gz", data.String())
	writeFile(t, folder, "broken.gz", data.String()[:data.Len()/2])

	for name, got := range map[string][]jsonFinding{
		"file": explainJSON(t, "", filepath.Join(folder, "build.log.2.gz")),
		"pipe": explainJSON(t, data.String()),
	} {
		if len(got) != 1 || got[0].ID != "js/npm/eresolve" || got[0].FirstLine != 2 {
			t.Errorf("%s: got %+v", name, got)
		}
	}

	code, out, errOut := oopsdex("", "explain", filepath.Join(folder, "broken.gz"))
	if code != exitFailure || !strings.Contains(errOut, "broken.gz: this compressed log (.gz) is damaged") || out != "" {
		t.Errorf("broken file: exit code %d, output %q, error %q", code, out, errOut)
	}
}

func TestExplainOutput(t *testing.T) {
	log := "start\n" + strings.Repeat("Error: Cannot find module 'x'\n", 1500)
	code, out, _ := oopsdex(log, "explain")
	if code != exitOK {
		t.Errorf("exit code %d, want %d", code, exitOK)
	}
	for _, want := range []string{"Cannot find module 'x'", "line 2, seen on 1,500 lines, last on line 1,501", "Cause:", "Fix:"} {
		if !strings.Contains(out, want) {
			t.Errorf("output misses %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "```") {
		t.Error("code block marks should not be printed")
	}

	_, out, _ = oopsdex("", "explain", "testdata/laravel.log", "testdata/npm-eresolve.log")
	if !strings.Contains(out, "=== testdata/laravel.log ===") || !strings.Contains(out, "=== testdata/npm-eresolve.log ===") {
		t.Errorf("with several files, each needs a heading:\n%s", out)
	}
}

func TestExplainNothingKnown(t *testing.T) {
	code, out, _ := oopsdex("fine\nFATAL: flux capacitor\nFATAL: flux capacitor\n", "explain")
	if code != exitNothing {
		t.Errorf("exit code %d, want %d", code, exitNothing)
	}
	if strings.Count(out, "flux capacitor") != 1 || !strings.Contains(out, "line 2") || !strings.Contains(out, handbook.NewEntryURL) {
		t.Errorf("the unknown error should be shown once, with a link:\n%s", out)
	}

	code, out, _ = oopsdex("all good\n", "explain")
	if code != exitNothing || !strings.Contains(out, "No errors found") {
		t.Errorf("clean log: exit code %d\n%s", code, out)
	}
	if _, out, _ = oopsdex("all good\n", "explain", "--json"); strings.TrimSpace(out) != "[]" {
		t.Errorf("clean log as JSON: got %s, want []", out)
	}
}

func TestExplainSimilar(t *testing.T) {
	code, out, _ := oopsdex("", "explain", "circular import")
	if code != exitNothing || !strings.Contains(out, "looks similar") || !strings.Contains(out, "oopsdex show python/circular-import") {
		t.Errorf("a few words: exit code %d, want %d\n%s", code, exitNothing, out)
	}
	code, out, _ = oopsdex("ok\nError: listen EADDRINUSE :::3000\n", "explain")
	if code != exitNothing || !strings.Contains(out, "line 2") || !strings.Contains(out, "oopsdex show js/node/address-already-in-use") {
		t.Errorf("a line in a log: exit code %d, want %d\n%s", code, exitNothing, out)
	}
	// Scripts and CI must be able to trust the JSON, so it has no guesses.
	if _, out, _ = oopsdex("", "explain", "--json", "circular import"); strings.TrimSpace(out) != "[]" {
		t.Errorf("as JSON: got %s, want []", out)
	}
}

func TestExplainVeryLongLine(t *testing.T) {
	msg := "Error: Cannot find module 'x' "
	line := msg + strings.Repeat("y", 2*logs.MaxPiece) + msg
	got := explainJSON(t, line)
	if len(got) != 1 || got[0].Count != 1 || len([]rune(got[0].Text)) != logs.MaxExcerpt+1 {
		t.Errorf("one line should count once and be shortened, got %+v", got)
	}
}

func TestListAndShow(t *testing.T) {
	_, out, _ := oopsdex("", "list")
	if n := strings.Count(out, "\n"); n <= len(entries(t)) {
		t.Errorf("list printed %d lines, want errors and security checks", n)
	}
	for _, stack := range []string{"laravel", "php/laravel", "php"} {
		if _, out, _ = oopsdex("", "list", stack); !strings.Contains(out, "missing-app-key") || strings.Contains(out, "eresolve") {
			t.Errorf("list %s:\n%s", stack, out)
		}
	}
	if code, _, errOut := oopsdex("", "list", "cobol"); code != exitFailure || !strings.Contains(errOut, "cobol") {
		t.Errorf("list of an unknown stack: %d %s", code, errOut)
	}
	for _, id := range []string{"php/laravel/missing-app-key", "missing-app-key"} {
		if code, out, _ := oopsdex("", "show", id); code != exitOK || !strings.Contains(out, "key:generate") {
			t.Errorf("show %s: %d\n%s", id, code, out)
		}
	}
}

func TestMistakes(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"explian"}, "Unknown command"},
		{[]string{"explain", "nope.log"}, "no file called"},
		{[]string{"explain", "a b", "c d"}, "no file called"},
		{[]string{"explain", "testdata"}, "is a folder"},
		{[]string{"explain", "--jsn"}, "unknown option"},
		{[]string{"show"}, "give one ID"},
		{[]string{"show", "nope"}, "no entry"},
		{[]string{"scan", "no-such-folder"}, "no-such-folder"},
		{[]string{"dashboard", "no-such-folder"}, "no folder called"},
		{[]string{"dashboard", ".", "."}, "dashboard reads one folder"},
		{[]string{"dashboard", "--json"}, "unknown option"},
		{[]string{"dashboard", "--app"}, "the port of your app"},
		{[]string{"dashboard", "--app", "https://shop.com"}, "the port of your app"},
		{[]string{"dashboard", "--app=70000"}, "the port of your app"},
		{[]string{"dashboard", "--app", "http://localhost:8000/"}, "needs a terminal window"},
		{[]string{"dashboard"}, `needs a terminal window, and this isn't one. For files, pipes and CI, use "oopsdex explain <file>" and "oopsdex check [folder]"`},
	} {
		code, out, errOut := oopsdex("", tt.args...)
		if code != exitFailure || !strings.Contains(errOut, tt.want) || out != "" {
			t.Errorf("%v: exit code %d, output %q, error %q", tt.args, code, out, errOut)
		}
	}
}

func TestHelpAndVersion(t *testing.T) {
	for _, args := range [][]string{nil, {"help"}, {"--help"}, {"check", "--help"}, {"explain", "-h"}} {
		if code, out, _ := oopsdex("", args...); code != exitOK || !strings.Contains(out, "Usage:") {
			t.Errorf("%v: exit code %d", args, code)
		}
	}
	if code, out, _ := oopsdex("", "--version"); code != exitOK || !strings.HasPrefix(out, "oopsdex ") {
		t.Errorf("version: %d %q", code, out)
	}
}

// BenchmarkExplain shows how many MB of ordinary log lines are read per second.
func BenchmarkExplain(b *testing.B) {
	list := entries(b)
	line := "[2026-12-23 11:54:41] production.INFO: Request handled {\"path\":\"/orders/42\",\"status\":200,\"ms\":37,\"user\":1289}\n"
	log := strings.Repeat(line, 100_000)
	b.SetBytes(int64(len(log)))
	for b.Loop() {
		if _, err := explain.Log(strings.NewReader(log), list); err != nil {
			b.Fatal(err)
		}
	}
}
