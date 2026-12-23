package project

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
)

// frameworks says how to recognize each one: by a name in the file that lists a
// project's packages.
var frameworks = []struct {
	name string
	file string
	text *regexp.Regexp
}{
	{"Laravel", "composer.json", regexp.MustCompile(`"laravel/framework"`)},
	{"Symfony", "composer.json", regexp.MustCompile(`"symfony/framework-bundle"`)},
	{"PHP", "composer.json", nil},
	{"React", "package.json", regexp.MustCompile(`"react"\s*:`)},
	{"Next.js", "package.json", regexp.MustCompile(`"next"\s*:`)},
	{"Vue", "package.json", regexp.MustCompile(`"vue"\s*:`)},
	{"Express", "package.json", regexp.MustCompile(`"express"\s*:`)},
	{"Node.js", "package.json", nil},
	{"Django", "manage.py", regexp.MustCompile(`DJANGO_SETTINGS_MODULE`)},
	{"Python", "requirements.txt", nil},
	{"Python", "pyproject.toml", nil},
	{"Go", "go.mod", nil},
	{"Rust", "Cargo.toml", nil},
}

// Frameworks returns what a project is built with, like "Laravel" and "React".
func Frameworks(root string) ([]string, error) {
	found := map[string]bool{}
	err := filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			if file == root {
				return err
			}
			return nil
		}
		if d.IsDir() {
			if file != root && (SkipDir(d.Name()) || IsTestDir(d.Name())) {
				return filepath.SkipDir
			}
			return nil
		}
		var data []byte
		for _, f := range frameworks {
			if f.file != d.Name() || !d.Type().IsRegular() || found[f.name] {
				continue
			}
			if f.text != nil && data == nil {
				if data, err = os.ReadFile(file); err != nil {
					return nil
				}
			}
			if f.text == nil || f.text.Match(data) {
				found[f.name] = true
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	var names []string
	for _, f := range frameworks {
		if found[f.name] {
			names = append(names, f.name)
			delete(found, f.name) // Python is in the table twice
		}
	}
	return names, nil
}
