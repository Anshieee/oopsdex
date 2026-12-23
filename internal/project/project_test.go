package project

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFrameworks(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{
		"composer.json":             `{"require": {"laravel/framework": "^12.0"}}`,
		"package.json":              `{"dependencies": {"react": "^19.0.0", "react-dom": "^19.0.0"}}`,
		"tools/requirements.txt":    "requests",
		"tools/pyproject.toml":      "",
		"node_modules/vue/go.mod":   "module x",
		"node_modules/a/Cargo.toml": "",
		"node_modules/a/manage.py":  "DJANGO_SETTINGS_MODULE",
		"scripts/manage.py":         "print('not Django')",
	} {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Frameworks(root)
	want := []string{"Laravel", "PHP", "React", "Node.js", "Python"}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
}

func TestIsTestFile(t *testing.T) {
	for name, want := range map[string]bool{
		"main_test.go": true, "main.go": false, "test_views.py": true, "latest.py": false,
		"UserTest.php": true, "User.php": false, "a.test.tsx": true, "a.spec.js": true, "contest.js": false,
	} {
		if IsTestFile(name) != want {
			t.Errorf("IsTestFile(%q) = %v", name, !want)
		}
	}
}
