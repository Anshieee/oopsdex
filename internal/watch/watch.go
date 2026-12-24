// Package watch shows which outside addresses a project talks to: the ones in its
// code (Project), and the ones that it contacts while it runs (Command).
package watch

import (
	"cmp"
	"path"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/project"
)

// Group says how much attention an address needs.
type Group string

const (
	Suspect Group = "look" // there is a reason to look at it
	Unknown Group = "unknown"
	Known   Group = "known"
)

// Address is one outside address, with every place where it was found.
type Address struct {
	Name    string // "api.stripe.com", or "http://api.stripe.com" without encryption
	Group   Group
	Service *handbook.Service // nil if the handbook doesn't have it
	Reason  string            // why somebody should look at it, or empty
	Places  []Place

	// Only for an app that runs.
	Connections int
	Reached     bool // at least one of them worked
}

// Place is a line of code. The text isn't kept: it can contain passwords.
type Place struct {
	File string // relative to the project, with "/"
	Line int
}

// Report is the result of reading a project.
type Report struct {
	project.Code
	Addresses []Address // by group, then by name
	Built     []Place   // addresses that are put together while the app runs
}

// Project finds the addresses in all code and settings of a folder.
func Project(root string, services []handbook.Service) (Report, error) {
	var report Report
	index := map[string]int{} // the position in report.Addresses
	var reader lineReader
	code, err := project.ReadCode(root, reads, func(line project.Line) {
		if line.Comment {
			return
		}
		name, number, text := line.File, line.Number, line.Text
		if reader.file != name {
			reader = lineReader{file: name}
		}
		for _, found := range reader.read(string(text)) {
			place := Place{File: name, Line: number}
			if found.host == "" {
				report.Built = append(report.Built, place)
				continue
			}
			address, ok := judge(found, services)
			if !ok {
				continue
			}
			i, seen := index[address.Name]
			if !seen {
				i = len(report.Addresses)
				index[address.Name] = i
				report.Addresses = append(report.Addresses, address)
			}
			places := &report.Addresses[i].Places
			if !slices.Contains(*places, place) {
				*places = append(*places, place)
			}
		}
	})
	if err != nil {
		return Report{}, err
	}
	report.Code = code
	report.Built = slices.Compact(report.Built)
	sortAddresses(report.Addresses)
	return report, nil
}

func sortAddresses(list []Address) {
	order := []Group{Suspect, Unknown, Known}
	slices.SortFunc(list, func(a, b Address) int {
		return cmp.Or(
			cmp.Compare(slices.Index(order, a.Group), slices.Index(order, b.Group)),
			strings.Compare(a.Name, b.Name),
		)
	})
}

// Languages is the code that reads knows. It also knows files with settings.
const Languages = "PHP, JavaScript, TypeScript, Vue, Svelte, HTML, CSS, Python, Go, Rust, Ruby, Java, Kotlin, C#, Dart, Swift and shell scripts"

// reads reports whether a file can contain an address that the app uses.
func reads(name string) bool {
	parts := strings.Split(name, "/")
	base := parts[len(parts)-1]
	isEnv := strings.HasPrefix(base, ".env")
	for i, part := range parts {
		last := i == len(parts)-1
		if strings.HasPrefix(part, ".") && !(last && isEnv) {
			return false // settings of tools, like .github
		}
		switch part {
		case "docs", "doc", "examples", "fixtures", "factories", "seeders", "seeds", "seed", "stories",
			"lang", "locale", "locales", "translations":
			if !last {
				return false // documentation, made-up data and translations
			}
		}
	}
	if isEnv || base == "Dockerfile" {
		return true
	}
	ext := path.Ext(base)
	switch ext {
	case ".php", ".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs", ".vue", ".svelte", ".html", ".css", ".scss",
		".py", ".go", ".rs", ".rb", ".java", ".kt", ".cs", ".dart", ".swift", ".sh", ".ps1",
		".toml", ".ini", ".conf", ".properties":
		return true
	case ".yml", ".yaml":
		return base != "pnpm-lock.yaml"
	case ".json":
		// Most JSON files are data, like translations. These have settings.
		return isPackageFile(base) || base == "app.json" || strings.HasPrefix(base, "appsettings") ||
			strings.Contains(base, "config") || slices.Contains(parts[:len(parts)-1], "config")
	}
	return false
}

// isPackageFile reports whether a file describes the project itself.
func isPackageFile(base string) bool {
	switch base {
	case "package.json", "composer.json", "pyproject.toml", "Cargo.toml":
		return true
	}
	return false
}
