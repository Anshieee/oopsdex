package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestIgnored asks Git itself about the same files.
func TestIgnored(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("Git isn't installed")
	}
	base := t.TempDir()
	if out, err := exec.Command(git, "-C", base, "init", "-q").CombinedOutput(); err != nil {
		t.Skipf("git init: %s", out)
	}
	write := func(name, text string) {
		t.Helper()
		file := filepath.Join(base, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(".gitignore", strings.Join([]string{
		"# a comment", "", ".env", ".env.*", "!.env.example", "*.key", "/only-here.txt", "storage/", "logs/*.log",
		"docs/**/draft.md", "**/cache/x", "all/**", "file[0-9].txt", "no[!a]e", "a?c", `\#hash`, `\!bang`, "space ", "win.txt\r", "/keep/*", "!/keep/this",
	}, "\n"))
	write("app/.gitignore", "!special.key\n/local.txt\nsub/deep.txt\n")
	names := []string{
		".env", "app/.env", ".env.local", ".env.example", "a.key", "app/a.key", "app/special.key", "special.key",
		"only-here.txt", "app/only-here.txt", "storage/a.txt", "app/storage/b/c.txt", "app/storages/a", "logs/a.log", "logs/x/a.log", "app/logs/a.log",
		"docs/draft.md", "docs/a/b/draft.md", "cache/x", "a/b/cache/x", "all/a", "all/a/b", "file1.txt", "filea.txt", "nobe", "noae",
		"abc", "ac", "#hash", "!bang", "space", "win.txt", "keep/this", "keep/that", "app/local.txt", "app/x/local.txt", "app/sub/deep.txt", "app/x/sub/deep.txt", "main.go",
	}
	yes := 0
	for _, root := range []string{"", "app"} {
		g := NewIgnored(filepath.Join(base, root))
		for _, name := range names {
			inside, ok := name, true
			if root != "" {
				inside, ok = strings.CutPrefix(name, root+"/")
			}
			if !ok {
				continue
			}
			want := exec.Command(git, "-C", base, "check-ignore", "-q", "--no-index", "./"+name).Run() == nil
			if want {
				yes++
			}
			if got := g.Has(inside); got != want {
				t.Errorf("%q in %q: got %v, Git says %v", inside, root, got, want)
			}
		}
	}
	if yes < 15 {
		t.Errorf("Git ignores only %d of the files, so this test proves little", yes)
	}
}
