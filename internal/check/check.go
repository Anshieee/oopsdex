// Package check looks for possible security problems in a project's code.
package check

import (
	"bytes"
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
	Text string // shortened
}

// Report is the result of checking a project.
type Report struct {
	project.Code
	Findings []Finding // in the order of the handbook
}

// Project checks all code in a folder.
func Project(root string, checks []handbook.Check) (Report, error) {
	places := make([][]Place, len(checks))
	var use []int // the checks that are about the current file
	reads := func(name string) bool {
		use = use[:0]
		for i := range checks {
			if checks[i].Reads(name) {
				use = append(use, i)
			}
		}
		return len(use) > 0
	}
	code, err := project.ReadCode(root, reads, func(name string, number int, line []byte) {
		for _, i := range use {
			if checks[i].Finds(line) {
				places[i] = append(places[i], Place{File: name, Line: number, Text: logs.Excerpt(bytes.TrimSpace(line))})
			}
		}
	})
	if err != nil {
		return Report{}, err
	}

	report := Report{Code: code}
	for i := range checks {
		if len(places[i]) > 0 {
			report.Findings = append(report.Findings, Finding{Check: &checks[i], Places: places[i]})
		}
	}
	return report, nil
}
