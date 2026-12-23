package explain

import (
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func entry(t *testing.T, id, match string) handbook.Entry {
	t.Helper()
	e, err := handbook.Parse(id, "---\ntitle: "+id+"\nmatch: '"+match+"'\nexample: '"+match+"'\n---\n## Cause\nx\n## Fix\nx\n")
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestLog(t *testing.T) {
	entries := []handbook.Entry{entry(t, "a", "first problem"), entry(t, "b", "second problem")}
	log := "ok\nsecond problem\nfirst problem, first problem\nsecond problem\n"

	report, err := Log(strings.NewReader(log), entries)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Findings) != 2 || len(report.Unknown) != 0 {
		t.Fatalf("got %+v", report)
	}
	b, a := report.Findings[0], report.Findings[1] // in the order of the log
	if b.Entry.ID != "b" || b.FirstLine != 2 || b.LastLine != 4 || b.Count != 2 {
		t.Errorf("second problem: got %+v", b)
	}
	if a.Entry.ID != "a" || a.FirstLine != 3 || a.Count != 1 {
		t.Errorf("an error that is twice on one line counts once, got %+v", a)
	}
}

func TestLogUnknownErrors(t *testing.T) {
	log := "error 1\nerror 1\nerror 2\nfine\nerror 3\nerror 4\n"
	report, err := Log(strings.NewReader(log), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Unknown) != maxUnknown || report.Unknown[1].Text != "error 2" || report.Unknown[1].Line != 3 {
		t.Errorf("got %+v", report.Unknown)
	}
}

// Frameworks add a word like "ERROR" in front of these messages, but it is missing
// when somebody pastes only the message. bot/bot.test.js has the same lines.
func TestLogUnknownErrorsWithoutErrorWord(t *testing.T) {
	for line, want := range map[string]bool{
		`SQLSTATE[42S02]: Base table or view not found: 1146 Table 'app.posts' doesn't exist`: true,
		`Class "App\Models\Post" not found`:                                                   true,
		`Class 'App\Post' not found`:                                                          true, // PHP 7
		`Class AppModelsPost not found`:                                                       true, // a shell removes the quotes and backslashes
		`GET /missing 404 Not Found`:                                                          false,
		`cache key "posts" not found`:                                                         false,
		`Class "App\Models\Post" loaded`:                                                      false,
	} {
		report, err := Log(strings.NewReader(line), nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := len(report.Unknown) == 1; got != want {
			t.Errorf("%s: looks like an error: got %v, want %v", line, got, want)
		}
	}
}
