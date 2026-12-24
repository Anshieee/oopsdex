package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/packages"
)

// checkPackages runs "oopsdex packages" in a project with these files. OSV.dev knows one
// problem of lodash, and that evil is made to attack people.
func checkPackages(t *testing.T, files map[string]string, args ...string) (code int, stdout, stderr string, asked int) {
	t.Helper()
	osv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		body, _ := io.ReadAll(r.Body)
		if r.URL.Path == "/v1/querybatch" {
			var question struct{ Queries []json.RawMessage }
			json.Unmarshal(body, &question)
			var results []string
			for _, q := range question.Queries {
				if strings.Contains(string(q), "lodash") || strings.Contains(string(q), "evil") {
					results = append(results, `{"vulns": [{"id": "X"}]}`)
				} else {
					results = append(results, "{}")
				}
			}
			fmt.Fprintf(w, `{"results": [%s]}`, strings.Join(results, ","))
			return
		}
		if strings.Contains(string(body), "evil") {
			fmt.Fprint(w, `{"vulns": [{"id": "MAL-1", "summary": "Malicious code in evil"}]}`)
			return
		}
		fmt.Fprint(w, `{"vulns": [{"id": "GHSA-1", "summary": "Command \u001b[31mInjection <b>", "database_specific": {"severity": "HIGH"},
			"affected": [{"package": {"name": "lodash", "ecosystem": "npm"}, "ranges": [{"type": "SEMVER", "events": [{"introduced": "0"}, {"fixed": "4.17.21"}]}]}]}]}`)
	}))
	defer osv.Close()
	// The settings of the person who runs the tests must not matter.
	for _, name := range []string{"HOME", "USERPROFILE", "NPM_CONFIG_USERCONFIG"} {
		t.Setenv(name, t.TempDir())
	}
	dir := t.TempDir()
	for name, text := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	app := App{Advisories: packages.Sources{OSV: osv.URL, Packagist: osv.URL}, Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut}
	code = app.Run(append([]string{"packages", dir}, args...))
	return code, out.String(), errOut.String(), asked
}

func npmLock(packages ...string) string {
	var list []string
	for _, p := range packages {
		name, version, _ := strings.Cut(p, " ")
		list = append(list, fmt.Sprintf(`"node_modules/%s": {"version": %q}`, name, version))
	}
	return fmt.Sprintf(`{"lockfileVersion": 3, "packages": {%s}}`, strings.Join(list, ", "))
}

func TestPackages(t *testing.T) {
	code, out, errOut, _ := checkPackages(t, map[string]string{"package-lock.json": npmLock("lodash 4.17.15", "fine 1.0.0")})
	if code != exitProblem || errOut != "" {
		t.Errorf("exit code %d, error %q", code, errOut)
	}
	for _, want := range []string{
		"Found 1 list of packages: package-lock.json\n",
		"Asking OSV.dev about 2 packages. It gets the names and versions, and nothing else.\n",
		"⚠️  lodash 4.17.15: 1 known security problem\n",
		"high      Command ?[31mInjection <b>\n",
		"https://osv.dev/vulnerability/GHSA-1\n",
		"Update to 4.17.21 or newer:\n     npm update lodash\n",
		"1 known security problem in 1 of 2 packages.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is missing in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\x1b") {
		t.Error("a title can control the terminal")
	}

	code, out, _, _ = checkPackages(t, map[string]string{"package-lock.json": npmLock("evil 1.0.0")})
	if code != exitProblem || !strings.Contains(out, "Remove it now.") || strings.Contains(out, "Update to") {
		t.Errorf("a package that attacks people: exit code %d\n%s", code, out)
	}

	code, out, _, _ = checkPackages(t, map[string]string{"package-lock.json": npmLock("fine 1.0.0")})
	if code != exitOK || !strings.Contains(out, "No known security problems in 1 package. That doesn't prove") {
		t.Errorf("no problems: exit code %d\n%s", code, out)
	}
}

func TestPackagesJSON(t *testing.T) {
	_, out, errOut, _ := checkPackages(t, map[string]string{"package-lock.json": npmLock("lodash 4.17.15")}, "--json")
	var list []jsonPackageProblem
	if err := json.Unmarshal([]byte(out), &list); err != nil || len(list) != 1 {
		t.Fatalf("error %v in:\n%s", err, out)
	}
	if p := list[0]; p.Package != "lodash" || p.Severity != "high" || p.FixedIn != "4.17.21" || p.UpdateTo != "4.17.21" || p.Files[0] != "package-lock.json" {
		t.Errorf("got %+v", p)
	}
	if !strings.Contains(errOut, "Asking OSV.dev about 1 package.") {
		t.Errorf("with --json too, people should know what is sent: %q", errOut)
	}
	code, out, _, _ := checkPackages(t, map[string]string{"package-lock.json": npmLock("fine 1.0.0")}, "--json")
	if code != exitOK || strings.TrimSpace(out) != "[]" {
		t.Errorf("no problems: exit code %d, %q", code, out)
	}
}

// In CI, something that wasn't checked must not look like success.
func TestPackagesNotChecked(t *testing.T) {
	for _, tt := range []struct {
		name  string
		files map[string]string
		want  string
		asks  bool
	}{
		{"no list", map[string]string{"package.json": "{}"}, "so nothing was checked. Oopsdex reads package-lock.json", false},
		{"no versions", map[string]string{"requirements.txt": "flask\n"}, "nothing was checked, because the lists have no exact versions", false},
		{"no packages", map[string]string{"go.mod": "module x\n"}, "nothing was checked, because there is no public package", false},
		{"only private ones", map[string]string{".npmrc": "registry=https://npm.company.example/", "package-lock.json": npmLock("secret 1.0.0")}, "nothing was checked, because there is no public package", false},
		{"only a broken list", map[string]string{"package-lock.json": "<<<<<<<"}, "couldn't read package-lock.json. Nothing was checked", false},
		{"one broken list", map[string]string{"package-lock.json": npmLock("fine 1.0.0"), "yarn.lock": "<<<<<<<"}, "couldn't read yarn.lock. It wasn't checked", true},
	} {
		code, out, errOut, asked := checkPackages(t, tt.files)
		if code != exitFailure || !strings.Contains(errOut, tt.want) || (asked > 0) != tt.asks {
			t.Errorf("%s: exit code %d, asked %d times\n%s%s", tt.name, code, asked, out, errOut)
		}
	}
	for _, option := range []string{"", "--json"} {
		args := strings.Fields(option)
		code, _, errOut, _ := checkPackages(t, map[string]string{"package-lock.json": npmLock("lodash 4.17.15"), "sub/yarn.lock": ""}, args...)
		if code != exitProblem || strings.Count(errOut, "couldn't read sub/yarn.lock") != 1 {
			t.Errorf("problems and a broken list %s: exit code %d, %q", option, code, errOut)
		}
	}
	code, _, errOut, asked := checkPackages(t, map[string]string{"package-lock.json": npmLock("fine 1.0.0")}, "--fix")
	if code != exitFailure || errOut == "" || asked > 0 {
		t.Errorf("unknown option: exit code %d, asked %d times, %q", code, asked, errOut)
	}
}

func TestShorten(t *testing.T) {
	for _, tt := range []struct{ text, want string }{
		{"short", "short"},
		{"exactly ten", "exactly …"},
		{"one two, three", "one two …"},
		{"ééééééééééééé", "éééééééééé …"},
	} {
		if got := shorten(tt.text, 10); got != tt.want {
			t.Errorf("%q: got %q, want %q", tt.text, got, tt.want)
		}
	}
}

func TestPackageFix(t *testing.T) {
	r := packages.Result{
		Package:  packages.Package{Name: "x", Version: "1.0.0", Files: []string{"package-lock.json", "b/yarn.lock", "c/bun.lock", "d/bun.lock", "e/bun.lock"}},
		Problems: []packages.Problem{{ID: "GHSA-1"}},
	}
	for _, tt := range []struct {
		updateTo, above string
		noFix           int
		want            string
	}{
		{"1.2.0", "", 0, "Update to 1.2.0 or newer:|npm update x|in b: delete the part of x in yarn.lock, then run: yarn install|in c: bun update x|and the same for 2 more lists"},
		{"2.0.0", "", 1, "Update to 2.0.0 or newer. That is a big step, so read first what changed.|For 1 of the problems, no fixed version is known. Look at the links."},
		{"", "", 1, "No fixed version is known. Look at the links, or use another package."},
		{"1.2.0", "2.0.0", 1, "Versions up to 2.0.0 have a problem. If there is a newer one, update to it.|That is a big step, so read first what changed.|If there is none, look at the links, or use another package."},
	} {
		r.UpdateTo, r.Above, r.NoFix = tt.updateTo, tt.above, tt.noFix
		if got := strings.Join(packageFix(r), "|"); got != tt.want {
			t.Errorf("got  %s\nwant %s", got, tt.want)
		}
	}
	var out bytes.Buffer
	if err := printPackagesJSON(&out, []packages.Result{r}); err != nil || !strings.Contains(out.String(), `"newer_than": "2.0.0"`) || strings.Contains(out.String(), "update_to") {
		t.Errorf("tools should get newer_than and not update_to: %v\n%s", err, out.String())
	}
}
