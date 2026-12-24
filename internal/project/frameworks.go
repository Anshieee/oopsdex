package project

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
)

// frameworks says how to recognize each one: by a name in the file that lists a
// project's packages. The file can be a pattern, like "*.csproj".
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
	{"React Native", "package.json", regexp.MustCompile(`"react-native"\s*:`)},
	{"Vue", "package.json", regexp.MustCompile(`"vue"\s*:`)},
	{"Angular", "package.json", regexp.MustCompile(`"@angular/core"\s*:`)},
	{"Svelte", "package.json", regexp.MustCompile(`"svelte"\s*:`)},
	{"NestJS", "package.json", regexp.MustCompile(`"@nestjs/core"\s*:`)},
	{"Express", "package.json", regexp.MustCompile(`"express"\s*:`)},
	{"Node.js", "package.json", nil},
	{"Django", "manage.py", regexp.MustCompile(`DJANGO_SETTINGS_MODULE`)},
	{"Python", "requirements.txt", nil},
	{"Python", "pyproject.toml", nil},
	{"Go", "go.mod", nil},
	{"Axum", "Cargo.toml", regexp.MustCompile(`(?m)^axum\b`)},
	{"Actix Web", "Cargo.toml", regexp.MustCompile(`(?m)^actix-web\b`)},
	{"Tauri", "Cargo.toml", regexp.MustCompile(`(?m)^tauri\b[^-]`)},
	{"Rust", "Cargo.toml", nil},
	{"Spring Boot", "pom.xml", springBoot},
	{"Spring Boot", "build.gradle*", springBoot},
	{"Android", "build.gradle*", regexp.MustCompile(`com\.android\.application|plugins\.android\.application`)},
	{"Flutter", "pubspec.yaml", regexp.MustCompile(`sdk:\s*flutter`)},
	{".NET MAUI", "*.csproj", regexp.MustCompile(`(?i)<UseMaui>\s*true`)},
	{".NET", "*.csproj", nil},
	{"Ruby on Rails", "Gemfile", regexp.MustCompile(`(?m)^\s*gem\s+["']rails["']`)},
	{"Ruby", "Gemfile", nil},
}

var springBoot = regexp.MustCompile(`org\.springframework\.boot`)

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
			if fits, _ := filepath.Match(f.file, d.Name()); !fits || !d.Type().IsRegular() || found[f.name] {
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
			delete(found, f.name) // Python and Spring Boot are in the table twice
		}
	}
	return names, nil
}
