package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

// maxPlaces is how many places are printed for one problem. --json has all.
const maxPlaces = 5

// printCheck prints the report. since is the branch if it has only new and changed lines.
func printCheck(w io.Writer, r check.Report, frameworks []string, since string) {
	if len(frameworks) > 0 {
		fmt.Fprintln(w, "Found:", strings.Join(frameworks, ", "))
	}
	fmt.Fprintf(w, "Read %s. Tests and installed packages are left out.\n", plural(r.Files, "code file"))
	if r.Others > 0 {
		fmt.Fprintf(w, "Looked for passwords and keys in %s too.\n", plural(r.Others, "other file"))
	}
	if since != "" {
		fmt.Fprintf(w, "Only lines that are new or changed since %s are shown.\n", printable(since))
	}
	fmt.Fprintln(w)

	places := 0
	for _, f := range r.Findings {
		places += len(f.Places)
		fmt.Fprintf(w, "⚠️  Possible problem: %s\n", f.Check.Title)
		for i, p := range f.Places {
			if i == maxPlaces {
				fmt.Fprintf(w, "   … and %s (--json shows all)\n", plural(len(f.Places)-i, "more place"))
				break
			}
			fmt.Fprintf(w, "   %s:%d\n     %s\n", printable(p.File), p.Line, p.Text)
		}
		fmt.Fprintln(w)
		printSections(w, "Risk", f.Check.Risk, f.Check.Fix, f.Check.Links)
		fmt.Fprintln(w)
	}

	if len(r.Unread) > 0 {
		fmt.Fprintf(w, "Couldn't read %s, for example %s.\n\n", plural(len(r.Unread), "file or folder"), printable(r.Unread[0]))
	}
	if len(r.Findings) == 0 && since != "" {
		fmt.Fprintln(w, "No known problems found on these lines. That doesn't prove they are secure: Oopsdex")
		fmt.Fprintln(w, "only finds the patterns in its handbook.")
		return
	}
	if len(r.Findings) == 0 {
		fmt.Fprintln(w, "No known problems found. That doesn't prove the project is secure: Oopsdex only")
		fmt.Fprintln(w, "finds the patterns in its handbook.")
		return
	}
	fmt.Fprintf(w, "%s in %s. Look at each one: Oopsdex reads single lines and\n",
		plural(len(r.Findings), "possible problem"), plural(places, "place"))
	fmt.Fprintln(w, "can't know where a value comes from. If one is fine, add this comment to its line:")
	fmt.Fprintln(w, "oopsdex:ignore and the reason.")
}

func printCheckEntry(w io.Writer, c *handbook.Check) {
	fmt.Fprintf(w, "%s\n(%s)\n\n", c.Title, c.ID)
	fmt.Fprintf(w, "   Unsafe: %s\n   Safe:   %s\n\n", c.Unsafe[0], c.Safe[0])
	printSections(w, "Risk", c.Risk, c.Fix, c.Links)
}

// printable removes control characters from a file name, which could otherwise
// change what the terminal shows.
func printable(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '?'
		}
		return r
	}, name)
}

// jsonProblem is the --json format of check. Other tools depend on it: add
// fields freely, but don't rename or remove any.
type jsonProblem struct {
	File  string   `json:"file"`
	Line  int      `json:"line"`
	Text  string   `json:"text"`
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Risk  string   `json:"risk"`
	Fix   string   `json:"fix"`
	Links []string `json:"links,omitempty"`
}

func printCheckJSON(w io.Writer, r check.Report) error {
	list := []jsonProblem{} // so that nothing found prints [], not null
	for _, f := range r.Findings {
		for _, p := range f.Places {
			list = append(list, jsonProblem{
				File: p.File, Line: p.Line, Text: p.Text, ID: f.Check.ID,
				Title: f.Check.Title, Risk: f.Check.Risk, Fix: f.Check.Fix, Links: f.Check.Links,
			})
		}
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(list)
}
