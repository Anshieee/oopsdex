package packages

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"
)

// alone hides the settings of the person who runs the tests. It returns an empty home folder.
func alone(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"HOME", "USERPROFILE", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(name, dir)
	}
	for _, name := range []string{"NPM_CONFIG_USERCONFIG", "GOPRIVATE"} {
		t.Setenv(name, "")
	}
	t.Setenv("GOENV", filepath.Join(dir, "goenv"))
	return dir
}

func names(list []Package) string {
	var all []string
	for _, p := range list {
		all = append(all, p.Name+" "+p.Version)
	}
	slices.Sort(all)
	return strings.Join(all, ", ")
}

const (
	pnpmLock = "lockfileVersion: '9.0'\n\npackages:\n\n  '@company/secret@1.0.0':\n    resolution: {integrity: sha512-a}\n\n  lodash@4.17.15:\n    resolution: {integrity: sha512-b}\n"
	yarnLock = "__metadata:\n  version: 8\n\n\"@company/secret@npm:^1.0.0\":\n  version: 1.0.0\n  resolution: \"@company/secret@npm:1.0.0\"\n\n\"lodash@npm:^4.0.0\":\n  version: 4.17.15\n  resolution: \"lodash@npm:4.17.15\"\n"
)

// TestPrivateNames has ways to use a private registry that the list itself doesn't show.
// Every "secret" must stay on this computer.
func TestPrivateNames(t *testing.T) {
	for _, tt := range []struct {
		name      string
		files     map[string]string
		home      map[string]string
		folder    string // the one that is checked, if it isn't the whole project
		want      string
		elsewhere int
	}{
		{name: "nothing private", files: map[string]string{"pnpm-lock.yaml": pnpmLock}, want: "@company/secret 1.0.0, lodash 4.17.15"},
		{name: "scope in .npmrc",
			files: map[string]string{"pnpm-lock.yaml": pnpmLock, ".npmrc": "@company:registry=https://npm.company.example/\n//npm.company.example/:_authToken=${TOKEN}\n"},
			want:  "lodash 4.17.15", elsewhere: 1},
		{name: "in a folder above",
			files:  map[string]string{"apps/shop/pnpm-lock.yaml": pnpmLock, ".npmrc": "@company:registry = \"https://npm.company.example/\"\r\n"},
			folder: "apps/shop", want: "lodash 4.17.15", elsewhere: 1},
		{name: "in the home folder",
			files: map[string]string{"pnpm-lock.yaml": pnpmLock}, home: map[string]string{".npmrc": "@company:registry=https://npm.company.example/"},
			want: "lodash 4.17.15", elsewhere: 1},
		{name: "the nearest one wins",
			files: map[string]string{"pnpm-lock.yaml": pnpmLock, ".npmrc": "registry=https://registry.npmjs.org/"},
			home:  map[string]string{".npmrc": "registry=https://npm.company.example/"},
			want:  "@company/secret 1.0.0, lodash 4.17.15"},
		{name: "everything from a private registry",
			files:     map[string]string{"pnpm-lock.yaml": pnpmLock, ".npmrc": "registry=https://npm.company.example/"},
			elsewhere: 2},
		{name: "pnpm-workspace.yaml",
			files:  map[string]string{"apps/shop/pnpm-lock.yaml": pnpmLock, "pnpm-workspace.yaml": "packages:\n  - apps/*\nregistries:\n  default: https://registry.npmjs.org/\n  \"@company\": https://npm.company.example/ # ours\n"},
			folder: "apps/shop", want: "lodash 4.17.15", elsewhere: 1},
		{name: ".yarnrc.yml",
			files: map[string]string{"yarn.lock": yarnLock, ".yarnrc.yml": "nodeLinker: node-modules\n\nnpmScopes:\n  \"company\":\n    npmAlwaysAuth: true\n    npmRegistryServer: \"https://npm.company.example\"\n"},
			want:  "lodash 4.17.15", elsewhere: 1},
		{name: ".yarnrc.yml for everything",
			files:     map[string]string{"yarn.lock": yarnLock, ".yarnrc.yml": "npmRegistryServer: ${REGISTRY}\n"},
			elsewhere: 2},
		{name: "Yarn 4 doesn't use .npmrc",
			files: map[string]string{"yarn.lock": yarnLock, ".npmrc": "registry=https://npm.company.example/"},
			want:  "@company/secret 1.0.0, lodash 4.17.15"},
		{name: "inside a private npm package",
			files: map[string]string{"package-lock.json": `{"lockfileVersion": 3, "packages": {
				"node_modules/@company/x": {"version": "1.0.0", "resolved": "https://npm.company.example/x.tgz"},
				"node_modules/@company/x/node_modules/secret": {"version": "1.0.0", "inBundle": true},
				"node_modules/@company/x/node_modules/secret/node_modules/secret-too": {"version": "1.0.0", "inBundle": true},
				"node_modules/npm": {"version": "10.0.0", "resolved": "https://registry.npmjs.org/npm/-/npm-10.0.0.tgz"},
				"node_modules/npm/node_modules/tar": {"version": "6.0.0", "inBundle": true},
				"node_modules/lost": {"version": "1.0.0", "inBundle": true}}}`},
			want: "lost 1.0.0, npm 10.0.0, tar 6.0.0", elsewhere: 3},
		{name: "old pnpm",
			files: map[string]string{"pnpm-lock.yaml": "lockfileVersion: 5.4\n\npackages:\n\n  /@company/secret/1.0.0:\n    resolution:\n      integrity: sha512-a\n      tarball: https://npm.company.example/secret.tgz\n    dev: false\n\n" +
				"  /lodash/4.17.15:\n    dev: false\n\n  file+++home+me+secret.git/abc_react@17.0.2:\n    resolution: {repo: file:///home/me/secret.git, type: git}\n    name: secret\n"},
			want: "lodash 4.17.15", elsewhere: 2},
		{name: "folders in Yarn 1",
			files: map[string]string{"yarn.lock": "# yarn lockfile v1\n\n\"secret@file:./libs/secret\":\n  version \"1.4.0\"\n\nsecret2@../secret2:\n  version \"1.0.0\"\n\n\"secret3@link:./x\":\n  version \"0.0.0\"\n  uid \"\"\n\nlodash@^4:\n  version \"4.17.15\"\n"},
			want:  "lodash 4.17.15"},
		{name: "private only in uv.lock",
			files: map[string]string{
				"uv.lock":          "version = 1\n\n[[package]]\nname = \"secret\"\nversion = \"1.0.0\"\nsource = { registry = \"https://pypi.company.example/simple\" }\n",
				"requirements.txt": "secret==1.0.0\njinja2==3.1.0\n"},
			want: "jinja2 3.1.0", elsewhere: 1},
		{name: "a fork in one list, the public one in another",
			files: map[string]string{
				"a/package-lock.json": `{"lockfileVersion": 3, "packages": {"node_modules/lodash": {"version": "9.0.0", "resolved": "git+ssh://git@github.com/me/lodash.git#abc"}}}`,
				"b/package-lock.json": npmLodash},
			want: "lodash 4.17.15", elsewhere: 1},
		{name: "the index is in the included file",
			files: map[string]string{"requirements/base.txt": "--index-url https://pypi.company.example/simple\ndjango==3.2.0\n", "requirements/dev.txt": "-r base.txt\nsecret==1.0.0\n"},
			want:  "", elsewhere: 2},
		{name: "the index is in the file that includes",
			files: map[string]string{"requirements/base.txt": "secret==1.0.0\n", "requirements/dev.txt": "-ihttps://pypi.company.example/simple\n-r base.txt\n"},
			want:  "", elsewhere: 1},
		{name: "no index", files: map[string]string{"requirements.txt": "--no-index\n--find-links https://wheels.company.example/\nsecret==1.0.0\n"}, elsewhere: 1},
		{name: "a tab", files: map[string]string{"requirements.txt": "--index-url\thttps://pypi.company.example/simple\nsecret==1.0.0\n"}, elsewhere: 1},
		{name: "GOPRIVATE",
			files: map[string]string{"go.mod": "module x\n\ngo 1.24\n\nrequire (\n\tgit.company.example/team/secret v1.0.0\n\tgit.company.example/team/deep/secret/v2 v2.0.0\n\tgithub.com/company/secret v1.0.0\n\tgithub.com/company-public/x v1.0.0\n)\n"},
			home:  map[string]string{"goenv": "GOFLAGS=-mod=mod\nGOPRIVATE=*.company.example, github.com/company/\n"},
			want:  "github.com/company-public/x v1.0.0", elsewhere: 3},
		{name: "the project's own Go modules",
			files: map[string]string{"shop/go.mod": "module git.company.example/shop\n\ngo 1.24\n\nrequire git.company.example/ledger v1.0.0\nrequire github.com/a/b v1.0.0\n", "ledger/go.mod": "module git.company.example/ledger\n\ngo 1.24\n"},
			want:  "github.com/a/b v1.0.0"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := alone(t)
			for name, text := range tt.home {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			list, err := Read(filepath.Join(write(t, tt.files), filepath.FromSlash(tt.folder)))
			if err != nil || len(list.Unread) > 0 {
				t.Fatalf("error %v, couldn't read %v", err, list.Unread)
			}
			if got := names(list.Packages); got != tt.want || list.Elsewhere != tt.elsewhere {
				t.Errorf("got %q and %d from another place, want %q and %d", got, list.Elsewhere, tt.want, tt.elsewhere)
			}
		})
	}
}

func TestNpmUserconfig(t *testing.T) {
	file := filepath.Join(alone(t), "other-name")
	if err := os.WriteFile(file, []byte("@company:registry=https://npm.company.example/"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NPM_CONFIG_USERCONFIG", file)
	list, err := Read(write(t, map[string]string{"pnpm-lock.yaml": pnpmLock}))
	if err != nil || names(list.Packages) != "lodash 4.17.15" {
		t.Errorf("error %v, got %s", err, names(list.Packages))
	}
}

// Windows writes text in other ways. A list must never be skipped because of that.
func TestEncodings(t *testing.T) {
	alone(t)
	const text = "Django==3.2.0\r\nJinja2==3.1.0\r\n"
	wide := func(order binary.AppendByteOrder, mark string) string {
		data := []byte(mark)
		for _, unit := range utf16.Encode([]rune(text)) {
			data = order.AppendUint16(data, unit)
		}
		return string(data)
	}
	for name, data := range map[string]string{
		"UTF-8 with a mark":     "\xef\xbb\xbf" + text,
		"UTF-16, PowerShell":    wide(binary.LittleEndian, "\xff\xfe"),
		"UTF-16, the other way": wide(binary.BigEndian, "\xfe\xff"),
	} {
		list, err := Read(write(t, map[string]string{"requirements.txt": data}))
		if got := names(list.Packages); err != nil || got != "django 3.2.0, jinja2 3.1.0" {
			t.Errorf("%s: error %v, got %q", name, err, got)
		}
	}
}

func TestSettingsAreFiles(t *testing.T) {
	alone(t)
	dir := write(t, map[string]string{"pnpm-lock.yaml": pnpmLock})
	if err := os.Mkdir(filepath.Join(dir, ".npmrc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if list, err := Read(dir); err != nil || len(list.Packages) != 2 {
		t.Errorf("a folder called .npmrc: error %v, got %s", err, names(list.Packages))
	}
	if _, err := os.Stat("/dev/zero"); err != nil {
		t.Skip("this system has no /dev/zero")
	}
	dir = write(t, map[string]string{"pnpm-lock.yaml": pnpmLock})
	if err := os.Symlink("/dev/zero", filepath.Join(dir, ".npmrc")); err != nil {
		t.Skip(err)
	}
	if list, err := Read(dir); err != nil || len(list.Packages) != 2 {
		t.Errorf("a link that never ends: error %v, got %s", err, names(list.Packages))
	}
}

func TestIncludedRequirements(t *testing.T) {
	alone(t)
	list, err := Read(write(t, map[string]string{
		"requirements.txt":     "-r deploy/common.txt\n-c limits.txt\n--requirement=requirements-dev.txt\nis-odd==1.0\n",
		"deploy/common.txt":    "-r more.txt\n-r ../requirements.txt\nDjango==3.2.0\n",
		"deploy/more.txt":      "-r more.txt\nJinja2==3.1.0\n",
		"requirements-dev.txt": "pytest==7.0.0\n",
		"limits.txt":           "not-installed==1.0\n",
	}))
	if err != nil || names(list.Packages) != "django 3.2.0, is-odd 1.0, jinja2 3.1.0, pytest 7.0.0" {
		t.Errorf("error %v, got %s", err, names(list.Packages))
	}
	for _, p := range list.Packages {
		if len(p.Files) != 1 || (p.Name == "pytest") != (p.Files[0] == "requirements-dev.txt") {
			t.Errorf("%s is in %v", p.Name, p.Files)
		}
	}
	list, err = Read(write(t, map[string]string{"requirements.txt": "-r missing.txt\nflask==1.0\n"}))
	if err != nil || len(list.Unread) != 1 {
		t.Errorf("an included file is missing: error %v, %+v", err, list)
	}
}

func TestOldGoMod(t *testing.T) {
	alone(t)
	for text, direct := range map[string]bool{
		"module x\n\ngo 1.16\n\nrequire github.com/a/b v1.0.0\n": true,
		"module x\n\nrequire github.com/a/b v1.0.0\n":            true,
		"module x\n\ngo 1.17\n\nrequire github.com/a/b v1.0.0\n": false,
		"module x\n\ngo 1.24.3\n":                                false,
		"module x\n":                                             false,
	} {
		list, err := Read(write(t, map[string]string{"go.mod": text}))
		if err != nil || (len(list.Direct) > 0) != direct {
			t.Errorf("%q: error %v, only direct %v", text, err, list.Direct)
		}
	}
}

func TestUpdate(t *testing.T) {
	p := Package{Ecosystem: "crates.io", Name: "smallvec", Version: "0.6.13"}
	for file, want := range map[string]string{
		"Cargo.lock":                 "cargo update -p smallvec@0.6.13",
		"frontend/package-lock.json": "in frontend: npm update smallvec",
		"yarn.lock":                  "delete the part of smallvec in yarn.lock, then run: yarn install",
	} {
		if got := p.Update(file); got != want {
			t.Errorf("%s: got %q, want %q", file, got, want)
		}
	}
}

// Broken lists must give an error or nothing, but never stop the program.
func TestHostileLists(t *testing.T) {
	alone(t)
	for _, name := range []string{"package-lock.json", "yarn.lock", "pnpm-lock.yaml", "bun.lock", "composer.lock",
		"requirements.txt", "uv.lock", "poetry.lock", "go.mod", "Cargo.lock"} {
		for i, text := range []string{
			"", "\x00", "\n\n:\n  :\n", "@", "/", "module\n", "module x\nreplace =>\nrequire\n)\n(\n",
			"lockfileVersion: 9\npackages:\n  :\n  '':\n  @:\n  /:\n  /@:\n  '(':\n    resolution: {tarball: }\n",
			"# yarn lockfile v1\n:\n\"\":\n@:\n\"@\":\n  version\n  resolved\n",
			"__metadata:\n\n:\n  resolution: \"@\"\n\"x\":\n  resolution:\n",
			"\"packages\": {\n  \"\": [\"\"\n  \"a\": [\"@\", \"\"\n",
			"[[package]]\n[package.source]\nname = \n[[package]]\n = \"\"\nversion = \"\"\n",
			`{"lockfileVersion": 1, "packages": {"node_modules/": {"inBundle": true}, "/node_modules/a": {"inBundle": true}}, "dependencies": {"": {}}}`,
			`{"packages": [{}], "packages-dev": [{}]}`,
			strings.Repeat("[", 100000),
			fmt.Sprintf(`{"lockfileVersion": 1, "dependencies": {"a": %s{}%s}}`, strings.Repeat(`{"dependencies": {"a": `, 2000), strings.Repeat("}}", 2000)),
		} {
			list, err := Read(write(t, map[string]string{name: text}))
			if err != nil {
				t.Errorf("%s, text %d: %v", name, i, err)
			}
			for _, p := range list.Packages {
				if p.Name == "" || p.Version == "" {
					t.Errorf("%s, text %d: a package without a name or version: %+v", name, i, p)
				}
			}
		}
	}
}
