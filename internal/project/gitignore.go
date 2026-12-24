package project

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// Ignored knows which files of a project Git leaves out. Those stay on this computer, so a
// password in them is fine. It reads the .gitignore files itself, because people also have
// projects without Git, and starting a program isn't needed for this.
type Ignored struct {
	base   string // the folder with .git, or the project itself
	prefix string // the way from there to the project, like "backend/"
	git    bool
	rules  map[string][]ignoreRule // of the .gitignore in each folder
	dirs   map[string]bool         // folders that were looked up before
}

type ignoreRule struct {
	path    *regexp.Regexp
	keep    bool // the line starts with "!"
	dirOnly bool
}

// NewIgnored looks for the Git repository around a project.
func NewIgnored(root string) *Ignored {
	g := &Ignored{base: root, rules: map[string][]ignoreRule{}, dirs: map[string]bool{}}
	full, err := filepath.Abs(root)
	if err != nil {
		return g
	}
	for dir := full; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			g.base, g.git = dir, true
			if way, err := filepath.Rel(dir, full); err == nil && way != "." {
				g.prefix = filepath.ToSlash(way) + "/"
			}
			return g
		}
		if dir == filepath.Dir(dir) {
			return g
		}
	}
}

// localSettings are files that are meant to stay on one computer.
var localSettings = regexp.MustCompile(`^\.env(\..*)?(\.?local)?$`)

// Has reports whether Git ignores a file. The name is relative to the project and uses "/".
func (g *Ignored) Has(name string) bool {
	if !g.git && localSettings.MatchString(path.Base(name)) {
		return true // nothing says that it is shared
	}
	name = g.prefix + name
	parts := strings.Split(name, "/")
	for i := 1; i < len(parts); i++ {
		dir := strings.Join(parts[:i], "/")
		ignored, known := g.dirs[dir]
		if !known {
			ignored = g.match(dir, true)
			g.dirs[dir] = ignored
		}
		if ignored {
			return true // Git doesn't look inside
		}
	}
	return g.match(name, false)
}

// match asks the .gitignore files, the nearest one first. In each, the last line that fits
// decides.
func (g *Ignored) match(name string, dir bool) bool {
	for folder := path.Dir(name); ; folder = path.Dir(folder) {
		rest := name
		if folder != "." {
			rest = strings.TrimPrefix(name, folder+"/")
		}
		rules := g.read(folder)
		for i := len(rules) - 1; i >= 0; i-- {
			if r := rules[i]; (dir || !r.dirOnly) && r.path.MatchString(rest) {
				return !r.keep
			}
		}
		if folder == "." {
			return false
		}
	}
}

func (g *Ignored) read(folder string) []ignoreRule {
	if rules, ok := g.rules[folder]; ok {
		return rules
	}
	var rules []ignoreRule
	files := []string{filepath.Join(g.base, filepath.FromSlash(folder), ".gitignore")}
	if folder == "." {
		files = append([]string{filepath.Join(g.base, ".git", "info", "exclude")}, files...)
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			if r, ok := parseIgnore(line); ok {
				rules = append(rules, r)
			}
		}
	}
	g.rules[folder] = rules
	return rules
}

// parseIgnore reads one line, as described on https://git-scm.com/docs/gitignore.
func parseIgnore(line string) (ignoreRule, bool) {
	line = strings.TrimSuffix(strings.TrimPrefix(line, "\ufeff"), "\r")
	for strings.HasSuffix(line, " ") && !strings.HasSuffix(line, `\ `) {
		line = line[:len(line)-1]
	}
	var r ignoreRule
	if strings.HasPrefix(line, "#") {
		return r, false
	}
	line, r.keep = strings.CutPrefix(line, "!")
	line, r.dirOnly = strings.CutSuffix(line, "/")
	if line == "" {
		return r, false
	}
	var out strings.Builder
	out.WriteString("^")
	if !strings.Contains(line, "/") {
		out.WriteString("(?:.*/)?") // a name alone fits in every folder below
	}
	line = strings.TrimPrefix(line, "/")
	for i := 0; i < len(line); {
		rest := line[i:]
		switch {
		case strings.HasPrefix(rest, "**/") && (i == 0 || line[i-1] == '/'):
			out.WriteString("(?:.*/)?")
			i += 3
		case rest == "**" && i > 0 && line[i-1] == '/':
			out.WriteString(".+")
			i += 2
		case rest[0] == '*':
			out.WriteString("[^/]*")
			i++
		case rest[0] == '?':
			out.WriteString("[^/]")
			i++
		case rest[0] == '[' && strings.Contains(rest[1:], "]"):
			end := strings.Index(rest[1:], "]") + 2
			group := rest[1 : end-1]
			if strings.HasPrefix(group, "!") {
				group = "^" + group[1:]
			}
			out.WriteString("[" + group + "]")
			i += end
		case rest[0] == '\\' && len(rest) > 1:
			out.WriteString(regexp.QuoteMeta(rest[1:2]))
			i += 2
		default:
			out.WriteString(regexp.QuoteMeta(rest[:1]))
			i++
		}
	}
	re, err := regexp.Compile("(?s)" + out.String() + "$")
	r.path = re
	return r, err == nil
}
