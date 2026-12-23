package handbook

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// document is one handbook file: a header between two "---" lines, then "## "
// sections. Errors, security checks and services use the same format with other keys.
type document struct {
	header   map[string][]string
	sections map[string]string
}

// format says what a kind of handbook file contains.
type format struct {
	keys     []string // allowed header keys besides title and links
	quoted   []string // keys whose values must be in 'single quotes'
	sections []string // required sections; without any, the file is only a header
}

// load reads every file in a handbook folder. It reports all broken files at
// once, so a contributor doesn't have to fix them one run at a time.
func load[T any](files fs.FS, dir string, parse func(id, text string) (T, error)) ([]T, error) {
	var list []T
	var problems []error
	err := fs.WalkDir(files, dir, func(name string, d fs.DirEntry, err error) error {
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
		item, err := parse(strings.TrimSuffix(strings.TrimPrefix(name, dir+"/"), ".md"), string(data))
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", name, err))
			return nil
		}
		list = append(list, item)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return list, errors.Join(problems...)
}

func (f format) parse(text string) (document, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return document{}, errors.New(`the file must start with a "---" line`)
	}
	header, body, ok := strings.Cut(rest+"\n", "\n---\n")
	if !ok {
		return document{}, errors.New(`the header must end with a "---" line`)
	}
	var d document
	var err error
	if d.header, err = f.parseHeader(header); err != nil {
		return document{}, err
	}
	if d.sections, err = f.parseSections(body); err != nil {
		return document{}, err
	}
	return d, nil
}

// parseHeader reads the small part of YAML that the handbook uses:
// "key: value", and "key:" followed by "  - value" lines.
func (f format) parseHeader(header string) (map[string][]string, error) {
	allowed := append([]string{"title"}, append(f.keys, "links")...)
	values := map[string][]string{}
	key := ""
	for _, line := range strings.Split(header, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		value, isItem := strings.CutPrefix(trimmed, "- ")
		if isItem {
			if key == "" || key == "title" {
				return nil, fmt.Errorf("unexpected list item %q", trimmed)
			}
		} else {
			var ok bool
			key, value, ok = strings.Cut(trimmed, ":")
			if !ok {
				return nil, fmt.Errorf("can't read header line %q", trimmed)
			}
			if !slices.Contains(allowed, key) {
				return nil, fmt.Errorf("unknown key %q (use %s)", key, strings.Join(allowed, ", "))
			}
			if _, seen := values[key]; seen {
				return nil, fmt.Errorf("%q is there twice; put several values in a list", key)
			}
			values[key] = nil
			if strings.TrimSpace(value) == "" {
				continue // the values follow as a list
			}
		}
		value = strings.TrimSpace(value)
		if slices.Contains(f.quoted, key) {
			inner, err := singleQuoted(value)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", key, err)
			}
			value = inner
		}
		values[key] = append(values[key], value)
	}

	if len(values["title"]) == 0 {
		return nil, errors.New("title is missing")
	}
	for _, key := range allowed {
		if !slices.Contains(f.quoted, key) && strings.Contains(strings.Join(values[key], "\n"), ": ") {
			return nil, fmt.Errorf(`%s can't contain ": " (GitHub can't show the file then)`, key)
		}
	}
	for _, link := range values["links"] {
		if !strings.HasPrefix(link, "https://") {
			return nil, fmt.Errorf("link %q must start with https://", link)
		}
	}
	return values, nil
}

func (f format) parseSections(body string) (map[string]string, error) {
	var names []string
	for _, s := range f.sections {
		names = append(names, `"## `+s+`"`)
	}
	section := ""
	lines := map[string][]string{}
	inCode := false
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inCode = !inCode
		}
		if heading, ok := strings.CutPrefix(line, "## "); ok && !inCode {
			section = strings.TrimSpace(heading)
			if !slices.Contains(f.sections, section) {
				return nil, fmt.Errorf(`unknown section "## %s" (use %s)`, section, strings.Join(names, " and "))
			}
			if lines[section] != nil {
				return nil, fmt.Errorf(`section "## %s" is there twice`, section)
			}
			lines[section] = []string{}
			continue
		}
		if section == "" {
			if strings.TrimSpace(line) != "" {
				if len(names) == 0 {
					return nil, fmt.Errorf("text after the header: %q", line)
				}
				return nil, fmt.Errorf("text before %s: %q", names[0], line)
			}
			continue
		}
		lines[section] = append(lines[section], line)
	}
	if inCode {
		return nil, errors.New("a ``` code block is never closed")
	}
	sections := map[string]string{}
	for i, s := range f.sections {
		sections[s] = strings.TrimSpace(strings.Join(lines[s], "\n"))
		if sections[s] == "" {
			return nil, fmt.Errorf("the %s section is missing or empty", names[i])
		}
	}
	return sections, nil
}

// singleQuoted removes the quotes from a YAML 'single-quoted' value, where a
// quote inside the text is written twice. Backslashes need no escaping there,
// which is why the handbook uses it for patterns.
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
