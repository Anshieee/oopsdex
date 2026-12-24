// Package check looks for possible security problems in a project's code.
package check

import (
	"bytes"
	"regexp"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/project"
)

// Languages names what the checks can read, like "Go, JavaScript and PHP". It goes by their
// folders, so a check for a new language is enough to add it.
func Languages(checks []handbook.Check) string {
	var names []string
	add := func(name string) {
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	for i := range checks {
		if checks[i].IsSecret() {
			continue // they are for every language
		}
		add(handbook.FolderName(strings.Split(checks[i].ID, "/")[1])) // after "security/"
		if checks[i].Reads("app.ts") {
			add("TypeScript") // it has no folder, because the checks for JavaScript read it too
		}
	}
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	last := len(names) - 1
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

// Finding is one possible problem, with every place where it was found.
type Finding struct {
	Check  *handbook.Check
	Places []Place
}

// Place is a line of code.
type Place struct {
	File string // relative to the project, with "/"
	Line int
	Text string // shortened, and without passwords and keys
}

// Report is the result of checking a project.
type Report struct {
	project.Code           // Files has only the code, not the Others
	Others       int       // files that were only read to look for passwords and keys
	Findings     []Finding // in the order of the handbook
}

// Project checks all code in a folder.
func Project(root string, checks []handbook.Check) (Report, error) {
	places := make([][]Place, len(checks))
	var use []int // the checks that are about the current file
	var isCode bool
	reads := func(name string) bool {
		use, isCode = use[:0], false
		for i := range checks {
			if checks[i].Reads(name) {
				use = append(use, i)
				isCode = isCode || !checks[i].IsSecret()
			}
		}
		return len(use) > 0
	}
	var report Report
	last := ""
	ignored := project.NewIgnored(root)
	code, err := project.ReadCode(root, reads, func(line project.Line) {
		if line.File != last {
			last = line.File
			if isCode {
				report.Files++
			} else {
				report.Others++
			}
		}
		for _, i := range use {
			secret := checks[i].IsSecret()
			if line.Comment && !secret || !checks[i].Finds(line.Text) || secret && ignored.Has(line.File) {
				continue
			}
			text := logs.Excerpt([]byte(hideSecrets(string(bytes.TrimSpace(line.Text)), checks)))
			places[i] = append(places[i], Place{File: line.File, Line: line.Number, Text: text})
		}
	})
	if err != nil {
		return Report{}, err
	}

	report.Unread = code.Unread
	for i := range checks {
		if len(places[i]) > 0 {
			report.Findings = append(report.Findings, Finding{Check: &checks[i], Places: places[i]})
		}
	}
	return report, nil
}

// Only leaves out every place that keep doesn't want.
func (r *Report) Only(keep func(file string, line int) bool) {
	var findings []Finding
	for _, f := range r.Findings {
		var places []Place
		for _, p := range f.Places {
			if keep(p.File, p.Line) {
				places = append(places, p)
			}
		}
		if len(places) > 0 {
			findings = append(findings, Finding{Check: f.Check, Places: places})
		}
	}
	r.Findings = findings
}

// named is a text in quotes that belongs to a name like "secretAccessKey". It leaves out a
// text with [ ], because the handbook has already hidden what is in there.
var named = regexp.MustCompile(`(?i)((?:secret|passw|token|key)\w*["']?\]?\s*(?:=>|:=|[:=])\s*["'])[^"'\[\]]{4,}(["'])`)

// hideSecrets makes a line safe to show, whichever check has found it.
func hideSecrets(line string, checks []handbook.Check) string {
	safe := line
	for i := range checks {
		if checks[i].IsSecret() && checks[i].Finds([]byte(line)) {
			safe = checks[i].Hide(safe)
		}
	}
	if safe == line {
		return line
	}
	// A second secret is often on the same line, like the ID and the key of AWS.
	return named.ReplaceAllString(safe, "${1}"+handbook.Hidden+"${2}")
}
