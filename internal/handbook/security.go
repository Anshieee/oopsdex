package handbook

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"
)

// Check finds one kind of possible security problem in code. It is one file in
// handbook/security/, described in CONTRIBUTING.md.
type Check struct {
	ID       string // e.g. "security/php/laravel/sql-injection"
	Title    string
	Files    []string // names it reads, like "*.php" or "config/app.php"
	Patterns Patterns
	Except   []*regexp.Regexp // lines that match one of these are fine
	Unsafe   []string         // lines the check must find
	Safe     []string         // lines the check must not find
	Links    []string
	Risk     string
	Fix      string
}

var securityFormat = format{
	keys:     []string{"files", "match", "except", "unsafe", "safe"},
	quoted:   []string{"files", "match", "except", "unsafe", "safe"},
	sections: []string{"Risk", "Fix"},
}

// LoadChecks reads every check in handbook/security/.
func LoadChecks(files fs.FS) ([]Check, error) {
	return load(files, "handbook/security", ParseCheck)
}

// ParseCheck reads one security check.
func ParseCheck(id, text string) (Check, error) {
	d, err := securityFormat.parse(text)
	if err != nil {
		return Check{}, err
	}
	// Code has short but telling text, like "{!!", so less is enough here than
	// in a log.
	patterns, err := newPatterns(d.header["match"], 3)
	if err != nil {
		return Check{}, err
	}
	for _, key := range []string{"files", "unsafe", "safe"} {
		if len(d.header[key]) == 0 {
			return Check{}, fmt.Errorf("%s is missing", key)
		}
	}
	for _, f := range d.header["files"] {
		if _, err := path.Match(f, ""); err != nil {
			return Check{}, fmt.Errorf("files: can't read %q", f)
		}
		if strings.Trim(path.Base(f), "*.") == "" {
			return Check{}, errors.New(`files must say which files to read, like '*.php'`)
		}
	}
	var except []*regexp.Regexp
	for _, expr := range d.header["except"] {
		re, err := regexp.Compile(expr)
		if err != nil {
			return Check{}, fmt.Errorf("except '%s' is not a valid regular expression: %w", expr, err)
		}
		except = append(except, re)
	}
	return Check{
		ID:       "security/" + id,
		Title:    d.header["title"][0],
		Files:    d.header["files"],
		Patterns: patterns,
		Except:   except,
		Unsafe:   d.header["unsafe"],
		Safe:     d.header["safe"],
		Links:    d.header["links"],
		Risk:     d.sections["Risk"],
		Fix:      d.sections["Fix"],
	}, nil
}

// Reads reports whether the check is about this file. The name is relative to
// the project and uses "/". A pattern without "/" matches in every folder; one
// with "/" matches the end of the path, so "config/app.php" is also found when
// the app is in a subfolder.
func (c *Check) Reads(name string) bool {
	parts := strings.Split(name, "/")
	for _, f := range c.Files {
		n := strings.Count(f, "/") + 1
		if n > len(parts) {
			continue
		}
		if ok, _ := path.Match(f, strings.Join(parts[len(parts)-n:], "/")); ok {
			return true
		}
	}
	return false
}

// Finds reports whether a line of code has the problem.
func (c *Check) Finds(line []byte) bool {
	if c.Patterns.Find(line) < 0 {
		return false
	}
	for _, re := range c.Except {
		if re.Match(line) {
			return false
		}
	}
	return true
}
