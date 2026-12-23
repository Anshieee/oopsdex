// Package handbook reads the entries that developers write in handbook/.
package handbook

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"regexp/syntax"
	"strings"
)

// errorsDir holds the entries that explain error messages.
const errorsDir = "handbook/errors"

// minLiteral is how much fixed text a pattern must contain. It keeps patterns
// specific, and that text is also what makes matching fast (see Pattern).
const minLiteral = 6

// Entry explains one error. It is one file in handbook/errors/, described in
// CONTRIBUTING.md.
type Entry struct {
	ID       string // path without handbook/errors/ and .md, e.g. "php/laravel/missing-app-key"
	Title    string
	Patterns []Pattern
	Examples []string
	Links    []string
	Cause    string
	Fix      string
}

// Pattern is a regular expression plus a piece of plain text that every match
// must contain. Looking for the text first is much faster than running the
// expression on every line of a large log.
type Pattern struct {
	re      *regexp.Regexp
	literal []byte
}

// LoadErrors reads every entry in handbook/errors/. It reports all broken entries
// at once, so a contributor doesn't have to fix them one run at a time.
func LoadErrors(files fs.FS) ([]Entry, error) {
	var entries []Entry
	var problems []error
	err := fs.WalkDir(files, errorsDir, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || path.Ext(name) != ".md" || strings.HasPrefix(d.Name(), "_") {
			return nil
		}
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		id := strings.TrimSuffix(strings.TrimPrefix(name, errorsDir+"/"), ".md")
		e, err := Parse(id, string(data))
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", name, err))
			return nil
		}
		entries = append(entries, e)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return entries, errors.Join(problems...)
}

// Parse reads one entry: a header between two "---" lines, then a
// "## Cause" and a "## Fix" section.
func Parse(id, text string) (Entry, error) {
	e := Entry{ID: id}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return e, errors.New(`the file must start with a "---" line`)
	}
	header, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return e, errors.New(`the header must end with a "---" line`)
	}
	if err := e.parseHeader(header); err != nil {
		return e, err
	}
	if err := e.parseBody(body); err != nil {
		return e, err
	}
	return e, nil
}

// parseHeader reads the small part of YAML that entries use: "key: value",
// and "key:" followed by "  - value" lines.
func (e *Entry) parseHeader(header string) error {
	var matches []string
	seen := map[string]bool{}
	key := ""
	for _, line := range strings.Split(header, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		var value string
		if item, ok := strings.CutPrefix(trimmed, "- "); ok {
			if key != "match" && key != "example" && key != "links" {
				return fmt.Errorf("unexpected list item %q", trimmed)
			}
			value = item
		} else {
			var ok bool
			key, value, ok = strings.Cut(trimmed, ":")
			if !ok {
				return fmt.Errorf("can't read header line %q", trimmed)
			}
			if seen[key] {
				return fmt.Errorf("%q is there twice; put several values in a list", key)
			}
			seen[key] = true
			if strings.TrimSpace(value) == "" {
				if key == "title" {
					return errors.New("title is empty")
				}
				continue // the values follow as a list
			}
		}

		value = strings.TrimSpace(value)
		if key == "match" || key == "example" {
			inner, err := singleQuoted(value)
			if err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			value = inner
		}
		switch key {
		case "title":
			if strings.Contains(value, ": ") {
				return errors.New(`title can't contain ": " (GitHub can't show the file then)`)
			}
			e.Title = value
		case "match":
			matches = append(matches, value)
		case "example":
			e.Examples = append(e.Examples, value)
		case "links":
			if !strings.HasPrefix(value, "https://") {
				return fmt.Errorf("link %q must start with https://", value)
			}
			e.Links = append(e.Links, value)
		default:
			return fmt.Errorf("unknown key %q (use title, match, example or links)", key)
		}
	}

	if e.Title == "" {
		return errors.New("title is missing")
	}
	if len(matches) == 0 {
		return errors.New("match is missing")
	}
	if len(e.Examples) == 0 {
		return errors.New("example is missing")
	}
	for _, m := range matches {
		p, err := newPattern(m)
		if err != nil {
			return err
		}
		e.Patterns = append(e.Patterns, p)
	}
	return nil
}

func (e *Entry) parseBody(body string) error {
	section := ""
	text := map[string][]string{}
	inCode := false
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inCode = !inCode
		}
		if heading, ok := strings.CutPrefix(line, "## "); ok && !inCode {
			section = strings.TrimSpace(heading)
			if section != "Cause" && section != "Fix" {
				return fmt.Errorf(`unknown section "## %s" (use "## Cause" and "## Fix")`, section)
			}
			if text[section] != nil {
				return fmt.Errorf(`section "## %s" is there twice`, section)
			}
			text[section] = []string{}
			continue
		}
		if section == "" {
			if strings.TrimSpace(line) != "" {
				return fmt.Errorf(`text before "## Cause": %q`, line)
			}
			continue
		}
		text[section] = append(text[section], line)
	}
	if inCode {
		return errors.New("a ``` code block is never closed")
	}
	e.Cause = strings.TrimSpace(strings.Join(text["Cause"], "\n"))
	e.Fix = strings.TrimSpace(strings.Join(text["Fix"], "\n"))
	if e.Cause == "" {
		return errors.New(`the "## Cause" section is missing or empty`)
	}
	if e.Fix == "" {
		return errors.New(`the "## Fix" section is missing or empty`)
	}
	return nil
}

// singleQuoted removes the quotes from a YAML 'single-quoted' value, where a
// quote inside the text is written twice. Backslashes need no escaping there,
// which is why entries must use it for patterns.
func singleQuoted(s string) (string, error) {
	if len(s) < 2 || s[0] != '\'' || s[len(s)-1] != '\'' {
		return "", fmt.Errorf("put the value in 'single quotes': %s", s)
	}
	inner := s[1 : len(s)-1]
	if strings.Contains(strings.ReplaceAll(inner, "''", ""), "'") {
		return "", fmt.Errorf("write a quote inside the value twice (''): %s", s)
	}
	inner = strings.ReplaceAll(inner, "''", "'")
	if strings.TrimSpace(inner) == "" {
		return "", errors.New("the value is empty")
	}
	return inner, nil
}

// Find returns where the entry's error starts in the line, or -1.
func (e *Entry) Find(line []byte) int {
	for _, p := range e.Patterns {
		if !bytes.Contains(line, p.literal) {
			continue
		}
		if loc := p.re.FindIndex(line); loc != nil {
			return loc[0]
		}
	}
	return -1
}

func newPattern(expr string) (Pattern, error) {
	re, err := regexp.Compile(expr)
	if err != nil {
		return Pattern{}, fmt.Errorf("match '%s' is not a valid regular expression: %w", expr, err)
	}
	tree, err := syntax.Parse(expr, syntax.Perl)
	if err != nil {
		return Pattern{}, err
	}
	lit := requiredLiteral(tree.Simplify())
	if len(lit) < minLiteral {
		return Pattern{}, fmt.Errorf("match '%s' is too general: include at least %d characters in a row of the "+
			"error's own text (for alternatives, use a list of patterns instead of |)", expr, minLiteral)
	}
	return Pattern{re: re, literal: []byte(lit)}, nil
}

// requiredLiteral returns the longest piece of plain text that must appear in
// every match of the expression, or "" if it can't tell.
func requiredLiteral(re *syntax.Regexp) string {
	switch re.Op {
	case syntax.OpLiteral:
		if re.Flags&syntax.FoldCase != 0 {
			return "" // (?i): the text can appear in any case
		}
		return string(re.Rune)
	case syntax.OpCapture, syntax.OpPlus:
		return requiredLiteral(re.Sub[0])
	case syntax.OpConcat:
		best := ""
		for _, sub := range re.Sub {
			if lit := requiredLiteral(sub); len(lit) > len(best) {
				best = lit
			}
		}
		return best
	}
	return ""
}
