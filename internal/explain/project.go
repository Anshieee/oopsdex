package explain

import (
	"bytes"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/project"
)

// MaxLogs is how many logs of a project are read, the newest first. Some apps
// start a new file every day and never delete one.
const MaxLogs = 30

// MaxTail is how much of one log is read. New errors are at the end of a log,
// so only the start of a huge file is left out.
const MaxTail = 20 << 20

// ProjectLog is one log file of a project and what was found in it.
type ProjectLog struct {
	File     string // relative to the project, with "/"
	Modified time.Time
	// Cut says that only the end of the file was read. Line numbers in the
	// report then count from there, so they mean nothing to the user.
	Cut    bool
	Report Report
}

// ProjectReport is the result of reading all logs of a project.
type ProjectReport struct {
	Logs   []ProjectLog // newest first
	Older  int          // logs that weren't read, because there were too many
	Unread []string     // logs that couldn't be read
}

// IsProjectLog reports whether a file is a log that Project reads. The name is
// relative to the project and uses "/". A file that ends with ".log" counts in
// the project folder itself and inside folders called log or logs. In other
// places it is more often something else, like an example.
func IsProjectLog(name string) bool {
	name = strings.ToLower(name)
	switch path.Base(name) {
	case "npm-debug.log", "yarn-error.log":
		return true
	}
	if path.Ext(name) != ".log" {
		return false
	}
	dir := "/" + path.Dir(name) + "/"
	return dir == "/./" || strings.Contains(dir, "/log/") || strings.Contains(dir, "/logs/")
}

// Project finds the log files in a folder and looks for known errors in them.
// Installed packages, build results and tests are left out.
func Project(root string, entries []handbook.Entry) (ProjectReport, error) {
	var report ProjectReport
	err := filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		name, _ := filepath.Rel(root, file)
		name = filepath.ToSlash(name)
		if err != nil {
			if file == root {
				return err // the folder itself is missing or unreadable
			}
			return nil // check reports folders that can't be read
		}
		if d.IsDir() {
			if file != root && (project.SkipDir(d.Name()) || project.IsTestDir(d.Name())) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !IsProjectLog(name) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil // deleted a moment ago
		}
		report.Logs = append(report.Logs, ProjectLog{File: name, Modified: info.ModTime()})
		return nil
	})
	if err != nil {
		return ProjectReport{}, err
	}

	sort.SliceStable(report.Logs, func(i, j int) bool {
		return report.Logs[i].Modified.After(report.Logs[j].Modified)
	})
	found := report.Logs
	if len(found) > MaxLogs {
		report.Older = len(found) - MaxLogs
		found = found[:MaxLogs]
	}
	report.Logs = nil
	for _, l := range found {
		l.Report, l.Cut, err = readTail(filepath.Join(root, filepath.FromSlash(l.File)), entries)
		if err != nil {
			report.Unread = append(report.Unread, l.File)
			continue
		}
		report.Logs = append(report.Logs, l)
	}
	return report, nil
}

// readTail explains the last MaxTail bytes of a log.
func readTail(file string, entries []handbook.Entry) (report Report, cut bool, err error) {
	f, err := os.Open(file)
	if err != nil {
		return Report{}, false, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return Report{}, false, err
	}

	// The size is fixed here, so an app that keeps writing can't keep us reading.
	size := info.Size()
	if size <= MaxTail {
		report, err = Log(io.LimitReader(f, size), entries)
		return report, false, err
	}
	// Two marker bytes at the start say that a file is UTF-16. They are put
	// back, or the rest couldn't be read.
	mark := make([]byte, 2)
	if _, err := f.ReadAt(mark, 0); err != nil {
		return Report{}, false, err
	}
	if !bytes.Equal(mark, []byte{0xFF, 0xFE}) && !bytes.Equal(mark, []byte{0xFE, 0xFF}) {
		mark = nil
	}
	start := (size - MaxTail) &^ 1 // even, so no UTF-16 character is cut in half
	tail := io.NewSectionReader(f, start, size-start)
	report, err = Log(io.MultiReader(bytes.NewReader(mark), tail), entries)
	return report, true, err
}
