package packages

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

// lists plays OSV.dev and Packagist. It keeps every question, to prove what is sent.
type lists struct {
	osv        map[string]string // "ecosystem name version" → the records as JSON, without [ ]
	packagist  string            // the answer
	more       map[string]string // like osv, for the second page
	mu         sync.Mutex
	asked      []string
	statusCode int
}

func (l *lists) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	l.mu.Lock()
	l.asked = append(l.asked, r.Method+" "+r.URL.String()+" "+string(body))
	l.mu.Unlock()
	if l.statusCode != 0 {
		w.WriteHeader(l.statusCode)
		return
	}
	key := func(q query) string { return q.Package.Ecosystem + " " + q.Package.Name + " " + q.Version }
	switch r.URL.Path {
	case "/v1/querybatch":
		var question struct{ Queries []query }
		json.Unmarshal(body, &question)
		var results []string
		for _, q := range question.Queries {
			if l.osv[key(q)] != "" {
				results = append(results, `{"vulns": [{"id": "X", "modified": "2026-01-01T00:00:00Z"}]}`)
			} else {
				results = append(results, `{}`)
			}
		}
		fmt.Fprintf(w, `{"results": [%s]}`, strings.Join(results, ","))
	case "/v1/query":
		var q query
		json.Unmarshal(body, &q)
		switch {
		case q.Page == "2":
			fmt.Fprintf(w, `{"vulns": [%s]}`, l.more[key(q)])
		case l.more[key(q)] != "":
			fmt.Fprintf(w, `{"vulns": [%s], "next_page_token": "2"}`, l.osv[key(q)])
		default:
			fmt.Fprintf(w, `{"vulns": [%s]}`, l.osv[key(q)])
		}
	case "/api/security-advisories/":
		fmt.Fprintf(w, `{"advisories": %s}`, l.packagist)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (l *lists) ask(t *testing.T, list ...Package) ([]Result, error) {
	t.Helper()
	server := httptest.NewServer(l)
	defer server.Close()
	return Ask(Sources{server.URL, server.URL}, list)
}

// osvRecord is a problem of one package, with one range.
func osvRecord(id, aliases, severity, ecosystem, name, introduced, fixed string) string {
	end := ""
	if fixed != "" {
		end = fmt.Sprintf(`, {"fixed": %q}`, fixed)
	}
	return fmt.Sprintf(`{"id": %q, "summary": "Title of %[1]s", "aliases": [%[2]s], "database_specific": {"severity": %[3]q},
		"affected": [
			{"package": {"name": "another-one", "ecosystem": %[4]q}, "ranges": [{"type": "SEMVER", "events": [{"introduced": "0"}, {"fixed": "99.0.0"}]}]},
			{"package": {"name": %[5]q, "ecosystem": %[4]q}, "ranges": [
				{"type": "GIT", "events": [{"introduced": "0"}, {"fixed": "abcdef"}]},
				{"type": "SEMVER", "events": [{"introduced": %[6]q}%[7]s]}]}]}`,
		id, aliases, severity, ecosystem, name, introduced, end)
}

func TestAsk(t *testing.T) {
	l := &lists{
		osv: map[string]string{
			"npm lodash 4.17.15": osvRecord("GHSA-low", ``, "LOW", "npm", "lodash", "0", "4.17.19") + "," +
				osvRecord("GHSA-high", `"CVE-1"`, "HIGH", "npm", "lodash", "4.0.0", "4.17.21"),
			// The same problem from two lists. Only GitHub's says how bad it is.
			"PyPI django 3.2.0": osvRecord("PYSEC-1", `"CVE-2", "GHSA-critical"`, "", "PyPI", "Django", "3.2", "3.2.13") + "," +
				osvRecord("GHSA-critical", `"CVE-2"`, "CRITICAL", "PyPI", "Django", "3.2", "3.2.13"),
			"npm evil 0.1.1": osvRecord("GHSA-evil", ``, "CRITICAL", "npm", "evil", "0", "") + "," +
				osvRecord("MAL-1", ``, "", "npm", "evil", "0", ""),
			"npm mistake 1.0.0": `{"id": "GHSA-x", "summary": "Taken back", "withdrawn": "2026-01-01T00:00:00Z"}`,
			"Go paged v1.0.0":   osvRecord("GO-1", ``, "", "Go", "paged", "0", "1.0.1"),
		},
		more:      map[string]string{"Go paged v1.0.0": osvRecord("GO-2", ``, "", "Go", "paged", "0", "1.0.2")},
		packagist: `[]`,
	}
	got, err := l.ask(t,
		Package{Ecosystem: "npm", Name: "fine", Version: "1.0.0"},
		Package{Ecosystem: "Go", Name: "paged", Version: "v1.0.0"},
		Package{Ecosystem: "npm", Name: "lodash", Version: "4.17.15"},
		Package{Ecosystem: "npm", Name: "mistake", Version: "1.0.0"},
		Package{Ecosystem: "PyPI", Name: "django", Version: "3.2.0"},
		Package{Ecosystem: "npm", Name: "evil", Version: "0.1.1"},
	)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, r := range got {
		line := fmt.Sprintf("%s → %q, no fix %d:", r.Name, r.UpdateTo, r.NoFix)
		for _, p := range r.Problems {
			line += fmt.Sprintf(" %s %s %q %v", p.ID, p.Severity, p.Fixed, p.Malicious)
		}
		lines = append(lines, line)
	}
	want := []string{
		`evil → "", no fix 2: MAL-1 critical "" true GHSA-evil critical "" false`,
		`django → "3.2.13", no fix 0: GHSA-critical critical "3.2.13" false`,
		`lodash → "4.17.21", no fix 0: GHSA-high high "4.17.21" false GHSA-low low "4.17.19" false`,
		`paged → "1.0.2", no fix 0: GO-1 unknown "1.0.1" false GO-2 unknown "1.0.2" false`,
	}
	if !slices.Equal(lines, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}
	if d := got[1].Problems[0]; !slices.Equal(d.Aliases, []string{"CVE-2", "PYSEC-1"}) || d.Link != "https://osv.dev/vulnerability/GHSA-critical" {
		t.Errorf("aliases or link are wrong: %+v", d)
	}
	for _, q := range l.asked {
		if strings.Contains(q, "security-advisories") {
			t.Error("asked Packagist, but there is no PHP package")
		}
	}
}

func TestAskPackagist(t *testing.T) {
	l := &lists{
		osv: map[string]string{
			"Packagist a/both v1.0.0": osvRecord("GHSA-both", `"CVE-1"`, "HIGH", "Packagist", "a/both", "0", "1.0.5"),
		},
		packagist: `{
			"a/both": [
				{"advisoryId": "PKSA-1", "title": "The same", "cve": "CVE-1", "affectedVersions": "<1.0.5", "severity": "high", "link": "https://example.com/1", "sources": []},
				{"advisoryId": "PKSA-2", "title": "New", "cve": null, "affectedVersions": ">=1.0.0,<1.0.9", "severity": "critical", "link": "https://example.com/2",
				 "sources": [{"name": "GitHubRepository", "remoteId": "GHSA-new"}, {"name": "FriendsOfPHP/security-advisories", "remoteId": "a/both/x.yaml"}]},
				{"advisoryId": "PKSA-3", "title": "Old", "cve": null, "affectedVersions": "<0.9", "severity": null, "link": "", "sources": []}],
			"a/last": [
				{"advisoryId": "PKSA-4", "title": "No fix named", "cve": null, "affectedVersions": "<=2.0.57|>=3.0.0,<=3.0.59", "severity": null, "link": "https://example.com/4", "sources": []},
				{"advisoryId": "PKSA-5", "title": "With a fix", "cve": null, "affectedVersions": ">=3.0.0,<3.0.58", "severity": "low", "link": "https://example.com/5", "sources": []}]
		}`,
	}
	got, err := l.ask(t,
		Package{Ecosystem: "Packagist", Name: "a/both", Version: "v1.0.0"},
		Package{Ecosystem: "Packagist", Name: "a/fine", Version: "1.0.0"},
		Package{Ecosystem: "Packagist", Name: "a/last", Version: "3.0.57"},
		Package{Ecosystem: "npm", Name: "npm-secret", Version: "9.9.9"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %+v", got)
	}
	both, last := got[0], got[1]
	if len(both.Problems) != 2 || both.Problems[0].ID != "PKSA-2" || both.Problems[0].Link != "https://example.com/2" ||
		!slices.Contains(both.Problems[0].Aliases, "GHSA-new") || both.Problems[1].ID != "GHSA-both" || both.UpdateTo != "1.0.9" {
		t.Errorf("both lists together: %+v", both)
	}
	if len(last.Problems) != 2 || last.NoFix != 1 || last.UpdateTo != "3.0.58" || last.Above != "3.0.59" {
		t.Errorf("only the last bad version is known: %+v", last)
	}
	for _, q := range l.asked {
		if strings.Contains(q, "security-advisories") && (strings.Contains(q, "npm-secret") || strings.Contains(q, "3.0.57")) {
			t.Errorf("Packagist should only get the names of PHP packages: %s", q)
		}
	}
}

// TestSent proves the sentence that people read before we send something.
func TestSent(t *testing.T) {
	l := &lists{osv: map[string]string{"npm lodash 4.17.15": osvRecord("GHSA-1", ``, "LOW", "npm", "lodash", "0", "4.17.19")}}
	p := Package{Ecosystem: "npm", Name: "lodash", Version: "4.17.15", Files: []string{"secret-client/package-lock.json"}}
	if _, err := l.ask(t, p); err != nil {
		t.Fatal(err)
	}
	const about = `{"package":{"name":"lodash","ecosystem":"npm"},"version":"4.17.15"}`
	want := []string{
		`POST /v1/querybatch {"queries":[` + about + `]}`,
		`POST /v1/query ` + about,
		`POST /v1/query ` + strings.Replace(about, "4.17.15", "4.17.19", 1), // is the suggested version fine?
	}
	if !slices.Equal(l.asked, want) {
		t.Errorf("sent\n%s\nwant\n%s", strings.Join(l.asked, "\n"), strings.Join(want, "\n"))
	}
}

func TestManyPackages(t *testing.T) {
	l := &lists{osv: map[string]string{"npm p2400 1.0.0": osvRecord("GHSA-1", ``, "LOW", "npm", "p2400", "0", "1.0.1")}}
	var list []Package
	for i := range 2500 {
		list = append(list, Package{Ecosystem: "npm", Name: fmt.Sprint("p", i), Version: "1.0.0"})
	}
	got, err := l.ask(t, list...)
	if err != nil || len(got) != 1 || got[0].Name != "p2400" {
		t.Errorf("error %v, got %+v", err, got)
	}
	if len(l.asked) != 5 {
		t.Errorf("sent %d requests, want 3 with at most 1,000 packages and 2 for the one with a problem", len(l.asked))
	}
}

// If a list doesn't answer, that must never look like "no problems".
func TestNoAnswer(t *testing.T) {
	php := Package{Ecosystem: "Packagist", Name: "a/b", Version: "1.0.0"}
	for name, tt := range map[string]struct {
		lists *lists
		want  string
	}{
		"busy":            {&lists{statusCode: http.StatusTooManyRequests}, "429"},
		"not JSON":        {&lists{packagist: `<html>`}, "can't read the answer of Packagist"},
		"another answer":  {&lists{packagist: `"no"`}, "can't read the answer of Packagist"},
		"no answer":       {&lists{packagist: `null`}, "can't read the answer of Packagist"},
		"details missing": {&lists{packagist: `[]`, osv: map[string]string{"Packagist a/b 1.0.0": "oops"}}, "can't read the answer of OSV.dev"},
	} {
		if got, err := tt.lists.ask(t, php); err == nil || !strings.Contains(err.Error(), tt.want) || !strings.Contains(err.Error(), "weren't checked") {
			t.Errorf("%s: got %v and error %v", name, got, err)
		}
	}
	server := httptest.NewServer(&lists{})
	server.Close()
	if _, err := Ask(Sources{server.URL, server.URL}, []Package{php}); err == nil || !strings.Contains(err.Error(), "Check your internet connection") {
		t.Errorf("offline: got error %v", err)
	}
	short := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, `{"results": []}`) }))
	defer short.Close()
	if _, err := Ask(Sources{short.URL, short.URL}, []Package{{Ecosystem: "npm", Name: "a", Version: "1.0.0"}}); err == nil {
		t.Error("an answer for fewer packages should give an error")
	}
}

// The question must not go to another server, also if an answer says so.
func TestNoRedirect(t *testing.T) {
	asked := false
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { asked = true }))
	defer other.Close()
	server := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusTemporaryRedirect))
	defer server.Close()
	_, err := Ask(Sources{server.URL, server.URL}, []Package{{Ecosystem: "npm", Name: "a", Version: "1.0.0"}})
	if err == nil || asked {
		t.Errorf("error %v, asked the other server: %v", err, asked)
	}
}

// lastRecord is a problem of which only the last bad version is known.
func lastRecord(id, aliases, name, last string) string {
	return strings.Replace(osvRecord(id, aliases, "HIGH", "PyPI", name, "0", "X"), `{"fixed": "X"}`, fmt.Sprintf(`{"last_affected": %q}`, last), 1)
}

// TestUpdateTo has the difficult cases, all found in real packages.
func TestUpdateTo(t *testing.T) {
	py := func(id, aliases, name, from, to string) string {
		return osvRecord(id, aliases, "HIGH", "PyPI", name, from, to)
	}
	for _, tt := range []struct {
		name     string // of the package
		osv      map[string]string
		updateTo string
		above    string
		noFix    int
		problems string
	}{
		{"tmp", map[string]string{ // the first fix has a new problem
			"PyPI tmp 0.2.5": py("GHSA-1", ``, "tmp", "0", "0.2.6"),
			"PyPI tmp 0.2.6": py("GHSA-2", ``, "tmp", "0.2.6", "0.2.7"),
		}, "0.2.7", "", 0, "GHSA-1 0.2.6"},
		{"python-jose", map[string]string{ // two problems that name each other
			"PyPI python-jose 0.2.5": lastRecord("GHSA-1", `"GHSA-2"`, "python-jose", "3.5.0") + "," +
				py("GHSA-2", `"GHSA-1"`, "python-jose", "0", "3.4.0") + "," +
				py("PYSEC-1", `"GHSA-1", "GHSA-2"`, "python-jose", "0", "3.4.0"),
		}, "3.4.0", "3.5.0", 1, "GHSA-1 , GHSA-2 3.4.0"},
		{"jsonpickle", map[string]string{ // two lists disagree
			"PyPI jsonpickle 0.2.5": lastRecord("GHSA-1", ``, "jsonpickle", "1.4.2") + "," + py("PYSEC-1", `"GHSA-1"`, "jsonpickle", "0", "1.4.2"),
		}, "", "1.4.2", 1, "GHSA-1 "},
		{"second-list", map[string]string{ // only the second list knows the fix
			"PyPI second-list 0.2.5": py("GHSA-1", ``, "second-list", "0", "") + "," + py("PYSEC-1", `"GHSA-1"`, "second-list", "0", "1.0"),
		}, "1.0", "", 0, "GHSA-1 1.0"},
		{"dompurify", map[string]string{ // the update is newer than the last bad version
			"PyPI dompurify 0.2.5": lastRecord("GHSA-1", ``, "dompurify", "3.4.6") + "," + py("GHSA-2", ``, "dompurify", "0", "3.5.0"),
		}, "3.5.0", "", 0, "GHSA-1 , GHSA-2 3.5.0"},
		{"certifi", map[string]string{ // the record names this version, but its range begins later
			"PyPI certifi 0.2.5": py("GHSA-1", ``, "certifi", "2021.5.30", "2024.7.4"),
		}, "2024.7.4", "", 0, "GHSA-1 2024.7.4"},
		{"marsdb", map[string]string{
			"PyPI marsdb 0.2.5": py("GHSA-1", ``, "marsdb", "0", "") + "," + lastRecord("GHSA-2", ``, "marsdb", "0.6"),
		}, "", "", 2, "GHSA-1 , GHSA-2 "},
	} {
		got, err := (&lists{osv: tt.osv}).ask(t, Package{Ecosystem: "PyPI", Name: tt.name, Version: "0.2.5"})
		if err != nil || len(got) != 1 {
			t.Errorf("%s: error %v, got %+v", tt.name, err, got)
			continue
		}
		var problems []string
		for _, p := range got[0].Problems {
			problems = append(problems, p.ID+" "+p.Fixed)
		}
		r := got[0]
		if all := strings.Join(problems, ", "); r.UpdateTo != tt.updateTo || r.Above != tt.above || r.NoFix != tt.noFix || all != tt.problems {
			t.Errorf("%s: update to %q, above %q, no fix %d, problems %q", tt.name, r.UpdateTo, r.Above, r.NoFix, all)
		}
	}
}

func TestTitle(t *testing.T) {
	for _, tt := range []struct {
		r    record
		want string
	}{
		{record{ID: "X", Summary: " Short "}, "Short"},
		{record{ID: "X", Details: "First line.\nSecond"}, "First line."},
		{record{ID: "X"}, "X"},
		{record{ID: "X", Summary: strings.Repeat("é", 350)}, strings.Repeat("é", 300) + "…"},
	} {
		if got := title(tt.r); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}
