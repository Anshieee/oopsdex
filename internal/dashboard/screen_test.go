package dashboard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// shop is a small project with three known errors and two possible security
// problems.
var shop = map[string]string{
	"composer.json":            `{"require": {"laravel/framework": "^12.0"}}`,
	"storage/logs/laravel.log": "ok\nSQLSTATE[HY000] [2002] Connection refused\nSQLSTATE[HY000] [2002] Connection refused\nRoute [nope] not defined.\n",
	"npm-debug.log":            "npm error code ERESOLVE\n",
	"app/a.php":                "<?php\n$u = DB::select(\"select * from users where name = '$name'\");\n",
	"view.blade.php":           "{!! $note !!}\n",
}

// readProject writes files to a new folder and reads it like the program does.
func readProject(t *testing.T, files map[string]string) Data {
	t.Helper()
	root := filepath.Join(t.TempDir(), "shop")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range files {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := handbook.LoadErrors(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	return Read(root, entries, checks)
}

func open(t *testing.T, columns, rows int, files map[string]string) *Screen {
	t.Helper()
	s := NewScreen(columns, rows, true)
	s.Show(readProject(t, files))
	return s
}

// text is what the user sees. It also checks what must be true for every
// screen: the right number of rows, and none wider than the window.
func text(t *testing.T, s *Screen) string {
	t.Helper()
	rows := s.Draw()
	if len(rows) != s.rows {
		t.Errorf("%dx%d: drew %d rows", s.columns, s.rows, len(rows))
	}
	var b strings.Builder
	for _, r := range rows {
		if r.width() > s.columns {
			t.Errorf("%dx%d: this row is too wide: %q", s.columns, s.rows, r)
		}
		b.WriteString(strings.TrimRight(r.String(), " ") + "\n")
	}
	return b.String()
}

func wantText(t *testing.T, s *Screen, want ...string) {
	t.Helper()
	got := text(t, s)
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("the screen misses %q:\n%s", w, got)
		}
	}
}

func press(s *Screen, keys ...Key) {
	for _, k := range keys {
		s.Press(k)
	}
}

func TestLists(t *testing.T) {
	s := open(t, 80, 24, shop)
	wantText(t, s, "Oopsdex  shop", "Laravel, PHP", "1 Errors (3)", "2 Security (2)",
		"on 2 lines · storage/logs/laravel.log", "npm packages need different versions", "Enter open", "q quit")
	press(s, KeyTab)
	wantText(t, s, "▌● A Blade page prints a variable", "1 place · view.blade.php:1", "1 place · app/a.php:2")
	press(s, KeyFirstTab)
	wantText(t, s, "npm-debug.log")
	press(s, KeySecondTab)
	wantText(t, s, "view.blade.php")
}

func TestOpenAndBack(t *testing.T) {
	s := open(t, 100, 60, shop)
	press(s, KeySecondTab, KeyDown, KeyEnter)
	wantText(t, s, "● A variable is put directly into an SQL query", "Risk\n", "Fix\n", "Where\n    app/a.php:2\n      $u = DB::select",
		"More\n    https://", "oopsdex:ignore", "Esc back")
	press(s, KeyTab)
	wantText(t, s, "oopsdex dashboard --app 8000")
	press(s, KeyTab) // each tab keeps its place
	wantText(t, s, "npm-debug.log")
	press(s, KeyTabBack)
	press(s, KeyTabBack)
	wantText(t, s, "Risk\n")
	press(s, KeyBack)
	wantText(t, s, "▌● A variable is put directly")

	press(s, KeyFirstTab, KeyEnter)
	wantText(t, s, "Cause\n", "Fix\n", "Where\n", "log changed 20")
}

// The same error in two logs is one item, and the newest log is named.
func TestErrorInTwoLogs(t *testing.T) {
	files := map[string]string{}
	for i := range 2 {
		files[fmt.Sprintf("logs/%d.log", i)] = "npm error code ERESOLVE\n"
	}
	s := open(t, 100, 40, files)
	wantText(t, s, "Errors (1)", "on 2 lines in 2 logs · newest: logs/")
	press(s, KeyEnter)
	wantText(t, s, "logs/0.log:1", "logs/1.log:1")
}

func TestScroll(t *testing.T) {
	s := open(t, 60, 12, shop)
	press(s, KeyEnter)
	wantText(t, s, "↓ more")
	press(s, KeyDown)
	first := text(t, s)
	press(s, KeyPageDown, KeyPageUp)
	if got := text(t, s); got != first {
		t.Errorf("page down and up should end at the same place:\n%s", got)
	}
	press(s, KeyEnd, KeyDown, KeyDown)
	wantText(t, s, " end ")
	press(s, KeyUp)
	if strings.Contains(text(t, s), " end ") {
		t.Error("keys pressed at the end must not be remembered")
	}
	press(s, KeyHome)
	wantText(t, s, "↓ more")
}

// The notes below a list can be read with the same keys, however small the
// window is, and the way back leads to the list.
func TestNotesBelowTheList(t *testing.T) {
	s := open(t, 40, 9, shop)
	press(s, KeySecondTab)
	for range 30 {
		press(s, KeyDown)
	}
	wantText(t, s, "comes from.", " end ")
	for range 30 {
		press(s, KeyUp)
	}
	wantText(t, s, "▌● A Blade page", "↓ more")
	press(s, KeyPageDown, KeyPageDown, KeyPageDown, KeyPageDown, KeyPageDown, KeyPageUp, KeyPageUp, KeyPageUp, KeyPageUp, KeyPageUp)
	wantText(t, s, "▌● A Blade page")
}

// Whatever the size and the keys, every row must fit and the selected item must
// be visible.
func TestEverySize(t *testing.T) {
	data := readProject(t, shop)
	keys := []Key{KeyNone, KeyDown, KeyDown, KeyEnter, KeyPageDown, KeyEnd, KeyBack, KeyTab, KeyDown, KeyEnter, KeyDown, KeyBack, KeyTab, KeyDown, KeyEnter, KeyPageDown, KeyBack, KeyHome}
	for columns := 2; columns <= 130; columns += 5 {
		for rows := 1; rows <= 45; rows += 3 {
			s := NewScreen(columns, rows, false)
			s.ShowRequests(Tab{items: []item{requestItem(login), requestItem(login)}, notes: noApp.notes})
			text(t, s)
			s.Show(data)
			for _, k := range keys {
				press(s, k)
				text(t, s)
			}
			if columns >= minColumns && rows >= minRows {
				wantText(t, s, "▌● ", "q quit")
			} else {
				continue
			}
			s.Resize(40, 12)
			wantText(t, s, "▌● ", "q quit")
		}
	}
	s := NewScreen(20, 5, true)
	wantText(t, s, "larger")
}

func TestReload(t *testing.T) {
	s := NewScreen(80, 24, true)
	wantText(t, s, "Reading the project", "1 Errors ")
	if s.Press(KeyReload) != Nothing {
		t.Error("r must do nothing while the project is being read")
	}
	s.Show(readProject(t, shop))
	press(s, KeySecondTab, KeyDown, KeyEnter)
	if s.Press(KeyReload) != Reload {
		t.Error("r must read the project again")
	}
	wantText(t, s, "Reading…", "SQL query")

	// The first problem is fixed, so the open one is now the first.
	fixed := map[string]string{"app/a.php": shop["app/a.php"]}
	s.Show(readProject(t, fixed))
	wantText(t, s, "Security (1)", "Risk", "SQL query")

	s.Press(KeyReload)
	s.Show(readProject(t, map[string]string{"app/a.php": "<?php\n"}))
	wantText(t, s, "Security (0)", "doesn't prove that the project is secure")
	if s.Press(KeyQuit) != Quit {
		t.Error("q must quit")
	}
}

func TestEmptyStates(t *testing.T) {
	s := open(t, 90, 30, nil)
	wantText(t, s, "Errors (0)", "No log files found", "storage/logs", "npm-debug.log", "oopsdex explain path/to/error.log")
	press(s, KeyEnter, KeyDown, KeyTab)
	wantText(t, s, "Security (0)", "Found no code to check", "JavaScript, TypeScript")

	s = open(t, 90, 30, map[string]string{"app.log": "all good\n"})
	wantText(t, s, "No errors found", "Read 1 log")

	s = open(t, 90, 30, map[string]string{"logs/app.log": "ok\nFATAL: flux capacitor\n"})
	wantText(t, s, "No known errors found", "logs/app.log:2\n      FATAL: flux capacitor", handbook.NewEntryURL)

	s = open(t, 90, 30, map[string]string{"logs/app.log": "ok\nError: listen EADDRINUSE :::3000\n"})
	wantText(t, s, "No known errors found", "Looks similar to: The port is already used", "oopsdex show js/node/address-already-in-use")

	s = open(t, 90, 30, map[string]string{"logs/app.log": "FATAL: flux capacitor\n", "a.log": "npm error code ERESOLVE\n"})
	wantText(t, s, "Another log has errors", "logs/app.log")
}

func TestUnreadableProject(t *testing.T) {
	s := NewScreen(80, 24, true)
	s.Show(Read(filepath.Join(t.TempDir(), "gone"), nil, nil))
	wantText(t, s, "Couldn't read the project")
}

func TestManyPlaces(t *testing.T) {
	s := open(t, 100, 40, map[string]string{"a.js": strings.Repeat("eval(code)\n", maxPlaces+1500)})
	press(s, KeySecondTab)
	wantText(t, s, "1,700 places · first: a.js:1")
	press(s, KeyEnter, KeyEnd)
	wantText(t, s, "and 1,500 more places")
}

// Nothing from a log, a file name or the code may control the terminal.
func TestOutsideTextIsSafe(t *testing.T) {
	const evil = "\x1b]0;title\a\x1b[2J\u009b31m\r\b\u202egnp.exe\x7f"
	data := Data{Name: evil, Frameworks: []string{"PHP"}}
	block := []block{{heading, evil}, {paragraphs, evil}, {literal, evil}, {source, evil}, {place, evil}, {remark, evil}}
	data.Errors = Tab{items: []item{{id: "x", title: evil, facts: []string{evil}, file: evil, detail: block}}, notes: block}
	data.Security = Tab{notes: block}

	s := NewScreen(120, 40, true)
	s.Show(data)
	for _, keys := range [][]Key{nil, {KeyEnter}, {KeyTab}} {
		press(s, keys...)
		for _, l := range s.Draw() {
			for _, part := range l {
				got := encode([]line{{{part.text, plain}}}, true)
				body := strings.TrimPrefix(got, "\x1b[1;1H\x1b[0m\x1b[K")
				if strings.ContainsAny(body, "\x1b\a\r\b\u009b\u202e\x7f\n") {
					t.Fatalf("this reaches the terminal: %q", body)
				}
			}
			if l.String() != clean(l.String()) {
				t.Errorf("the layout was made with unclean text, so it may be too wide: %q", l)
			}
		}
	}
}

func TestWideText(t *testing.T) {
	name := "支付网关/🚀👨‍👩‍👧é/ログ"
	files := map[string]string{
		name + "/logs/" + strings.Repeat("長", 40) + ".log": "npm error code ERESOLVE 支付网关🚀🚀\n",
		name + "/a.js": "eval(code) // " + strings.Repeat("🚀支", 60) + "\n",
	}
	data := readProject(t, files)
	if len(data.Errors.items) != 1 || len(data.Security.items) != 1 {
		t.Fatalf("got %+v", data)
	}
	for columns := minColumns; columns < 120; columns++ {
		s := NewScreen(columns, 40, true)
		s.Show(data)
		for _, k := range []Key{KeyNone, KeyEnter, KeyTab, KeyEnter} {
			press(s, k)
			text(t, s) // checks the width of every row
		}
	}
}
