package packages

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// OSV is the address of OSV.dev, a public and free list of security problems in packages.
// Google runs it, and it has the lists of GitHub, PyPI, Go, Rust and others.
const OSV = "https://api.osv.dev"

const (
	perRequest = 1000 // OSV.dev takes no more packages at once
	atOnce     = 8    // requests
	maxAnswer  = 100 << 20
	maxTitle   = 300 // letters
)

// Severity says how bad a problem is. Higher is worse.
type Severity int

const (
	Unknown Severity = iota
	Low
	Medium
	High
	Critical
)

func (s Severity) String() string {
	return [...]string{"unknown", "low", "medium", "high", "critical"}[s]
}

// Problem is a known security problem of a package.
type Problem struct {
	ID        string
	Aliases   []string // its names in other lists, like CVE-2021-23337
	Title     string
	Severity  Severity
	Malicious bool   // somebody made the package to attack people
	Fixed     string // the first version without it, or empty if none is known
	Link      string // a page about it
	ranges    []versionRange
}

// Result is a package that has known problems, the worst one first.
type Result struct {
	Package
	Problems []Problem
	UpdateTo string // the version without all problems that have a fix, or empty if none has one
	NoFix    int    // problems without a known fix
	Above    string // if the lists only say the last bad version of those: the update must be newer
}

// Sources are the addresses of the lists of problems, so that tests can use their own.
type Sources struct{ OSV, Packagist string }

// Public has the real addresses.
var Public = Sources{OSV, Packagist}

// Ask sends the names and versions of the packages to OSV.dev, and the names of the PHP
// packages to Packagist. It also asks about the versions that it suggests. It sends nothing
// else, and returns the packages with known problems, the worst first.
func Ask(from Sources, list []Package) ([]Result, error) {
	a := asker{from: from, client: http.Client{
		Timeout: 60 * time.Second,
		// The questions only go to the two addresses, never to one that an answer names.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}

	// First all packages with short answers, then the details of the few that have problems.
	var php []Package
	for _, p := range list {
		if p.Ecosystem == "Packagist" {
			php = append(php, p)
		}
	}
	groups := slices.Collect(slices.Chunk(list, perRequest))
	phpGroups := slices.Collect(slices.Chunk(php, perRequest))
	bad := make([][]bool, len(groups))
	known := make([]map[string][]advisory, len(phpGroups))
	err := each(len(groups)+len(phpGroups), func(i int) (err error) {
		if i < len(groups) {
			bad[i], err = a.haveProblems(groups[i])
		} else {
			known[i-len(groups)], err = a.advisories(phpGroups[i-len(groups)])
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	advisories := map[string][]advisory{}
	for _, k := range known {
		maps.Copy(advisories, k)
	}
	atOSV := slices.Concat(bad...)
	results := make([]Result, len(list))
	err = each(len(list), func(i int) error {
		p := list[i]
		if !atOSV[i] && len(advisories[p.Name]) == 0 {
			return nil
		}
		found, err := a.problems(p, atOSV[i], advisories)
		if err != nil {
			return err
		}
		results[i] = newResult(p, found, nil)

		// The suggested version can have other problems, which began later.
		var later []versionRange
		for range 5 {
			next := p
			next.Version = results[i].UpdateTo
			if next.Version == "" {
				break
			}
			found, err := a.problems(next, true, advisories)
			if err != nil {
				return err
			}
			before := len(later)
			for _, problem := range found {
				if problem.Fixed != "" {
					later = append(later, problem.ranges...)
				}
			}
			if len(later) == before {
				break
			}
			results[i] = newResult(p, results[i].Problems, later)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	results = slices.DeleteFunc(results, func(r Result) bool { return len(r.Problems) == 0 })
	slices.SortStableFunc(results, func(a, b Result) int {
		return cmp.Or(
			cmp.Compare(b.Problems[0].Severity, a.Problems[0].Severity),
			cmp.Compare(len(b.Problems), len(a.Problems)),
			cmp.Compare(a.Name, b.Name),
			compare(a.Version, b.Version),
		)
	})
	return results, nil
}

// each runs do for 0 to n-1, some of them at the same time, and returns the first error.
func each(n int, do func(i int) error) error {
	var wait sync.WaitGroup
	errs := make([]error, n)
	free := make(chan bool, atOnce)
	for i := range n {
		wait.Add(1)
		free <- true
		go func() {
			defer wait.Done()
			errs[i] = do(i)
			<-free
		}()
	}
	wait.Wait()
	return cmp.Or(errs...)
}

type asker struct {
	from   Sources
	client http.Client
}

// query is everything that OSV.dev gets to know about a package.
type query struct {
	Package struct {
		Name      string `json:"name"`
		Ecosystem string `json:"ecosystem"`
	} `json:"package"`
	Version string `json:"version"`
	Page    string `json:"page_token,omitempty"`
}

func queryFor(p Package) query {
	q := query{Version: p.Version}
	q.Package.Name, q.Package.Ecosystem = p.Name, p.Ecosystem
	return q
}

// haveProblems says for each package whether OSV.dev knows a problem.
func (a asker) haveProblems(list []Package) ([]bool, error) {
	var question struct {
		Queries []query `json:"queries"`
	}
	for _, p := range list {
		question.Queries = append(question.Queries, queryFor(p))
	}
	var answer struct {
		Results []struct {
			Vulns []struct{ ID string }
			Page  string `json:"next_page_token"`
		}
	}
	if err := a.askOSV("/v1/querybatch", question, &answer); err != nil {
		return nil, err
	}
	if len(answer.Results) != len(list) {
		return nil, errors.New("OSV.dev didn't answer for every package. Please try again")
	}
	bad := make([]bool, len(list))
	for i, r := range answer.Results {
		bad[i] = len(r.Vulns) > 0 || r.Page != ""
	}
	return bad, nil
}

// record is a problem as OSV.dev writes it: https://ossf.github.io/osv-schema/
type record struct {
	ID        string
	Summary   string
	Details   string
	Aliases   []string
	Withdrawn string
	Affected  []struct {
		Package struct{ Name, Ecosystem string }
		Ranges  []struct {
			Type   string
			Events []struct {
				Introduced, Fixed string
				Last              string `json:"last_affected"`
			}
		}
	}
	More struct {
		Severity any
	} `json:"database_specific"`

	// Only for the ones that aren't from OSV.dev
	link   string
	ranges []versionRange
}

func (a asker) records(p Package) ([]record, error) {
	var all []record
	q := queryFor(p)
	for range 100 { // pages. A real package has one.
		var answer struct {
			Vulns []record
			Page  string `json:"next_page_token"`
		}
		if err := a.askOSV("/v1/query", q, &answer); err != nil {
			return nil, err
		}
		all = append(all, answer.Vulns...)
		if answer.Page == "" {
			return all, nil
		}
		q.Page = answer.Page
	}
	return nil, errors.New("OSV.dev sent too many answers for " + p.Name)
}

func (a asker) askOSV(path string, question, answer any) error {
	body, err := json.Marshal(question)
	if err != nil {
		return err
	}
	return a.post("OSV.dev", a.from.OSV+path, "application/json", body, answer)
}

// post sends a question to one of the lists. If there is no answer, the packages count as
// not checked, never as fine.
func (a asker) post(name, address, kind string, question []byte, answer any) error {
	res, err := a.client.Post(address, kind, bytes.NewReader(question))
	if err != nil {
		return fmt.Errorf("can't reach %s, so the packages weren't checked. Check your internet connection", name)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered %q, so the packages weren't checked. Please try again later", name, res.Status)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxAnswer)).Decode(answer); err != nil {
		return unreadable(name)
	}
	return nil
}

func unreadable(name string) error {
	return fmt.Errorf("can't read the answer of %s, so the packages weren't checked. Please try again", name)
}

// problems returns what the lists know about one version of a package.
func (a asker) problems(p Package, atOSV bool, advisories map[string][]advisory) ([]Problem, error) {
	var records []record
	if atOSV {
		var err error
		if records, err = a.records(p); err != nil {
			return nil, err
		}
	}
	if p.Ecosystem == "Packagist" {
		for _, v := range advisories[p.Name] {
			if r, ok := v.record(p); ok {
				records = append(records, r)
			}
		}
	}
	return merge(p, records), nil
}

// newResult picks the update. later are the problems that only newer versions have.
func newResult(p Package, list []Problem, later []versionRange) Result {
	r := Result{Package: p, Problems: list}
	ranges := slices.Clone(later)
	for _, problem := range list {
		if problem.Fixed != "" {
			ranges = append(ranges, problem.ranges...)
		}
	}
	r.UpdateTo = fix(ranges, p.Version)
	allSay := true // which version is the last bad one
	for _, problem := range list {
		if problem.Fixed != "" || r.UpdateTo != "" && len(problem.ranges) > 0 && !affects(problem.ranges, r.UpdateTo) {
			continue
		}
		r.NoFix++
		i := slices.IndexFunc(problem.ranges, func(v versionRange) bool { return v.has(p.Version) && v.last != "" })
		if i < 0 {
			allSay = false
		} else if last := problem.ranges[i].last; r.Above == "" || compare(last, r.Above) > 0 {
			r.Above = last
		}
	}
	if !allSay {
		r.Above = ""
	}
	return r
}

// merge turns the records about a package into problems. Several lists have the same problem
// under different names, so those become one.
func merge(p Package, records []record) []Problem {
	var out []Problem
	// The records of GitHub come first, because they say how bad a problem is.
	slices.SortStableFunc(records, func(a, b record) int {
		return cmp.Compare(rank(a.ID), rank(b.ID))
	})
	for _, r := range records {
		if r.Withdrawn != "" {
			continue
		}
		names := append([]string{r.ID}, r.Aliases...)
		malicious := strings.HasPrefix(r.ID, "MAL-")
		var same []int // the problems with one of the names
		for i, o := range out {
			if slices.ContainsFunc(names, func(n string) bool { return n == o.ID || slices.Contains(o.Aliases, n) }) {
				same = append(same, i)
			}
		}
		switch {
		case len(same) == 0 || rank(r.ID) == 0: // two of GitHub are never the same, also if they name each other
			same = []int{len(out)}
			out = append(out, Problem{ID: r.ID, Title: title(r), Link: cmp.Or(r.link, "https://osv.dev/vulnerability/"+r.ID)})
		case len(same) > 1 && !malicious:
			continue // it is about several that are already here, and doesn't say whose fix it has
		}
		o := &out[same[0]]
		for _, n := range names {
			if n != o.ID && !slices.Contains(o.Aliases, n) {
				o.Aliases = append(o.Aliases, n)
			}
		}
		o.Severity = max(o.Severity, severity(r))
		if malicious {
			o.Malicious, o.Severity = true, Critical
		}
		if o.Fixed == "" {
			ranges := reaching(rangesFor(p, r), p.Version)
			fixed := fix(ranges, p.Version)
			// Lists can disagree. A version that one of them calls bad isn't a fix.
			bad := slices.ContainsFunc(o.ranges, func(v versionRange) bool { return v.last != "" && v.has(fixed) })
			if len(o.ranges) == 0 || fixed != "" && !bad {
				o.ranges, o.Fixed = ranges, fixed
			}
		}
	}
	slices.SortStableFunc(out, func(a, b Problem) int {
		if a.Malicious != b.Malicious {
			if a.Malicious {
				return -1
			}
			return 1
		}
		return cmp.Compare(b.Severity, a.Severity)
	})
	return out
}

// reaching repairs ranges that begin after a version, although the record names that version
// too. It lets the next range begin there.
func reaching(ranges []versionRange, version string) []versionRange {
	if affects(ranges, version) {
		return ranges
	}
	next := -1
	for i, r := range ranges {
		end := cmp.Or(r.fixed, r.last)
		if end != "" && compare(end, version) > 0 && (next < 0 || compare(end, cmp.Or(ranges[next].fixed, ranges[next].last)) < 0) {
			next = i
		}
	}
	if next >= 0 {
		ranges[next].introduced, ranges[next].after = version, false
	}
	return ranges
}

func rank(id string) int {
	if strings.HasPrefix(id, "GHSA-") {
		return 0
	}
	return 1
}

func title(r record) string {
	text := strings.TrimSpace(r.Summary)
	if text == "" {
		text, _, _ = strings.Cut(strings.TrimSpace(r.Details), "\n")
	}
	if text == "" {
		return r.ID
	}
	if letters := []rune(text); len(letters) > maxTitle { // some have only a long text
		text = strings.TrimSpace(string(letters[:maxTitle])) + "…"
	}
	return text
}

func severity(r record) Severity {
	text, _ := r.More.Severity.(string)
	switch strings.ToUpper(text) {
	case "CRITICAL":
		return Critical
	case "HIGH":
		return High
	case "MODERATE", "MEDIUM":
		return Medium
	case "LOW":
		return Low
	}
	return Unknown
}

func rangesFor(p Package, r record) []versionRange {
	out := r.ranges
	for _, a := range r.Affected {
		if a.Package.Ecosystem != p.Ecosystem || normalName(p.Ecosystem, a.Package.Name) != p.Name {
			continue
		}
		for _, g := range a.Ranges {
			if g.Type == "GIT" { // commits, not versions
				continue
			}
			for _, e := range g.Events {
				if e.Introduced != "" {
					out = append(out, versionRange{introduced: e.Introduced})
				} else if len(out) > 0 {
					out[len(out)-1].fixed, out[len(out)-1].last = e.Fixed, e.Last
				}
			}
		}
	}
	return out
}
