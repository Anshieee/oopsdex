package changes

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// repo is a small real Git repo in a temporary folder.
type repo struct {
	t    *testing.T
	base string
}

func newRepo(t *testing.T) repo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git isn't installed")
	}
	// The settings of this computer must not change the result.
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "none"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	r := repo{t, t.TempDir()}
	r.git("init", "-q")
	r.git("symbolic-ref", "HEAD", "refs/heads/main")
	r.git("config", "user.name", "Test")
	r.git("config", "user.email", "test@example.com")
	r.git("config", "core.autocrlf", "false")
	return r
}

func (r repo) git(args ...string) {
	r.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = r.base
	if out, err := cmd.CombinedOutput(); err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func (r repo) write(name, text string) {
	r.t.Helper()
	file := filepath.Join(r.base, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r repo) commit() {
	r.t.Helper()
	r.git("add", "-A")
	r.git("commit", "-q", "-m", "x")
}

// lines returns which of the first nine lines are new or changed, like "2 3".
func lines(l *Lines, name string) string {
	var found []string
	for i := 1; i <= 9; i++ {
		if l.Has(name, i) {
			found = append(found, string(rune('0'+i)))
		}
	}
	return strings.Join(found, " ")
}

func (r repo) expect(folder, branch string, want map[string]string) {
	r.t.Helper()
	l, err := Since(filepath.Join(r.base, folder), branch)
	if err != nil {
		r.t.Fatal(err)
	}
	for name, w := range want {
		if got := lines(l, name); got != w {
			r.t.Errorf("%q in %q: lines %q are new, want %q", name, folder, got, w)
		}
	}
}

const nine = "1\n2\n3\n4\n5\n6\n7\n8\n9\n"

func TestSince(t *testing.T) {
	r := newRepo(t)
	for _, name := range []string{"same.go", "changed.go", "deleted.go", "old.go", "moved.go", "app/a.go", "app/out.go", "with space.go", "größe.go", "end.go"} {
		r.write(name, "// "+name+"\n"+nine)
	}
	r.write(".gitignore", "ignored.go\n")
	r.commit()
	r.git("checkout", "-q", "-b", "work")

	r.write("changed.go", "// changed.go\n1\nnew\n3\n4\n5\n6\nnew\nnew\n8\n9\n") // changes line 3, adds one
	r.git("rm", "-q", "deleted.go")
	r.git("mv", "old.go", "new name.go")
	r.git("mv", "moved.go", "app/moved.go")
	r.write("app/moved.go", "// moved.go\n1\n2\nnew\n4\n5\n6\n7\n8\n9\n")
	r.write("app/a.go", "// app/a.go\nnew\n2\n3\n4\n5\n6\n7\n8\n9\n")
	r.write("with space.go", "new\n"+nine)
	r.write("größe.go", "new\n"+nine)
	r.write("end.go", "// end.go\n"+nine+"new") // no line break at the end
	// Lines that look like the output of Git.
	r.write("tricky.go", "++ b/same.go\n@@ -1,9 +1,9 @@\n-- a/x\n")
	r.commit()
	r.write("app/out.go", "// app/out.go\n1\n2\n3\nnot in a commit\n5\n6\n7\n8\n9\n")
	r.write("staged.go", "a\nb\nc\nd\ne\nf\ng\nh\ni\n") // not like deleted.go, or Git calls it renamed
	r.git("add", "staged.go")
	r.write("app/unknown.go", nine)
	r.write("ignored.go", nine)

	// Later changes on main aren't ours.
	r.git("stash", "-q", "-u")
	r.git("checkout", "-q", "main")
	r.write("same.go", "changed on main\n")
	r.commit()
	r.git("checkout", "-q", "work")
	r.git("stash", "pop", "-q", "--index")

	all := "1 2 3 4 5 6 7 8 9"
	r.expect("", "main", map[string]string{
		"same.go": "", "changed.go": "3 8 9", "deleted.go": "", "old.go": "", "new name.go": "", "app/moved.go": "4", "app/a.go": "2",
		"with space.go": "1", "größe.go": "1", "end.go": "", "tricky.go": "1 2 3", "app/out.go": "5", "staged.go": all,
		"app/unknown.go": all, "ignored.go": "",
	})
	r.expect("app", "main", map[string]string{
		"moved.go": "4", "a.go": "2", "out.go": "5", "unknown.go": all, "app/a.go": "", "changed.go": "", "staged.go": "",
	})
	r.expect("", "HEAD", map[string]string{"changed.go": "", "app/out.go": "5", "app/unknown.go": all})
}

// TestSettings has settings that change what Git prints.
func TestSettings(t *testing.T) {
	r := newRepo(t)
	r.write("sub/a.go", nine)
	r.write("sub/b.go", nine)
	r.write(".gitattributes", "b.go -diff\n")
	r.commit()
	r.write("sub/a.go", "1\nnew\n3\n4\nnew\n6\n7\n8\n9\n")
	r.write("sub/b.go", "1\n2\nnew\n4\n5\n6\n7\n8\n9\n")
	for _, s := range []string{
		"diff.noprefix true", "diff.mnemonicPrefix true", "diff.relative true", "diff.interHunkContext 5", "diff.context 5", "color.ui always",
		"diff.external false", "diff.renames copies", "core.quotePath true",
	} {
		key, value, _ := strings.Cut(s, " ")
		r.git("config", key, value)
	}
	r.expect("", "main", map[string]string{"sub/a.go": "2 5", "sub/b.go": "3"})
	r.expect("sub", "main", map[string]string{"a.go": "2 5", "b.go": "3"})
}

func TestRepoInside(t *testing.T) {
	r := newRepo(t)
	r.write("a.go", nine)
	r.commit()
	inside := repo{t, filepath.Join(r.base, "tool")}
	if err := os.Mkdir(inside.base, 0o755); err != nil {
		t.Fatal(err)
	}
	inside.git("init", "-q")
	inside.write("b.go", nine)
	r.expect("", "main", map[string]string{"tool/b.go": "1 2 3 4 5 6 7 8 9", "a.go": ""})
}

func TestFileName(t *testing.T) {
	for in, want := range map[string]string{
		"b/a.go": "b/a.go", "b/a b.go\t": "b/a b.go", `"b/a\tb\".go"`: "b/a\tb\".go", `"b/\303\274\\.go"`: "b/ü\\.go", "/dev/null": "/dev/null",
	} {
		if got := fileName(in); got != want {
			t.Errorf("fileName(%s) = %q, want %q", in, got, want)
		}
	}
}

func TestStrangeNames(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows doesn't allow these names")
	}
	r := newRepo(t)
	r.write("x.go", nine)
	r.commit()
	names := []string{"a\tb.go", "a\nb.go", `a"b\c.go`, "-x.go", "$(touch hacked).go"}
	for _, name := range names {
		r.write(name, "new\n")
	}
	r.git("add", "-A")
	for _, name := range names {
		r.expect("", "main", map[string]string{name: "1"})
	}
}

func TestSinceMistakes(t *testing.T) {
	r := newRepo(t)
	r.write("a.go", nine)
	r.commit()
	r.git("checkout", "-q", "--orphan", "other")
	r.git("commit", "-q", "-m", "another first commit")
	hacked := filepath.Join(r.base, "hacked")
	for _, tt := range []struct{ folder, branch, want string }{
		{r.base, "nope", "no branch or commit"},
		{r.base, "main", "in common"},
		{r.base, "", "name of a branch"},
		{r.base, "--output=" + hacked, "name of a branch"},
		{r.base, "main --output=" + hacked, "no branch or commit"},
		{r.base, "main..other", "no branch or commit"},
		{t.TempDir(), "main", "isn't in a Git repository"},
	} {
		if _, err := Since(tt.folder, tt.branch); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("since %q: got %v, want %q", tt.branch, err, tt.want)
		}
	}
	if _, err := os.Stat(hacked); err == nil {
		t.Error("the name of a branch became an option of Git")
	}
	t.Setenv("PATH", t.TempDir())
	if _, err := Since(r.base, "main"); err == nil || !strings.Contains(err.Error(), "isn't installed") {
		t.Errorf("without Git: %v", err)
	}
}
