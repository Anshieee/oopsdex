// Package check looks for possible security problems in a project's code.
package check

import (
	"bytes"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/project"
)

// Languages is what the handbook has checks for.
const Languages = "PHP, JavaScript, TypeScript, Python, Go and Rust"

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
