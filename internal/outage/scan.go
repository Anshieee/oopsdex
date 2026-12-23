package outage

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// manifestFiles are the files whose text we search for service Keywords:
// dependency lists and env templates. Real .env files are skipped on
// purpose because they hold secrets.
var manifestFiles = map[string]bool{
	"package.json": true, "requirements.txt": true, "pyproject.toml": true,
	"Pipfile": true, "go.mod": true, "Gemfile": true, "composer.json": true,
	"Cargo.toml": true, "pom.xml": true, "build.gradle": true,
	".env.example": true, ".env.sample": true, ".env.template": true,
}

// skipDirs are folders that are too big or not part of the project's own code.
var skipDirs = map[string]bool{
	"node_modules": true, ".git": true, "vendor": true, "dist": true,
	"build": true, ".next": true, "target": true, "__pycache__": true,
	".venv": true, "venv": true,
}

// Detection says that a project uses a service, and why we think so.
type Detection struct {
	Service Service
	Reason  string
}

// Scan walks a project folder and returns the services it depends on.
func Scan(root string) ([]Detection, error) {
	reasons := map[string]string{} // service ID -> first reason found

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if path == root {
				return err // the folder itself is missing or unreadable
			}
			return nil // unreadable entry: skip it, keep scanning
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if d.IsDir() && skipDirs[d.Name()] {
			return filepath.SkipDir
		}

		for _, s := range services {
			if _, done := reasons[s.ID]; done {
				continue
			}
			for _, pattern := range s.Files {
				if matchFile(pattern, rel, d.Name()) {
					reasons[s.ID] = "found " + rel
					break
				}
			}
		}

		if !d.IsDir() && manifestFiles[d.Name()] {
			data, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			text := strings.ToLower(string(data))
			for _, s := range services {
				if _, done := reasons[s.ID]; done {
					continue
				}
				for _, kw := range s.Keywords {
					if containsWord(text, strings.ToLower(kw)) {
						reasons[s.ID] = `"` + kw + `" in ` + rel
						break
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Keep the order of the services list so output is stable.
	var found []Detection
	for _, s := range services {
		if r, ok := reasons[s.ID]; ok {
			found = append(found, Detection{s, r})
		}
	}
	return found, nil
}

func matchFile(pattern, rel, name string) bool {
	if strings.Contains(pattern, "/") {
		return rel == pattern
	}
	ok, _ := filepath.Match(pattern, name)
	return ok
}

// containsWord reports whether word appears in text on its own, so "stripe"
// is found in "@stripe/stripe-js" but not in "pinstripe". A side of the word
// that isn't a letter or digit (like the end of "@vercel/") matches anything.
func containsWord(text, word string) bool {
	for start := 0; ; {
		i := strings.Index(text[start:], word)
		if i < 0 {
			return false
		}
		i += start
		end := i + len(word)
		joinedBefore := i > 0 && isAlnum(text[i-1]) && isAlnum(word[0])
		joinedAfter := end < len(text) && isAlnum(text[end]) && isAlnum(word[len(word)-1])
		if !joinedBefore && !joinedAfter {
			return true
		}
		start = i + 1
	}
}

func isAlnum(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9'
}
