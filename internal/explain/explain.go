// Package explain finds the errors in a log that the handbook knows.
package explain

import (
	"bytes"
	"io"
	"regexp"
	"sort"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
)

// maxUnknown is how many unexplained error lines are shown when nothing matched.
const maxUnknown = 3

// Finding is one known error in a log. The same error usually repeats many
// times, so repeats are counted instead of listed.
type Finding struct {
	Entry     *handbook.Entry
	Text      string // the error as it appears in the log, shortened
	FirstLine int
	LastLine  int
	Count     int // lines that contain the error
}

// Report is the result of reading one log.
type Report struct {
	Findings []Finding // in the order they first appear
	Unknown  []Unknown // only filled when there are no findings

	// Similar are entries with the same words, the best first. This is a guess, so never
	// show it as the answer. Only filled when there are no findings.
	Similar []*handbook.Entry
}

// Unknown is a line that looks like an error but isn't in the handbook.
type Unknown struct {
	Text string
	Line int
}

// Log looks for every handbook entry in a log.
func Log(r io.Reader, entries []handbook.Entry) (Report, error) {
	report, lines, err := read(r, entries)
	if err == nil && len(report.Findings) == 0 {
		report.Similar = similar(lines, entries)
	}
	return report, err
}

// read also returns the text of the unknown lines, which is longer than what is shown.
func read(r io.Reader, entries []handbook.Entry) (Report, []string, error) {
	found := map[*handbook.Entry]*Finding{}
	var unknown []Unknown
	var lines []string

	err := logs.EachLine(r, func(number int, line []byte) {
		known := false
		for i := range entries {
			e := &entries[i]
			f := found[e]
			if f != nil && f.LastLine == number {
				known = true // another piece of a very long line
				continue
			}
			start := e.Find(line)
			if start < 0 {
				continue
			}
			known = true
			if f == nil {
				found[e] = &Finding{Entry: e, Text: logs.Excerpt(line[start:]), FirstLine: number, LastLine: number, Count: 1}
				continue
			}
			f.LastLine = number
			f.Count++
		}
		if !known && len(found) == 0 && len(unknown) < maxUnknown && looksLikeError(line) {
			line = bytes.TrimSpace(line)
			text := logs.Excerpt(line)
			for _, u := range unknown {
				if u.Text == text {
					return
				}
			}
			unknown = append(unknown, Unknown{Text: text, Line: number})
			lines = append(lines, string(line[:min(len(line), maxLine)]))
		}
	})
	if err != nil {
		return Report{}, nil, err
	}

	if len(found) == 0 {
		return Report{Unknown: unknown}, lines, nil
	}
	report := Report{}
	for _, f := range found {
		report.Findings = append(report.Findings, *f)
	}
	sort.Slice(report.Findings, func(i, j int) bool {
		a, b := report.Findings[i], report.Findings[j]
		if a.FirstLine != b.FirstLine {
			return a.FirstLine < b.FirstLine
		}
		return a.Entry.ID < b.Entry.ID
	})
	return report, nil, nil
}

var errorWords = [][]byte{
	[]byte("error"), []byte("Error"), []byte("ERR"), []byte("xception"),
	[]byte("fatal"), []byte("Fatal"), []byte("FATAL"), []byte("panic:"),
	[]byte("SQLSTATE"),
}

// missingClass is PHP's message without the word "Error" in front of it. Only "not
// found" would be too much: healthy logs say that too.
var missingClass = regexp.MustCompile(`Class \S+ not found`)

// looksLikeError has a copy for the Discord bot and the website in bot/search.js.
func looksLikeError(line []byte) bool {
	for _, w := range errorWords {
		if bytes.Contains(line, w) {
			return true
		}
	}
	return missingClass.Match(line)
}
