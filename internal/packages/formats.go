package packages

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"net/url"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// A list that isn't readable must give an error, so that it doesn't look like one without
// problems. The project's own code (like a workspace) is left out of the entries.

var errFormat = errors.New("this isn't a list of packages that Oopsdex can read")

// lines calls do for each line, without the end of the line.
func lines(data []byte, do func(line string)) error {
	s := bufio.NewScanner(bytes.NewReader(data))
	s.Buffer(nil, 1<<20)
	for s.Scan() {
		do(strings.TrimSuffix(s.Text(), "\r"))
	}
	return s.Err()
}

// exact returns the version if it is one, and not a range, a branch or an address.
func exact(version string) string {
	if startsWithNumber.MatchString(version) {
		return version
	}
	return ""
}

var startsWithNumber = regexp.MustCompile(`^v?\d[^\s*:/]*$`)

// JavaScript

// npmFolder is a package as npm 7 and newer write it, by its folder.
type npmFolder struct {
	Name     string // only if the folder has another one
	Version  string
	Resolved string
	Link     bool
	InBundle bool
}

// npmPackage is one in the lists of older versions.
type npmPackage struct {
	Version      string
	Resolved     string
	Dependencies map[string]npmPackage
}

func readNpm(data []byte, near nearby) ([]entry, error) {
	var file struct {
		LockfileVersion int                        `json:"lockfileVersion"`
		Packages        map[string]json.RawMessage `json:"packages"`
		Dependencies    map[string]json.RawMessage `json:"dependencies"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	if file.LockfileVersion == 0 {
		return nil, errFormat
	}
	rc := readNpmrc(near)
	var entries []entry
	if file.Packages != nil {
		for place, raw := range file.Packages {
			i := strings.LastIndex(place, "node_modules/")
			if i < 0 {
				continue // the project itself
			}
			var p npmFolder
			if err := json.Unmarshal(raw, &p); err != nil {
				return nil, err
			}
			if p.Link {
				continue
			}
			if p.Name == "" {
				p.Name = place[i+len("node_modules/"):]
			}
			address := p.Resolved
			for in := p; in.InBundle && address == ""; address = in.Resolved { // it came inside another package
				i := strings.LastIndex(place, "/node_modules/")
				if i < 0 {
					break
				}
				place, in = place[:i], npmFolder{}
				if json.Unmarshal(file.Packages[place], &in) != nil {
					break
				}
			}
			entries = append(entries, entry{name: p.Name, version: exact(p.Version), elsewhere: rc.elsewhere(p.Name, address)})
		}
		return entries, nil
	}

	// npm 6 and older
	var add func(name string, p npmPackage)
	add = func(name string, p npmPackage) {
		if other, ok := strings.CutPrefix(p.Version, "npm:"); ok {
			name, p.Version = splitAt(other)
		}
		if !strings.HasPrefix(p.Version, "file:") {
			address := p.Resolved
			if strings.Contains(p.Version, ":") {
				address = p.Version
			}
			entries = append(entries, entry{name: name, version: exact(p.Version), elsewhere: rc.elsewhere(name, address)})
		}
		for name, p := range p.Dependencies {
			add(name, p)
		}
	}
	for name, raw := range file.Dependencies {
		var p npmPackage
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		add(name, p)
	}
	return entries, nil
}

// splitAt splits "@scope/name@1.0.0". The first letter can be an @ that belongs to the name.
func splitAt(text string) (name, version string) {
	if i := strings.Index(text, "@"); i > 0 {
		return text[:i], text[i+1:]
	}
	if i := strings.Index(strings.TrimPrefix(text, "@"), "@"); i > 0 && text[0] == '@' {
		return text[:i+1], text[i+2:]
	}
	return text, ""
}

func readYarn(data []byte, near nearby) ([]entry, error) {
	new := bytes.Contains(data, []byte("\n__metadata:")) || bytes.HasPrefix(data, []byte("__metadata:"))
	if !new && !bytes.Contains(data, []byte("yarn lockfile")) {
		return nil, errFormat
	}
	var rc registries
	if new {
		rc = readYarnrc(near)
	} else {
		rc = readNpmrc(near)
	}
	var entries []entry
	var name, wanted, version, resolved, resolution string
	finish := func() {
		switch {
		case name == "" || name == "__metadata":
			return
		case new:
			var from string
			name, from = splitAt(resolution)
			switch {
			case strings.HasPrefix(from, "workspace:"), strings.HasPrefix(from, "link:"), strings.HasPrefix(from, "portal:"),
				strings.HasPrefix(from, "file:"):
				return
			case strings.HasPrefix(from, "npm:"), strings.HasPrefix(from, "patch:"): // a patched one keeps its other problems
				if _, address, ok := strings.Cut(from, "__archiveUrl="); ok {
					resolved, _ = url.QueryUnescape(address)
				}
			default:
				resolved = from
			}
		case resolved == "" && !strings.HasPrefix(wanted, "npm:") && strings.ContainsAny(wanted, ":/"):
			return // a folder of the project, like ../my-part
		}
		entries = append(entries, entry{name: name, version: exact(version), elsewhere: rc.elsewhere(name, resolved)})
	}
	err := lines(data, func(line string) {
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
		case !strings.HasPrefix(line, " ") && strings.HasSuffix(line, ":"):
			finish()
			version, resolved, resolution = "", "", ""
			first, _, _ := strings.Cut(strings.TrimSuffix(line, ":"), ", ")
			name, wanted = splitAt(strings.Trim(first, `"`))
			if other, ok := strings.CutPrefix(wanted, "npm:"); ok && !strings.ContainsAny(other[:min(1, len(other))], "^~<>=*0123456789") {
				name, _ = splitAt(other) // "short-name@npm:real-name@^1.0"
			}
		case strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "   "):
			key, value, _ := strings.Cut(strings.TrimSpace(line), " ")
			value = strings.Trim(value, `"`)
			switch strings.TrimSuffix(key, ":") {
			case "version":
				version = value
			case "resolved":
				resolved = value
			case "resolution":
				resolution = value
			}
		}
	})
	finish()
	return entries, err
}

func readPnpm(data []byte, near nearby) ([]entry, error) {
	if !bytes.Contains(data, []byte("lockfileVersion:")) {
		return nil, errFormat
	}
	rc := readNpmrc(near)
	rc.addPnpmWorkspace(near)
	var entries []entry
	inside, local := false, false
	err := lines(data, func(line string) {
		switch {
		case line == "":
		case line[0] != ' ':
			inside = line == "packages:"
		case !inside:
		case !strings.HasPrefix(line, "   ") && strings.HasSuffix(line, ":"):
			key := strings.Trim(strings.TrimSuffix(strings.TrimSpace(line), ":"), `'"`)
			key, _, _ = strings.Cut(key, "(") // packages that it was installed together with
			name, version := splitAt(strings.TrimPrefix(key, "/"))
			if m := oldPnpm.FindStringSubmatch(key); m != nil {
				name, version = m[1], m[2]
			}
			local = strings.HasPrefix(version, "file:") || strings.HasPrefix(version, "link:") || strings.HasPrefix(key, "file:")
			if local {
				return
			}
			// A version like https://codeload.github.com/… isn't from the registry, and old lists
			// have such an address as the name.
			other := exact(version) == "" || !strings.HasPrefix(name, "@") && strings.Contains(name, "/")
			entries = append(entries, entry{name: name, version: exact(version), elsewhere: other || rc.elsewhere(name, "")})
		case !local && len(entries) > 0 && (strings.HasPrefix(line, "    resolution:") || strings.HasPrefix(line, "      tarball:")):
			if m := tarball.FindStringSubmatch(line); m != nil {
				e := &entries[len(entries)-1]
				e.elsewhere = !isPublicNpm(m[1])
			}
		}
	})
	return entries, err
}

// oldPnpm is how pnpm 7 and older wrote a package: /@babel/core/7.1.0_other@1.0.0
var oldPnpm = regexp.MustCompile(`^/((?:@[^/]+/)?[^/@]+)/(\d[^_/]*)`)

var tarball = regexp.MustCompile(`tarball: '?([^\s,}']+)`)

// bunPackage is a line like "a/b": ["b@1.0.0", "", {…}. It is easier to read than the
// whole file, because that is JSON with extra commas.
var bunPackage = regexp.MustCompile(`^\s+"[^"]+": \["([^"]+)"(?:, "([^"]*)")?`)

func readBun(data []byte, near nearby) ([]entry, error) {
	_, list, ok := bytes.Cut(data, []byte(`"packages": {`))
	if !ok {
		return nil, errFormat
	}
	rc := readNpmrc(near)
	var entries []entry
	err := lines(list, func(line string) {
		m := bunPackage.FindStringSubmatch(line)
		if m == nil {
			return
		}
		name, version := splitAt(m[1])
		switch {
		case strings.HasPrefix(version, "workspace:"), strings.HasPrefix(version, "link:"), strings.HasPrefix(version, "file:"):
		case exact(version) == "":
			entries = append(entries, entry{name: name, elsewhere: true})
		default:
			entries = append(entries, entry{name: name, version: version, elsewhere: rc.elsewhere(name, m[2])})
		}
	})
	return entries, err
}

// PHP

func readComposer(data []byte, _ nearby) ([]entry, error) {
	type pkg struct {
		Name     string
		Version  string
		Registry string `json:"notification-url"`
		Dist     struct{ Type string }
	}
	var file struct {
		Packages []pkg
		Dev      []pkg `json:"packages-dev"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	if file.Packages == nil {
		return nil, errFormat
	}
	var entries []entry
	for _, p := range append(file.Packages, file.Dev...) {
		if p.Dist.Type == "path" {
			continue // a folder of the project
		}
		entries = append(entries, entry{name: p.Name, version: exact(p.Version), elsewhere: !hasHost(p.Registry, "packagist.org")})
	}
	return entries, nil
}

// Python and Rust

// tomlPackage has the simple values of one [[package]] part, by their names. Those of
// [package.source] are called "source.url".
type tomlPackage map[string]string

var tomlValue = regexp.MustCompile(`^([\w-]+) = (?:"([^"]*)"|(\{.*\}))`)

func tomlPackages(data []byte) ([]tomlPackage, error) {
	var all []tomlPackage
	before, inside := "", false
	err := lines(data, func(line string) {
		switch {
		case line == "[[package]]":
			all = append(all, tomlPackage{})
			before, inside = "", true
		case strings.HasPrefix(line, "["):
			before, inside = "source.", line == "[package.source]" && len(all) > 0
		case inside:
			if m := tomlValue.FindStringSubmatch(line); m != nil {
				all[len(all)-1][before+m[1]] = m[2] + m[3]
			}
		}
	})
	if err == nil && len(all) == 0 && !bytes.Contains(data, []byte("version = ")) && !bytes.Contains(data, []byte("lock-version")) {
		err = errFormat
	}
	return all, err
}

func readUv(data []byte, _ nearby) ([]entry, error) {
	all, err := tomlPackages(data)
	var entries []entry
	for _, p := range all {
		source := p["source"]
		if strings.HasPrefix(source, "{ registry") || strings.HasPrefix(source, "{ git") || strings.HasPrefix(source, "{ url") {
			entries = append(entries, entry{name: p["name"], version: exact(p["version"]), elsewhere: !strings.HasPrefix(source, `{ registry = "https://pypi.org/`)})
		} // otherwise it is a folder of the project
	}
	return entries, err
}

func readPoetry(data []byte, _ nearby) ([]entry, error) {
	all, err := tomlPackages(data)
	var entries []entry
	for _, p := range all {
		if p["source.type"] == "directory" {
			continue
		}
		other := p["source.type"] != "" && !isPublicPyPI(p["source.url"])
		entries = append(entries, entry{name: p["name"], version: exact(p["version"]), elsewhere: other})
	}
	return entries, err
}

func readCargo(data []byte, _ nearby) ([]entry, error) {
	all, err := tomlPackages(data)
	var entries []entry
	for _, p := range all {
		source := p["source"]
		if source == "" {
			continue // the project itself
		}
		public := source == "registry+https://github.com/rust-lang/crates.io-index" || source == "sparse+https://index.crates.io/"
		entries = append(entries, entry{name: p["name"], version: exact(p["version"]), elsewhere: !public})
	}
	return entries, err
}

var (
	// requirement is a line like: uvicorn[standard]==0.30.1 ; python_version > "3.8"
	requirement = regexp.MustCompile(`^([A-Za-z0-9][\w.-]*)\s*(?:\[[^\]]*\])?\s*(.*)$`)

	pipIndex   = regexp.MustCompile(`^(?:-i|--index-url)[\s=]*(\S+)`)
	pipInclude = regexp.MustCompile(`^(-r|--requirement|-c|--constraint)[\s=]*(\S+)`)
)

func readRequirements(data []byte, near nearby) ([]entry, error) {
	r := requirements{near: near, seen: map[string]bool{}}
	err := r.read(data, ".", true)
	for i := range r.entries {
		r.entries[i].elsewhere = r.entries[i].elsewhere || r.other
	}
	if r.other { // then the packages of the included files are private too
		for _, e := range r.found {
			e.elsewhere = true
			r.entries = append(r.entries, e)
		}
	}
	return r.entries, err
}

type requirements struct {
	near    nearby
	seen    map[string]bool // the included files
	entries []entry
	found   []entry // from included files that Read finds itself
	other   bool    // the packages come from another place than pypi.org
}

// read adds one file. Files can include others, and an option like --index-url counts for all.
func (r *requirements) read(data []byte, folder string, mine bool) error {
	var failed error
	err := lines(data, func(line string) {
		line, _, _ = strings.Cut(strings.TrimSpace(line), " #")
		if m := pipIndex.FindStringSubmatch(line); m != nil {
			r.other = r.other || !isPublicPyPI(m[1])
			return
		}
		if strings.HasPrefix(line, "--no-index") {
			r.other = true
			return
		}
		if m := pipInclude.FindStringSubmatch(line); m != nil {
			file := path.Join(folder, filepath.ToSlash(m[2]))
			if r.seen[file] {
				return
			}
			r.seen[file] = true
			more, ok := r.near.file(file)
			packages := strings.HasPrefix(m[1], "-r") || m[1] == "--requirement"
			if !ok && packages { // pip refuses this too
				failed = errFormat
				return
			}
			before := len(r.entries)
			if err := r.read(more, path.Dir(file), mine && !isRequirements(file)); err != nil {
				failed = err
			}
			if !packages { // the others only say which version, if the package is needed
				r.entries = r.entries[:before]
			}
			return
		}
		if e, ok := readRequirement(line); ok && mine {
			r.entries = append(r.entries, e)
		} else if ok {
			r.found = append(r.found, e)
		}
	})
	return cmp.Or(err, failed)
}

func readRequirement(line string) (e entry, ok bool) {
	m := requirement.FindStringSubmatch(line)
	if m == nil {
		return e, false
	}
	e.name = m[1]
	wanted, _, _ := strings.Cut(m[2], ";")
	wanted, _, _ = strings.Cut(wanted, "--hash")
	wanted = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(wanted), `\`))
	switch {
	case strings.HasPrefix(wanted, "@"):
		e.elsewhere = true
	case strings.HasPrefix(wanted, "=="):
		e.version = exact(strings.TrimSpace(strings.TrimLeft(wanted, "=")))
		if strings.Contains(e.version, ",") {
			e.version = ""
		}
	case wanted != "" && !strings.ContainsAny(wanted[:1], "<>=!~("):
		return e, false // a sentence, not a package
	}
	return e, true
}

// Go

func readGoMod(data []byte, _ nearby) ([]entry, error) {
	module := goModule.FindSubmatch(data)
	if module == nil {
		return nil, errFormat
	}
	var entries []entry
	replaced := map[string][]string{} // a module, or "module version" → what is used instead
	block := ""
	err := lines(data, func(line string) {
		line, _, _ = strings.Cut(line, "//")
		words := strings.Fields(line)
		if len(words) == 0 {
			return
		}
		switch {
		case words[0] == ")":
			block = ""
			return
		case len(words) == 2 && words[1] == "(":
			block = words[0]
			return
		case block == "":
			block = words[0]
			words = words[1:]
			defer func() { block = "" }()
		}
		switch {
		case block == "require" && len(words) == 2:
			entries = append(entries, entry{name: words[0], version: exact(words[1])})
		case block == "replace":
			if i := slices.Index(words, "=>"); i > 0 {
				replaced[strings.Join(words[:i], " ")] = words[i+1:]
			}
		}
	})
	used := entries[:0]
	for _, e := range entries {
		instead, ok := replaced[e.name+" "+e.version]
		if !ok {
			instead, ok = replaced[e.name]
		}
		switch {
		case ok && len(instead) == 1:
			continue // a folder on this computer
		case ok && len(instead) == 2:
			e.name, e.version = instead[0], exact(instead[1])
		}
		e.elsewhere = isPrivateGo(e.name)
		used = append(used, e)
	}
	return append(used, entry{name: strings.Trim(string(module[1]), `"`), own: true}), err
}

var (
	goModule  = regexp.MustCompile(`(?m)^module\s+(\S+)`)
	goVersion = regexp.MustCompile(`(?m)^go\s+1\.(\d+)`)
)

// hasIndirect reports whether a go.mod also has the modules that other modules need. That is
// so since Go 1.17.
func hasIndirect(data []byte) bool {
	m := goVersion.FindSubmatch(data)
	if m == nil {
		return !bytes.Contains(data, []byte("require")) // nothing is missing
	}
	minor, _ := strconv.Atoi(string(m[1]))
	return minor >= 17 || !bytes.Contains(data, []byte("require"))
}
