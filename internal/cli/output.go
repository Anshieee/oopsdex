package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

func printReports(w io.Writer, sources []source) {
	for i, s := range sources {
		if len(sources) > 1 {
			if i > 0 {
				fmt.Fprintln(w)
			}
			fmt.Fprintf(w, "=== %s ===\n\n", s.name)
		}
		printReport(w, s.report)
	}
}

func printReport(w io.Writer, r explain.Report) {
	for i, f := range r.Findings {
		if i > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintf(w, "❌ %s\n", f.Entry.Title)
		fmt.Fprintf(w, "   %s\n", f.Text)
		fmt.Fprintf(w, "   (%s)\n\n", where(f))
		printBody(w, f.Entry)
	}
	if len(r.Findings) > 0 {
		return
	}

	switch {
	case len(r.Unknown)+len(r.Similar) == 0:
		fmt.Fprintln(w, "No errors found.")
		return
	case len(r.Unknown) == 0:
		fmt.Fprintln(w, "No known error found.")
	case len(r.Similar) > 0:
		fmt.Fprintln(w, "No known error found. These lines look like errors:")
	default:
		fmt.Fprintln(w, "No known error found. These lines look like errors, but they aren't in the handbook yet:")
	}
	fmt.Fprintln(w)
	for _, u := range r.Unknown {
		fmt.Fprintf(w, "   line %s: %s\n", thousands(u.Line), u.Text)
	}
	if len(r.Similar) > 0 {
		if len(r.Unknown) > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintln(w, "This looks similar, but it can be something else:")
		for _, e := range r.Similar {
			fmt.Fprintf(w, "\n   %s\n   oopsdex show %s\n", e.Title, e.ID)
		}
	}
	fmt.Fprintf(w, "\nSolved a new one? Help the next developer by adding it: %s\n", handbook.NewEntryURL)
	fmt.Fprintln(w, "(Remove passwords, keys and personal data before you share an error.)")
}

func where(f explain.Finding) string {
	if f.Count == 1 {
		return "line " + thousands(f.FirstLine)
	}
	return fmt.Sprintf("line %s, seen on %s lines, last on line %s",
		thousands(f.FirstLine), thousands(f.Count), thousands(f.LastLine))
}

func printEntry(w io.Writer, e *handbook.Entry) {
	fmt.Fprintf(w, "%s\n(%s)\n\n", e.Title, e.ID)
	fmt.Fprintf(w, "   Example: %s\n\n", e.Examples[0])
	printBody(w, e)
}

func printBody(w io.Writer, e *handbook.Entry) {
	printSections(w, "Cause", e.Cause, e.Fix, e.Links)
}

func printSections(w io.Writer, name, text, fix string, links []string) {
	fmt.Fprintf(w, "   %s:\n", name)
	printIndented(w, text)
	fmt.Fprintln(w, "\n   Fix:")
	printIndented(w, fix)
	if len(links) > 0 {
		fmt.Fprintln(w, "\n   More:")
		printIndented(w, strings.Join(links, "\n"))
	}
}

// printIndented prints Markdown as it is, minus the ``` lines, which only
// matter on GitHub.
func printIndented(w io.Writer, text string) {
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			continue
		}
		if line == "" {
			fmt.Fprintln(w)
			continue
		}
		fmt.Fprintf(w, "     %s\n", line)
	}
}

// jsonFinding is the --json format. Other tools depend on it: add fields
// freely, but don't rename or remove any.
type jsonFinding struct {
	File      string   `json:"file,omitempty"`
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Text      string   `json:"text"`
	FirstLine int      `json:"first_line"`
	LastLine  int      `json:"last_line"`
	Count     int      `json:"count"`
	Cause     string   `json:"cause"`
	Fix       string   `json:"fix"`
	Links     []string `json:"links,omitempty"`
}

func printJSON(w io.Writer, sources []source) error {
	list := []jsonFinding{} // so that nothing found prints [], not null
	for _, s := range sources {
		for _, f := range s.report.Findings {
			list = append(list, jsonFinding{
				File: s.name, ID: f.Entry.ID, Title: f.Entry.Title, Text: f.Text,
				FirstLine: f.FirstLine, LastLine: f.LastLine, Count: f.Count,
				Cause: f.Entry.Cause, Fix: f.Entry.Fix, Links: f.Entry.Links,
			})
		}
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(list)
}

func thousands(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return thousands(n) + " " + word + "s"
}
