package check

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// writeProject writes files to a new folder and returns its path.
func writeProject(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func find(t *testing.T, root string) (Report, []string) {
	t.Helper()
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	report, err := Project(root, checks)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, f := range report.Findings {
		for _, p := range f.Places {
			files = append(files, p.File)
		}
	}
	slices.Sort(files)
	return report, files
}

const unsafeGo = "package main\n\nvar q = fmt.Sprintf(\"SELECT * FROM users WHERE id = %s\", id)\n"

func TestProjectSkipsWhatIsNotYourCode(t *testing.T) {
	_, files := find(t, writeProject(t, map[string]string{
		"main.go":                       unsafeGo,
		"internal/storage/user.go":      unsafeGo,
		"vendor/x/x.go":                 unsafeGo,
		"node_modules/x/x.js":           "eval(code)",
		"main_test.go":                  unsafeGo,
		"tests/helper.go":               unsafeGo,
		"notes.txt":                     unsafeGo,
		"public/app.min.js":             "eval(code)",
		"storage/framework/views/a.php": `<?php DB::select("$x");`,
		"huge.go":                       unsafeGo + strings.Repeat("// long\n", 1<<17),
	}))
	if want := []string{"internal/storage/user.go", "main.go"}; !slices.Equal(files, want) {
		t.Errorf("found problems in %v, want %v", files, want)
	}
}

func TestProjectPlace(t *testing.T) {
	report, _ := find(t, writeProject(t, map[string]string{"a/main.go": unsafeGo}))
	if len(report.Findings) != 1 || report.Files != 1 {
		t.Fatalf("got %+v", report)
	}
	f := report.Findings[0]
	want := Place{File: "a/main.go", Line: 3, Text: `var q = fmt.Sprintf("SELECT * FROM users WHERE id = %s", id)`}
	if f.Check.ID != "security/go/sql-injection" || len(f.Places) != 1 || f.Places[0] != want {
		t.Errorf("got %s %+v", f.Check.ID, f.Places)
	}
}

func TestCommentsAndIgnore(t *testing.T) {
	for name, tt := range map[string]struct {
		code  string
		found bool
	}{
		"code":                  {"eval(code)", true},
		"switched off":          {"// eval(code)", false},
		"ignored on the line":   {"eval(code) // oopsdex:ignore our own file", false},
		"ignored on line above": {"// oopsdex:ignore our own file\neval(code)", false},
		"ignored further above": {"// oopsdex:ignore our own file\nrun()\neval(code)", true},
	} {
		_, files := find(t, writeProject(t, map[string]string{"a.js": tt.code}))
		if found := len(files) > 0; found != tt.found {
			t.Errorf("%s: found = %v, want %v", name, found, tt.found)
		}
	}
}

// TestLanguages checks that a file in the handbook is enough to add a language.
func TestLanguages(t *testing.T) {
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	cobol := handbook.Check{ID: "security/cobol/sql-injection", Files: []string{"*.cbl"}}
	php := handbook.Check{ID: "security/php/laravel/mass-assignment", Files: []string{"*.php"}}

	text := Languages(append(checks, cobol))
	for _, want := range []string{"JavaScript, TypeScript, ", "PHP", "Python", "Go", "Rust", " and Cobol"} {
		if strings.Count(text, want) != 1 {
			t.Errorf("%q must have %q once", text, want)
		}
	}
	for want, checks := range map[string][]handbook.Check{
		"":              nil,
		"Cobol":         {cobol, cobol},
		"Cobol and PHP": {cobol, php},
	} {
		if got := Languages(checks); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestProjectMissingFolder(t *testing.T) {
	if _, err := Project(filepath.Join(t.TempDir(), "nope"), nil); err == nil {
		t.Error("a missing folder must be an error")
	}
}

func TestSecrets(t *testing.T) {
	const key = "AKIA0123456789ABCDEF"
	report, files := find(t, writeProject(t, map[string]string{
		".git/HEAD":           "",
		".gitignore":          "/.env\n*.key\n",
		".env":                "DB_PASSWORD=Winter2024",
		"api/.env":            "DB_PASSWORD=Winter2024", // Git doesn't ignore this one
		"server.key":          "-----BEGIN PRIVATE KEY-----",
		"deploy/server.pem":   "-----BEGIN PRIVATE KEY-----",
		"config.yml":          "access: " + key,
		"src/a.js":            "// const old = '" + key + "';", // comments leak too
		"src/b.js":            "const s3 = { accessKeyId: '" + key + "', secretAccessKey: 'wJalrXUtnFEMI/K7MDENG' };",
		"src/c.js":            "const id = '" + key + "'; // oopsdex:ignore made up for the tests",
		"photo.jpg":           "\x00\x01 " + key,
		"node_modules/x/a.js": key,
	}))
	if want := []string{"api/.env", "config.yml", "deploy/server.pem", "src/a.js", "src/b.js"}; !slices.Equal(files, want) {
		t.Errorf("found secrets in %v, want %v", files, want)
	}
	for _, f := range report.Findings {
		for _, p := range f.Places {
			for _, secret := range []string{"Winter2024", key, "wJalr"} {
				if strings.Contains(p.Text, secret) {
					t.Errorf("%s:%d shows a secret: %s", p.File, p.Line, p.Text)
				}
			}
		}
	}
}

// TestSecretInOtherFinding checks a line that another check reports.
func TestSecretInOtherFinding(t *testing.T) {
	report, _ := find(t, writeProject(t, map[string]string{
		"a.php": "<?php exec(\"mysql -u root --password='Winter2024' $db\"); $password = 'Winter2024';",
	}))
	if len(report.Findings) != 2 {
		t.Fatalf("got %d findings, want 2", len(report.Findings))
	}
	for _, f := range report.Findings {
		if text := f.Places[0].Text; strings.Contains(text, "Winter2024") {
			t.Errorf("%s shows the password: %s", f.Check.ID, text)
		}
	}
}

// TestSettingsWithoutGit: a folder that isn't in Git shares nothing, so .env is fine there.
func TestSettingsWithoutGit(t *testing.T) {
	if _, files := find(t, writeProject(t, map[string]string{".env": "DB_PASSWORD=Winter2024"})); len(files) > 0 {
		t.Errorf("found secrets in %v", files)
	}
}
