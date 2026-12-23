package explain

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func writeLog(t *testing.T, root, name string, text []byte, age time.Duration) {
	t.Helper()
	file := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, text, 0o644); err != nil {
		t.Fatal(err)
	}
	changed := time.Now().Add(-age)
	if err := os.Chtimes(file, changed, changed); err != nil {
		t.Fatal(err)
	}
}

func TestIsProjectLog(t *testing.T) {
	for name, want := range map[string]bool{
		"app.log": true, "APP.LOG": true, "storage/logs/laravel.log": true, "log/development.log": true,
		"logs/2026/app.log": true, "apps/api/logs/a.log": true, "apps/web/npm-debug.log": true,
		"docs/example.log": false, "blog/a.log": false, "logs/readme.md": false, "catalog/x.log": false,
	} {
		if IsProjectLog(name) != want {
			t.Errorf("IsProjectLog(%q) = %v", name, !want)
		}
	}
}

func TestProject(t *testing.T) {
	root := t.TempDir()
	entries := []handbook.Entry{entry(t, "a", "first problem")}
	writeLog(t, root, "storage/logs/old.log", []byte("first problem\n"), 2*time.Hour)
	writeLog(t, root, "new.log", []byte("ok\nfirst problem\n"), time.Hour)
	writeLog(t, root, "logs/unknown.log", []byte("Error: flux\n"), 3*time.Hour)
	writeLog(t, root, "node_modules/x/npm-debug.log", []byte("first problem\n"), 0)
	writeLog(t, root, "tests/logs/a.log", []byte("first problem\n"), 0)

	report, err := Project(root, entries)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, l := range report.Logs {
		names = append(names, l.File)
	}
	if want := []string{"new.log", "storage/logs/old.log", "logs/unknown.log"}; !slices.Equal(names, want) {
		t.Fatalf("got %v, want %v", names, want)
	}
	if f := report.Logs[0].Report.Findings; len(f) != 1 || f[0].FirstLine != 2 || report.Logs[0].Cut {
		t.Errorf("new.log: got %+v", report.Logs[0])
	}
	if len(report.Logs[2].Report.Unknown) != 1 {
		t.Errorf("unknown.log: got %+v", report.Logs[2])
	}

	if _, err := Project(filepath.Join(root, "nope"), entries); err == nil {
		t.Error("a missing folder must be an error")
	}
}

func TestProjectManyLogs(t *testing.T) {
	root := t.TempDir()
	for i := range MaxLogs + 5 {
		writeLog(t, root, fmt.Sprintf("logs/%02d.log", i), nil, time.Duration(i)*time.Hour)
	}
	report, err := Project(root, nil)
	if err != nil || len(report.Logs) != MaxLogs || report.Older != 5 || report.Logs[0].File != "logs/00.log" {
		t.Errorf("got %d logs, %d older, %v", len(report.Logs), report.Older, err)
	}
}

// Of a huge log, only the end counts, also when Windows wrote it as UTF-16.
func TestProjectHugeLog(t *testing.T) {
	entries := []handbook.Entry{entry(t, "a", "first problem"), entry(t, "b", "second problem")}
	filler := strings.Repeat(strings.Repeat("x", 99)+"\n", MaxTail/100+10)
	log := "first problem\n" + filler + "second problem\n"

	units := utf16.Encode([]rune("\ufefffirst problem\n" + filler[:len(filler)/2] + "second problem\n"))
	wide := make([]byte, 0, 2*len(units))
	for _, u := range units {
		wide = binary.LittleEndian.AppendUint16(wide, u)
	}

	for name, data := range map[string][]byte{"UTF-8": []byte(log), "UTF-16": wide} {
		root := t.TempDir()
		writeLog(t, root, "a.log", data, 0)
		report, err := Project(root, entries)
		if err != nil {
			t.Fatal(err)
		}
		l := report.Logs[0]
		if !l.Cut || len(l.Report.Findings) != 1 || l.Report.Findings[0].Entry.ID != "b" {
			t.Errorf("%s: got %+v", name, l)
		}
	}
}
