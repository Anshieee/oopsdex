// Package packages finds the packages that a project has installed, and asks OSV.dev
// which of them have known security problems.
package packages

import (
	"cmp"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/project"
)

// maxFile is the largest list that is read. Real ones have a few megabytes.
const maxFile = 50 << 20

// Package is one version of a package.
type Package struct {
	Ecosystem string // where it comes from, by its name at OSV.dev, like npm or PyPI
	Name      string
	Version   string
	Files     []string // the lists that have it, relative to the project, with "/"
}

// List is every package of a project that OSV.dev can know.
type List struct {
	Packages  []Package
	Files     []string // the lists that were read
	Unread    []string // the ones that should have been read but couldn't be
	Direct    []string // the lists that don't have the packages that other packages need
	Unclear   int      // packages without an exact version
	Elsewhere int      // packages from another place than the public one, like a private registry
}

// format is one kind of list. To support a new one, write its read function in formats.go
// and add it here.
type format struct {
	matches   func(name string) bool // name is relative to the project
	ecosystem string
	update    string // how to update one package, with NAME and VERSION for it
	read      func(data []byte, near nearby) ([]entry, error)
}

// entry is one package as a list has it.
type entry struct {
	name      string
	version   string // empty if the list doesn't say exactly which one
	elsewhere bool   // it isn't from the public place, so its name can be a secret
	own       bool   // it is the project itself
}

func named(names ...string) func(string) bool {
	return func(name string) bool { return slices.Contains(names, path.Base(name)) }
}

// yarnUpdate isn't "yarn upgrade NAME", because Yarn 1 ignores that for a package that
// another one needs. This works for every package, in every version of Yarn.
const yarnUpdate = "delete the part of NAME in yarn.lock, then run: yarn install"

var formats = []format{
	{named("package-lock.json", "npm-shrinkwrap.json"), "npm", "npm update NAME", readNpm},
	{named("yarn.lock"), "npm", yarnUpdate, readYarn},
	{named("pnpm-lock.yaml"), "npm", "pnpm update NAME", readPnpm},
	{named("bun.lock"), "npm", "bun update NAME", readBun},
	{named("composer.lock"), "Packagist", "composer update NAME --with-all-dependencies", readComposer},
	{named("uv.lock"), "PyPI", "uv lock --upgrade-package NAME", readUv},
	{named("poetry.lock"), "PyPI", "poetry update NAME", readPoetry},
	{isRequirements, "PyPI", "change the version of NAME in the file, then install the packages again", readRequirements},
	{named("go.mod"), "Go", "go get NAME@latest && go mod tidy", readGoMod},
	{named("Cargo.lock"), "crates.io", "cargo update -p NAME@VERSION", readCargo},
}

// Formats names the lists that Read knows, for messages.
const Formats = "package-lock.json, yarn.lock, pnpm-lock.yaml, bun.lock, composer.lock, " +
	"requirements.txt, uv.lock, poetry.lock, go.mod and Cargo.lock"

func isRequirements(name string) bool {
	base := path.Base(name)
	return path.Ext(base) == ".txt" &&
		(strings.HasPrefix(base, "requirements") || path.Base(path.Dir(name)) == "requirements")
}

// Read finds the lists of a project and reads them. It doesn't use the internet.
func Read(root string) (List, error) {
	var list List
	index := map[[3]string]int{} // ecosystem, name, version → place in list.Packages
	unclear, elsewhere := map[[2]string]bool{}, map[[3]string]bool{}
	private, own := map[[2]string]bool{}, map[[2]string]bool{} // ecosystem, name
	err := filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		name, _ := filepath.Rel(root, file)
		name = filepath.ToSlash(name)
		if err != nil {
			if file == root {
				return err
			}
			list.Unread = append(list.Unread, name)
			return nil
		}
		if d.IsDir() {
			if file != root && (project.SkipDir(d.Name()) || project.IsTestDir(d.Name())) {
				return filepath.SkipDir
			}
			return nil
		}
		f, ok := formatOf(name)
		if !ok || !d.Type().IsRegular() {
			return nil
		}
		near := nearby{filepath.Dir(file)}
		data, ok := near.file(d.Name())
		var entries []entry
		if ok {
			entries, err = f.read(data, near)
		}
		if !ok || err != nil {
			list.Unread = append(list.Unread, name)
			return nil
		}
		list.Files = append(list.Files, name)
		if f.ecosystem == "Go" && !hasIndirect(data) {
			list.Direct = append(list.Direct, name)
		}
		for _, e := range entries {
			e.name = normalName(f.ecosystem, e.name)
			who := [2]string{f.ecosystem, e.name}
			key := [3]string{f.ecosystem, e.name, e.version}
			switch {
			case e.own:
				own[who] = true
				continue
			case e.elsewhere:
				elsewhere[key], private[who] = true, true
				continue
			case e.version == "":
				unclear[who] = true
				continue
			}
			at, ok := index[key]
			if !ok {
				at = len(list.Packages)
				index[key] = at
				list.Packages = append(list.Packages, Package{Ecosystem: f.ecosystem, Name: e.name, Version: e.version})
			}
			if p := &list.Packages[at]; !slices.Contains(p.Files, name) { // some lists have a package twice
				p.Files = append(p.Files, name)
			}
		}
		return nil
	})
	list.Packages = slices.DeleteFunc(list.Packages, func(p Package) bool {
		who := [2]string{p.Ecosystem, p.Name}
		// requirements.txt often comes from another list, and doesn't say what is private.
		return own[who] || private[who] && !slices.ContainsFunc(p.Files, func(f string) bool { return !isRequirements(f) })
	})
	// Some lists have no order in Go. Without this, the results would change places every time.
	slices.SortFunc(list.Packages, func(a, b Package) int {
		return cmp.Or(cmp.Compare(a.Ecosystem, b.Ecosystem), cmp.Compare(a.Name, b.Name), compare(a.Version, b.Version), cmp.Compare(a.Version, b.Version))
	})
	list.Unclear, list.Elsewhere = len(unclear), len(elsewhere)
	return list, err
}

func formatOf(name string) (format, bool) {
	i := slices.IndexFunc(formats, func(f format) bool { return f.matches(name) })
	if i < 0 {
		return format{}, false
	}
	return formats[i], true
}

// normalName writes a name like OSV.dev does. In Python, "Foo_Bar" and "foo-bar" are the same.
func normalName(ecosystem, name string) string {
	switch ecosystem {
	case "PyPI":
		words := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool { return r == '-' || r == '_' || r == '.' })
		return strings.Join(words, "-")
	case "Packagist":
		return strings.ToLower(name)
	}
	return name
}

// Update tells how to update the package in one of its lists. For most lists, that is a command.
func (p Package) Update(file string) string {
	f, _ := formatOf(file)
	text := strings.NewReplacer("NAME", p.Name, "VERSION", p.Version).Replace(f.update)
	if folder := path.Dir(file); folder != "." {
		text = "in " + folder + ": " + text
	}
	return text
}
