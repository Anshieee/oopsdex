// Package explain finds the errors in a log that the handbook knows.
package explain

import (
	"bytes"
	"io"
	"sort"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
)

const (
	MaxExcerpt = 160 // characters of the user's log shown per error
	maxUnknown = 3   // unexplained error lines shown when nothing matched
)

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
}

// Unknown is a line that looks like an error but isn't in the handbook.
type Unknown struct {
	Text string
	Line int
}

// Log looks for every handbook entry in a log.
func Log(r io.Reader, entries []handbook.Entry) (Report, error) {
	found := map[*handbook.Entry]*Finding{}
	var unknown []Unknown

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
				found[e] = &Finding{Entry: e, Text: excerpt(line[start:]), FirstLine: number, LastLine: number, Count: 1}
				continue
			}
			f.LastLine = number
			f.Count++
		}
		if !known && len(found) == 0 && len(unknown) < maxUnknown && looksLikeError(line) {
			text := excerpt(bytes.TrimSpace(line))
			for _, u := range unknown {
				if u.Text == text {
					return
				}
			}
			unknown = append(unknown, Unknown{Text: text, Line: number})
		}
	})
	if err != nil {
		return Report{}, err
	}

	if len(found) == 0 {
		return Report{Unknown: unknown}, nil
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
	return report, nil
}

var errorWords = [][]byte{
	[]byte("error"), []byte("Error"), []byte("ERR"), []byte("xception"),
	[]byte("fatal"), []byte("Fatal"), []byte("FATAL"), []byte("panic:"),
}

func looksLikeError(line []byte) bool {
	for _, w := range errorWords {
		if bytes.Contains(line, w) {
			return true
		}
	}
	return false
}

func excerpt(b []byte) string {
	count := 0
	for i := range string(b) {
		if count == MaxExcerpt {
			return string(b[:i]) + "…"
		}
		count++
	}
	return string(b)
}
