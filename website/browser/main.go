// Browser is the part of Oopsdex that the page check/ of the website runs. It is a normal
// program that prints JSON, compiled to WebAssembly (see ../check.go), so the page and the
// terminal use the same checks. static/check/files.js gives it the chosen files.
//
//	go run ./website/browser check . ../my-shop   finds risky code, and lists the packages
//	go run ./website/browser ask . ../list        asks which packages have known problems
//
// The first folder is the one with the handbook. "ask" doesn't read a project. It needs a folder
// with the file packages.json, which has the "list" that "check" printed.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/packages"
	"github.com/ultradevx/oopsdex/internal/project"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "Error: use it like this: browser check <folder with the handbook> <project>")
		os.Exit(2)
	}
	run := map[string]func(string, string) (any, error){"check": checkProject, "ask": askAbout}[os.Args[1]]
	if run == nil {
		run = func(string, string) (any, error) { return nil, fmt.Errorf("unknown command %q", os.Args[1]) }
	}
	out, err := run(os.Args[2], os.Args[3])
	if err != nil {
		out = map[string]string{"error": err.Error()}
	}
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		os.Exit(2)
	}
}

type report struct {
	Frameworks []string  `json:"frameworks"`
	Files      int       `json:"files"`
	Others     int       `json:"others"` // only read to look for passwords and keys
	Unread     []string  `json:"unread"`
	Findings   []finding `json:"findings"`
	Packages   list      `json:"packages"`
}

type finding struct {
	ID     string  `json:"id"`
	Places []place `json:"places"`
}

type place struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

type list struct {
	Files     []string `json:"files"`
	Packages  []pack   `json:"list"`
	Direct    []string `json:"direct"`
	Unclear   int      `json:"unclear"`
	Elsewhere int      `json:"elsewhere"`
}

type pack struct {
	Ecosystem string   `json:"ecosystem"`
	Name      string   `json:"name"`
	Version   string   `json:"version"`
	Files     []string `json:"files"`
}

func checkProject(book, root string) (any, error) {
	checks, err := handbook.LoadChecks(os.DirFS(book))
	if err != nil {
		return nil, err
	}
	found, err := check.Project(root, checks)
	if err != nil {
		return nil, err
	}
	frameworks, err := project.Frameworks(root)
	if err != nil {
		return nil, err
	}
	installed, err := packages.Read(root)
	if err != nil {
		return nil, err
	}

	out := report{Frameworks: frameworks, Files: found.Files, Others: found.Others, Unread: append(found.Unread, installed.Unread...),
		Packages: list{Files: installed.Files, Direct: installed.Direct, Unclear: installed.Unclear, Elsewhere: installed.Elsewhere}}
	slices.Sort(out.Unread)
	out.Unread = slices.Compact(out.Unread)
	for _, f := range found.Findings {
		places := make([]place, len(f.Places))
		for i, p := range f.Places {
			places[i] = place(p)
		}
		out.Findings = append(out.Findings, finding{f.Check.ID, places})
	}
	for _, p := range installed.Packages {
		out.Packages.Packages = append(out.Packages.Packages, pack(p))
	}
	return out, nil
}

type result struct {
	Name     string    `json:"name"`
	Version  string    `json:"version"`
	Files    []string  `json:"files"`
	Problems []problem `json:"problems"`
	Todo     string    `json:"todo"`
	Updates  []string  `json:"updates"`
	Else     string    `json:"else"`
}

type problem struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Severity string `json:"severity"`
	Link     string `json:"link"`
}

// askAbout gets the list from the page and never reads the project again. So the page sends
// exactly what it has shown, also if somebody changed a file since then.
func askAbout(_, folder string) (any, error) {
	data, err := os.ReadFile(filepath.Join(folder, "packages.json"))
	if err != nil {
		return nil, err
	}
	var shown []pack
	if err := json.Unmarshal(data, &shown); err != nil {
		return nil, err
	}
	list := make([]packages.Package, len(shown))
	for i, p := range shown {
		list[i] = packages.Package(p)
	}
	bad, err := packages.Ask(packages.Public, list)
	if err != nil {
		return nil, err
	}
	out := []result{}
	for _, r := range bad {
		fix := r.Fix()
		one := result{Name: r.Name, Version: r.Version, Files: r.Files, Todo: fix.Todo, Updates: fix.Updates, Else: fix.Else}
		for _, p := range r.Problems {
			one.Problems = append(one.Problems, problem{p.ID, p.Title, p.Severity.String(), p.Link})
		}
		out = append(out, one)
	}
	return map[string]any{"results": out}, nil
}
