// Package check looks for possible security problems in a project's code.
package check

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/project"
)

// Languages is what the handbook has checks for.
const Languages = "PHP, JavaScript, TypeScript, Python, Go and Rust"

// maxFile is the largest file that is read. Code written by people is smaller;
// bigger files are generated.
const maxFile = 1 << 20

// ignoreMark in a comment, on the same line or the line above, says that
// somebody looked at the code and it is fine.
var ignoreMark = []byte("oopsdex:ignore")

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
	Findings []Finding // in the order of the handbook
	Files    int       // files that were read
	Unread   []string  // files that should have been read but couldn't be
}

// Project reads all code in a folder. Installed packages, build results and
// tests are left out.
func Project(root string, checks []handbook.Check) (Report, error) {
	var report Report
	places := make([][]Place, len(checks))

	err := filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		name, _ := filepath.Rel(root, file)
		name = filepath.ToSlash(name)
		if err != nil {
			if file == root {
				return err // the folder itself is missing or unreadable
			}
			report.Unread = append(report.Unread, name)
			return nil
		}
		if d.IsDir() {
			if file != root && (project.SkipDir(d.Name()) || project.IsTestDir(d.Name())) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || project.IsTestFile(d.Name()) || project.IsGenerated(name) {
			return nil
		}
		var use []int // the checks that are about this file
		for i := range checks {
			if checks[i].Reads(name) {
				use = append(use, i)
			}
		}
		if len(use) == 0 {
			return nil
		}
		if info, err := d.Info(); err == nil && info.Size() > maxFile {
			return nil
		}
		f, err := os.Open(file)
		if err != nil {
			report.Unread = append(report.Unread, name)
			return nil
		}
		defer f.Close()

		report.Files++
		ignoreNext := false
		err = logs.EachLine(f, func(number int, line []byte) {
			ignore := ignoreNext
			ignoreNext = bytes.Contains(line, ignoreMark)
			if ignore || ignoreNext || isComment(line) {
				return
			}
			for _, i := range use {
				if checks[i].Finds(line) {
					places[i] = append(places[i], Place{File: name, Line: number, Text: logs.Excerpt(bytes.TrimSpace(line))})
				}
			}
		})
		if err != nil {
			report.Unread = append(report.Unread, name)
		}
		return nil
	})
	if err != nil {
		return Report{}, err
	}

	for i := range checks {
		if len(places[i]) > 0 {
			report.Findings = append(report.Findings, Finding{Check: &checks[i], Places: places[i]})
		}
	}
	return report, nil
}

var commentStarts = [][]byte{
	[]byte("//"), []byte("/*"), []byte("* "), []byte("# "), []byte("<!--"), []byte("{{--"), []byte("{/*"),
}

// isComment reports whether the whole line is a comment, so that code which is
// switched off isn't reported.
func isComment(line []byte) bool {
	line = bytes.TrimSpace(line)
	for _, start := range commentStarts {
		if bytes.HasPrefix(line, start) {
			return true
		}
	}
	return false
}
