package project

import (
	"bytes"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/ultradevx/oopsdex/internal/logs"
)

// maxFile is the largest file that is read. Code written by people is smaller;
// bigger files are generated.
const maxFile = 1 << 20

// ignoreMark in a comment, on the same line or the line above, says that
// somebody looked at the code and it is fine.
var ignoreMark = []byte("oopsdex:ignore")

// Code says what ReadCode has read.
type Code struct {
	Files  int      // files that were read
	Unread []string // files that should have been read but couldn't be
}

// Line is one line of a project's code.
type Line struct {
	File    string // relative to the project, with "/"
	Number  int
	Text    []byte // only valid during the call
	Comment bool   // the whole line is a comment
}

// ReadCode calls line for each line of a project's own code. Installed packages,
// build results, tests, files that aren't text, and ignored lines are left out. First, it
// asks reads about each file. Names are relative to the project and use "/".
func ReadCode(root string, reads func(name string) bool, line func(Line)) (Code, error) {
	var code Code
	err := filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		name, _ := filepath.Rel(root, file)
		name = filepath.ToSlash(name)
		if err != nil {
			if file == root {
				return err // the folder itself is missing or unreadable
			}
			code.Unread = append(code.Unread, name)
			return nil
		}
		if d.IsDir() {
			if file != root && (SkipDir(d.Name()) || IsTestDir(d.Name())) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || IsTestFile(d.Name()) || IsGenerated(name) || !reads(name) {
			return nil
		}
		if info, err := d.Info(); err == nil && info.Size() > maxFile {
			return nil
		}
		f, err := os.Open(file)
		if err != nil {
			code.Unread = append(code.Unread, name)
			return nil
		}
		defer f.Close()
		if !isText(f) {
			return nil
		}

		code.Files++
		ignoreNext := false
		err = logs.EachLine(f, func(number int, text []byte) {
			ignore := ignoreNext
			ignoreNext = bytes.Contains(text, ignoreMark)
			if !ignore && !ignoreNext {
				line(Line{name, number, text, isComment(text)})
			}
		})
		if err != nil {
			code.Unread = append(code.Unread, name)
		}
		return nil
	})
	return code, err
}

// isText looks for a zero byte at the start, like Git does. Text has none, except in UTF-16,
// which begins with a mark. A file that can't be read fails later, with a message.
func isText(f io.ReadSeeker) bool {
	start := make([]byte, 8000)
	n, _ := io.ReadFull(f, start)
	start = start[:n]
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return true
	}
	return bytes.HasPrefix(start, []byte("\xff\xfe")) || bytes.HasPrefix(start, []byte("\xfe\xff")) ||
		bytes.IndexByte(start, 0) < 0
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
