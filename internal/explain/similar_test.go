package explain

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func realEntries(t testing.TB) []handbook.Entry {
	t.Helper()
	entries, err := handbook.LoadErrors(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

// ids explains a text and returns the entries that look similar.
func ids(t testing.TB, text string, entries []handbook.Entry) string {
	t.Helper()
	report, err := Text(text, entries)
	if err != nil {
		t.Fatal(err)
	}
	var list []string
	for _, e := range report.Similar {
		list = append(list, e.ID)
	}
	return strings.Join(list, " ")
}

// The searches are checked together, so a new entry in the handbook can't break this test.
// bot/bot.test.js checks that the website and the bot find the same.
func TestSimilar(t *testing.T) {
	data, err := os.ReadFile("testdata/searches.json")
	if err != nil {
		t.Fatal(err)
	}
	var searches struct {
		Find    []struct{ Search, Entry string }
		Unknown []string
	}
	if err := json.Unmarshal(data, &searches); err != nil {
		t.Fatal(err)
	}
	entries := realEntries(t)

	var lost []string
	for _, s := range searches.Find {
		report, err := Text(s.Search, entries)
		if err != nil {
			t.Fatal(err)
		}
		found := report.Similar
		for _, f := range report.Findings {
			found = append(found, f.Entry)
		}
		ok := false
		for _, e := range found {
			ok = ok || "errors/"+e.ID == s.Entry
		}
		if !ok {
			lost = append(lost, s.Search)
		}
	}
	if len(lost)*10 > len(searches.Find) {
		t.Errorf("%d of %d searches don't find their entry: %q", len(lost), len(searches.Find), lost)
	}

	var guesses []string
	for _, line := range searches.Unknown {
		if ids(t, line, entries) != "" {
			guesses = append(guesses, line)
		}
	}
	if len(guesses)*100 > len(searches.Unknown)*35 {
		t.Errorf("%d of %d unknown errors get a wrong guess: %q", len(guesses), len(searches.Unknown), guesses)
	}
}

func TestSimilarOnlyWhenNothingIsKnown(t *testing.T) {
	entries := realEntries(t)
	for _, text := range []string{"npm error code ERESOLVE", "", "hello", "Error: something failed"} {
		if got := ids(t, text, entries); got != "" {
			t.Errorf("%q: got %s, want nothing", text, got)
		}
	}
}

// Healthy lines of a log use the same words as errors, so only lines that look like
// an error are searched. Not even a short log is searched as a whole.
func TestSimilarInLogs(t *testing.T) {
	entries := realEntries(t)
	healthy := "[info] docker daemon is running\n[info] circular import check passed\n"
	for log, want := range map[string]string{
		healthy: "",
		healthy + "Error: listen EADDRINUSE :::3000\n" + healthy: "js/node/address-already-in-use",
	} {
		report, err := Log(strings.NewReader(log), entries)
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, e := range report.Similar {
			got += e.ID
		}
		if got != want {
			t.Errorf("got %q, want %q in:\n%s", got, want, log)
		}
	}
}

func TestSameWithTypo(t *testing.T) {
	for pair, want := range map[string]bool{
		"manifest manifset":  true, // swapped
		"manifest manifes":   true, // missing at the end
		"manifest anifest":   true, // missing at the start
		"manifest maniffest": true, // extra
		"manifest manifost":  true, // wrong
		"manifest manifold":  false,
		"manifest man":       false,
		"port sort":          false, // short words are often different words
	} {
		a, b, _ := strings.Cut(pair, " ")
		if sameWithTypo(a, b) != want || sameWithTypo(b, a) != want {
			t.Errorf("%s: want %v", pair, want)
		}
	}
}

func BenchmarkSimilar(b *testing.B) {
	entries := realEntries(b)
	for b.Loop() {
		if ids(b, "circular import", entries) == "" {
			b.Fatal("nothing found")
		}
	}
}
