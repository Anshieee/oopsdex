package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/packages"
)

// What is printed at most. Old projects have hundreds of problems, and --json has all.
const (
	maxPackages = 20
	maxProblems = 3
	maxTitle    = 75 // letters, so that it fits on one line
)

// printPackageList says what was found in the project, and what is sent.
func printPackageList(w io.Writer, l packages.List) {
	fmt.Fprintf(w, "Found %s of packages: %s\n", plural(len(l.Files), "list"), someFiles(l.Files))
	fmt.Fprintln(w, "Lists in folders for tests are left out.")
	if n := len(l.Packages); n > 0 {
		who, gets := "OSV.dev", "It gets"
		if slices.ContainsFunc(l.Packages, func(p packages.Package) bool { return p.Ecosystem == "Packagist" }) {
			who, gets = "OSV.dev and Packagist", "They get"
		}
		fmt.Fprintf(w, "Asking %s about %s. %s the names and versions, and nothing else.\n", who, plural(n, "package"), gets)
	}
	if l.Elsewhere > 0 {
		fmt.Fprintf(w, "Left out, and not sent: %s from another place, like a private registry.\n", plural(l.Elsewhere, "package"))
	}
	if l.Unclear > 0 {
		fmt.Fprintf(w, "Left out: %s without an exact version.\n", plural(l.Unclear, "package"))
	}
	if len(l.Direct) > 0 {
		fmt.Fprintf(w, "Not in %s: the packages that your packages need.\n", someFiles(l.Direct))
		fmt.Fprintln(w, "To check them too, run this next to it first: go mod tidy -go=1.17")
	}
	fmt.Fprintln(w)
}

// someFiles names up to three files.
func someFiles(files []string) string {
	text := printable(strings.Join(files[:min(3, len(files))], ", "))
	if more := len(files) - 3; more > 0 {
		text += fmt.Sprintf(" and %d more", more)
	}
	return text
}

func printPackages(w io.Writer, l packages.List, results []packages.Result) {
	problems := 0
	for i, r := range results {
		problems += len(r.Problems)
		if i < maxPackages {
			printPackage(w, r)
		}
	}
	if more := len(results) - maxPackages; more > 0 {
		fmt.Fprintf(w, "… and %s (--json shows all)\n\n", plural(more, "more package"))
	}
	if len(results) == 0 {
		fmt.Fprintf(w, "No known security problems in %s. That doesn't prove they are secure:\n", plural(len(l.Packages), "package"))
		fmt.Fprintln(w, "the lists only have the problems that somebody found and reported.")
		return
	}
	fmt.Fprintf(w, "%s in %d of %s. Your app may not use the part\n",
		plural(problems, "known security problem"), len(results), plural(len(l.Packages), "package"))
	fmt.Fprintln(w, "with the problem, so begin with the critical and high ones. Run your tests after an")
	fmt.Fprintln(w, "update. If a version stays the same, your project asks for exactly that one, or another")
	fmt.Fprintln(w, "package needs it: change that first.")
}

func printPackage(w io.Writer, r packages.Result) {
	fmt.Fprintf(w, "⚠️  %s %s: %s\n", printable(r.Name), printable(r.Version), plural(len(r.Problems), "known security problem"))
	fmt.Fprintf(w, "   %s\n\n", someFiles(r.Files))
	for i, p := range r.Problems {
		if i == maxProblems {
			fmt.Fprintf(w, "     … and %d more (--json shows all)\n", len(r.Problems)-i)
			break
		}
		fmt.Fprintf(w, "     %-8s  %s\n               %s\n", p.Severity, shorten(printable(p.Title), maxTitle), printable(p.Link))
	}
	fmt.Fprintf(w, "\n   Fix:\n")
	fix := r.Fix()
	for _, line := range slices.Concat(strings.Split(fix.Todo, "\n"), fix.Updates, []string{fix.Else}) {
		if line != "" {
			fmt.Fprintf(w, "     %s\n", printable(line))
		}
	}
	fmt.Fprintln(w)
}

// shorten cuts a text between two words.
func shorten(text string, most int) string {
	letters := []rune(text)
	if len(letters) <= most {
		return text
	}
	text = string(letters[:most])
	if i := strings.LastIndexByte(text, ' '); i > 0 {
		text = text[:i]
	}
	return strings.TrimRight(text, " ,:;-(") + " …"
}

// jsonPackageProblem is the --json format of packages. Other tools depend on it: add
// fields freely, but don't rename or remove any.
type jsonPackageProblem struct {
	Package   string   `json:"package"`
	Version   string   `json:"version"`
	Ecosystem string   `json:"ecosystem"`
	Files     []string `json:"files"`
	ID        string   `json:"id"`
	Aliases   []string `json:"aliases,omitempty"`
	Title     string   `json:"title"`
	Severity  string   `json:"severity"`
	Malicious bool     `json:"malicious,omitempty"`
	FixedIn   string   `json:"fixed_in,omitempty"`   // without this problem
	UpdateTo  string   `json:"update_to,omitempty"`  // without all problems of the package that have a fix
	NewerThan string   `json:"newer_than,omitempty"` // instead of update_to, if only the last bad version is known
	Link      string   `json:"link"`
}

func printPackagesJSON(w io.Writer, results []packages.Result) error {
	list := []jsonPackageProblem{} // so that nothing found prints [], not null
	for _, r := range results {
		if r.Above != "" {
			r.UpdateTo = ""
		}
		for _, p := range r.Problems {
			list = append(list, jsonPackageProblem{
				Package: r.Name, Version: r.Version, Ecosystem: r.Ecosystem, Files: r.Files,
				ID: p.ID, Aliases: p.Aliases, Title: p.Title, Severity: p.Severity.String(),
				Malicious: p.Malicious, FixedIn: p.Fixed, UpdateTo: r.UpdateTo, NewerThan: r.Above, Link: p.Link,
			})
		}
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(list)
}
