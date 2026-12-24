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

// SecretsFolder has the checks for passwords and keys. They differ from the others: they may
// read every file, they also read comments, files that Git ignores are fine, and what they
// find is never shown.
const SecretsFolder = "security/secrets/"

// IsSecret reports whether the check looks for passwords and keys.
func (c *Check) IsSecret() bool { return strings.HasPrefix(c.ID, SecretsFolder) }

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
	// in a log. Keys often start with only two fixed letters, like "ghp_" and "gho_".
	secret := strings.HasPrefix("security/"+id, SecretsFolder)
	least := 3
	if secret {
		least = 2
	}
	patterns, err := newPatterns(d.header["match"], least)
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
		if strings.Trim(path.Base(f), "*.") == "" && !(secret && f == "*") {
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

// Hidden replaces a password or key in everything that Oopsdex shows.
const Hidden = "[hidden]"

// Hide replaces the secrets that this check finds in a line. If a pattern has a group ( ),
// that is the secret, and otherwise it is all that the pattern matches. The start of a
// key like "AKIA" stays, so people can see which one it is.
func (c *Check) Hide(line string) string {
	for _, p := range c.Patterns {
		var out strings.Builder
		last := 0
		for _, at := range p.re.FindAllStringSubmatchIndex(line, -1) {
			start, end := at[0], at[1]
			keep := 4
			if len(at) > 2 && at[2] >= 0 {
				start, end, keep = at[2], at[3], 0
			}
			// The pattern may stop too early, and the rest is a part of the secret too.
			for end > start && end < len(line) && !strings.ContainsRune(" \t\"'`,;()<>@\\", rune(line[end])) {
				end++
			}
			if end <= start || start < last || strings.Contains(line[start:end], Hidden) {
				continue
			}
			if end-start < 16 {
				keep = 0
			}
			out.WriteString(line[last:start+keep] + Hidden)
			last = end
		}
		line = out.String() + line[last:]
	}
	return line
}
