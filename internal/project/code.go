package project

import (
	"bytes"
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

// ReadCode calls line for each line of a project's own code. Installed packages,
// build results, tests, comments and ignored lines are left out. First, it asks
// reads about each file. Names are relative to the project and use "/". The text
// is only valid during the call.
func ReadCode(root string, reads func(name string) bool, line func(name string, number int, text []byte)) (Code, error) {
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

		code.Files++
		ignoreNext := false
		err = logs.EachLine(f, func(number int, text []byte) {
			ignore := ignoreNext
			ignoreNext = bytes.Contains(text, ignoreMark)
			if !ignore && !ignoreNext && !isComment(text) {
				line(name, number, text)
			}
		})
		if err != nil {
			code.Unread = append(code.Unread, name)
		}
		return nil
	})
	return code, err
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
