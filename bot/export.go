// Export prints the handbook as JSON for Oopsie, our Discord bot. Run it from the
// main folder: go run ./bot > bot/handbook.json
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

type entry struct {
	ID    string   `json:"id"` // the file in handbook/, without .md
	Title string   `json:"title"`
	Match []string `json:"match"`
	Links []string `json:"links,omitempty"`
	Why   string   `json:"why"` // the cause or the risk
	Fix   string   `json:"fix"`

	// Only for security checks.
	Except []string `json:"except,omitempty"`

	// Lines that must be found and lines that must not, for the tests.
	Found   []string `json:"found"`
	Ignored []string `json:"ignored,omitempty"`
}

func main() {
	if err := export(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func export() error {
	files := os.DirFS(".")
	errs, err := handbook.LoadErrors(files)
	if err != nil {
		return err
	}
	checks, err := handbook.LoadChecks(files)
	if err != nil {
		return err
	}
	var out struct {
		Errors []entry `json:"errors"`
		Checks []entry `json:"checks"`

		// What the program finds for the searches in internal/explain/testdata, for the tests.
		Similar map[string][]string `json:"similar"`
	}
	for _, e := range errs {
		out.Errors = append(out.Errors, entry{ID: "errors/" + e.ID, Title: e.Title, Match: texts(e.Patterns),
			Links: e.Links, Why: e.Cause, Fix: e.Fix, Found: e.Examples})
	}
	for _, c := range checks {
		out.Checks = append(out.Checks, entry{ID: c.ID, Title: c.Title, Match: texts(c.Patterns),
			Links: c.Links, Why: c.Risk, Fix: c.Fix, Except: texts(c.Except), Found: c.Unsafe, Ignored: c.Safe})
	}
	if out.Similar, err = similar(errs); err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	return enc.Encode(out)
}

func similar(errs []handbook.Entry) (map[string][]string, error) {
	data, err := os.ReadFile("internal/explain/testdata/searches.json")
	if err != nil {
		return nil, err
	}
	var searches struct {
		Find    []struct{ Search string }
		Unknown []string
	}
	if err := json.Unmarshal(data, &searches); err != nil {
		return nil, err
	}
	all := searches.Unknown
	for _, s := range searches.Find {
		all = append(all, s.Search)
	}
	out := map[string][]string{}
	for _, search := range all {
		report, err := explain.Text(search, errs)
		if err != nil {
			return nil, err
		}
		out[search] = []string{}
		for _, e := range report.Similar {
			out[search] = append(out[search], "errors/"+e.ID)
		}
	}
	return out, nil
}

func texts[T fmt.Stringer](list []T) []string {
	var out []string
	for _, v := range list {
		out = append(out, v.String())
	}
	return out
}
