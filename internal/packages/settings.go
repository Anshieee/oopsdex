package packages

import (
	"bytes"
	"encoding/binary"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf16"
)

// Some lists don't say where a package comes from. Then the settings of the package manager
// do. The name of a private package can be a secret, so this decides what is never sent.

// nearby reads files around a list.
type nearby struct{ folder string }

// file returns a file by its name relative to the list. ok is false if there is none.
func (n nearby) file(name string) (data []byte, ok bool) {
	return readRegular(filepath.Join(n.folder, filepath.FromSlash(name)))
}

// settings joins all settings files with this name that count for the folder: first the one
// of the user, then those of the folders above, then its own. So the last line wins.
func (n nearby) settings(name, users string) []byte {
	files := []string{}
	folder, err := filepath.Abs(n.folder)
	for err == nil {
		files = append(files, filepath.Join(folder, name))
		up := filepath.Dir(folder)
		if up == folder {
			break
		}
		folder = up
	}
	if users != "" {
		files = append(files, users)
	}
	slices.Reverse(files)
	var all []byte
	for _, file := range files {
		if data, ok := readRegular(file); ok {
			all = append(append(all, data...), '\n')
		}
	}
	return all
}

// readRegular doesn't read devices or huge files: a project from the internet can have a
// link with the name .npmrc that leads to /dev/zero.
func readRegular(file string) ([]byte, bool) {
	info, err := os.Stat(file)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxFile {
		return nil, false
	}
	data, err := os.ReadFile(file)
	return decode(data), err == nil
}

// decode turns UTF-16 into UTF-8. Windows PowerShell writes it for "pip freeze > requirements.txt".
func decode(data []byte) []byte {
	var order binary.ByteOrder = binary.LittleEndian
	switch {
	case bytes.HasPrefix(data, []byte("\xff\xfe")):
	case bytes.HasPrefix(data, []byte("\xfe\xff")):
		order = binary.BigEndian
	default:
		return bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	}
	units := make([]uint16, 0, len(data)/2)
	for i := 2; i+1 < len(data); i += 2 {
		units = append(units, order.Uint16(data[i:]))
	}
	return []byte(string(utf16.Decode(units)))
}

func home(name string) string {
	dir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, name)
}

// hasHost reports whether an address is on one of these computers.
func hasHost(address string, hosts ...string) bool {
	u, err := url.Parse(strings.TrimSpace(address))
	return err == nil && slices.Contains(hosts, u.Hostname())
}

// isPublicNpm: these have only packages that everybody can see.
func isPublicNpm(address string) bool {
	return hasHost(address, "registry.npmjs.org", "registry.yarnpkg.com", "registry.npmmirror.com", "registry.npm.taobao.org")
}

func isPublicPyPI(address string) bool {
	return hasHost(address, "pypi.org", "pypi.python.org")
}

// registries says which JavaScript packages come from a private registry.
type registries struct {
	other  bool            // the usual registry is another one
	scopes map[string]bool // whether the one of a scope, like @company, is another one
}

func (r *registries) set(scope, address string) {
	private := !isPublicNpm(address)
	if scope == "" || scope == "default" {
		r.other = private
		return
	}
	if r.scopes == nil {
		r.scopes = map[string]bool{}
	}
	r.scopes["@"+strings.TrimPrefix(scope, "@")] = private
}

// elsewhere judges a package by the address in the list. It can be empty.
func (r registries) elsewhere(name, address string) bool {
	if address != "" {
		return !isPublicNpm(address)
	}
	scope, _, _ := strings.Cut(name, "/")
	if private, ok := r.scopes[scope]; ok {
		return private
	}
	return r.other
}

// readNpmrc reads the settings of npm, which pnpm and Bun use too:
// @company:registry=https://npm.company.example/
func readNpmrc(near nearby) registries {
	users := os.Getenv("NPM_CONFIG_USERCONFIG")
	if users == "" {
		users = home(".npmrc")
	}
	var r registries
	lines(near.settings(".npmrc", users), func(line string) {
		key, value, _ := strings.Cut(line, "=")
		key, value = strings.TrimSpace(key), strings.Trim(strings.TrimSpace(value), `"'`)
		if key == "registry" {
			r.set("", value)
		} else if scope, ok := strings.CutSuffix(key, ":registry"); ok {
			r.set(scope, value)
		}
	})
	return r
}

// readYarnrc reads the settings of Yarn 2 and newer. They are in YAML:
//
//	npmScopes:
//	  company:
//	    npmRegistryServer: "https://npm.company.example"
func readYarnrc(near nearby) registries {
	var r registries
	part, scope := "", ""
	yamlLines(near.settings(".yarnrc.yml", home(".yarnrc.yml")), func(indent int, key, value string) {
		switch {
		case indent == 0:
			part, scope = key, ""
			if key == "npmRegistryServer" {
				r.set("", value)
			}
		case part != "npmScopes":
		case value == "":
			scope = key
		case key == "npmRegistryServer" && scope != "":
			r.set(scope, value)
		}
	})
	return r
}

// addPnpmWorkspace reads the registries of pnpm-workspace.yaml, where new versions have them.
func (r *registries) addPnpmWorkspace(near nearby) {
	part := ""
	yamlLines(near.settings("pnpm-workspace.yaml", ""), func(indent int, key, value string) {
		if indent == 0 {
			part = key
		} else if part == "registries" {
			r.set(key, value)
		}
	})
}

// yamlLines reads the simple YAML of settings: one key and one value on each line.
func yamlLines(data []byte, do func(indent int, key, value string)) {
	lines(data, func(line string) {
		text := strings.TrimLeft(line, " ")
		if text == "" || text[0] == '#' || text[0] == '-' {
			return
		}
		var key, value string
		if q := text[0]; q == '"' || q == '\'' { // the key can contain a colon
			end := strings.IndexByte(text[1:], q) + 1
			key, value = text[1:max(1, end)], strings.TrimPrefix(text[end+1:], ":")
		} else {
			key, value, _ = strings.Cut(text, ":")
		}
		value, _, _ = strings.Cut(value, " #")
		do(len(line)-len(text), key, strings.Trim(strings.TrimSpace(value), `"'`))
	})
}

// isPrivateGo reports whether the user told Go that a module is private. Go itself then never
// asks public servers about it.
func isPrivateGo(module string) bool {
	for pattern := range strings.SplitSeq(goPrivate(), ",") {
		pattern = strings.TrimSuffix(strings.TrimSpace(pattern), "/")
		if pattern == "" {
			continue
		}
		// git.company.example/* also means every folder below.
		parts := strings.SplitN(module, "/", strings.Count(pattern, "/")+2)
		start := strings.Join(parts[:min(len(parts), strings.Count(pattern, "/")+1)], "/")
		if ok, _ := path.Match(pattern, start); ok {
			return true
		}
	}
	return false
}

// goPrivate returns the setting GOPRIVATE, which "go env -w" writes into a file.
func goPrivate() string {
	if value := os.Getenv("GOPRIVATE"); value != "" {
		return value
	}
	file := os.Getenv("GOENV")
	if file == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return ""
		}
		file = filepath.Join(dir, "go", "env")
	}
	private := ""
	data, _ := readRegular(file)
	lines(data, func(line string) {
		if value, ok := strings.CutPrefix(line, "GOPRIVATE="); ok {
			private = value
		}
	})
	return private
}
