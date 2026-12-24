// Package changes asks Git which lines of a project are new or changed.
package changes

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// Lines knows the new and changed lines of a project. Names are relative to the project and
// use "/".
type Lines struct {
	files   map[string][]span
	folders []string // new ones that Git doesn't look into, like "tool/"
}

// span is a group of lines: the first one, and the one after the last.
type span struct{ from, to int }

var wholeFile = []span{{1, int(^uint(0) >> 1)}}

// Has reports whether a line is new or changed.
func (l *Lines) Has(name string, line int) bool {
	for _, s := range l.files[name] {
		if line >= s.from && line < s.to {
			return true
		}
	}
	for _, folder := range l.folders {
		if strings.HasPrefix(name, folder) {
			return true
		}
	}
	return false
}

// Since finds what changed in a project since its branch left another one. Changes without a
// commit count too, and so do new files that Git doesn't know yet.
func Since(root, branch string) (*Lines, error) {
	if branch == "" || strings.HasPrefix(branch, "-") { // Git would read it as an option
		return nil, fmt.Errorf("%q can't be the name of a branch. Use it like this: oopsdex check --since main", branch)
	}
	g := git{root}
	prefix, err := g.run("rev-parse", "--show-prefix") // the way from the repo to the project
	if err != nil {
		if strings.Contains(err.Error(), "not a git repository") {
			return nil, fmt.Errorf("%s isn't in a Git repository, so Oopsdex can't know what changed since %s", root, branch)
		}
		return nil, err
	}
	prefix = strings.TrimRight(prefix, "\r\n")

	commit, err := g.run("rev-parse", "--verify", "--quiet", branch+"^{commit}")
	if err != nil {
		return nil, fmt.Errorf("Git knows no branch or commit called %q here. If it is only on the server, "+
			"get it with \"git fetch\" and try origin/%s", branch, strings.TrimPrefix(branch, "origin/"))
	}
	base, err := g.run("merge-base", strings.TrimSpace(commit), "HEAD")
	if err != nil {
		return nil, fmt.Errorf("found no commit that your branch and %s have in common. If this is a copy "+
			"with only the newest commits, like in CI, get the others with \"git fetch --unshallow\"", branch)
	}

	l := &Lines{files: map[string][]span{}}
	// The options are there because the settings of the user could change the output. --text
	// also shows the lines of files that Git takes for binary, like UTF-16.
	err = g.read(func(r io.Reader) error { return l.addDiff(r, prefix) },
		"-c", "core.quotePath=false", "-c", "diff.relative=false",
		"diff", "--unified=0", "--inter-hunk-context=0", "--find-renames", "--text", "--no-color", "--no-ext-diff",
		"--no-textconv", "--submodule=short", "--src-prefix=a/", "--dst-prefix=b/", strings.TrimSpace(base), "--")
	if err != nil {
		return nil, err
	}

	unknown, err := g.run("ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	for _, name := range strings.Split(unknown, "\x00") {
		if strings.HasSuffix(name, "/") { // another repo inside this one
			l.folders = append(l.folders, name)
		} else if name != "" {
			l.files[name] = wholeFile
		}
	}
	return l, nil
}

// hunk is the line before each group of changes, like "@@ -12,0 +13,2 @@ func main() {".
var hunk = regexp.MustCompile(`^@@ -\d+(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

// addDiff reads what "git diff --unified=0" prints.
func (l *Lines) addDiff(r io.Reader, prefix string) error {
	br := bufio.NewReader(r)
	name, inProject := "", false
	content := 0 // how many lines of the files come next. They can look like anything
	for {
		line, err := firstPart(br)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if content > 0 {
			if !bytes.HasPrefix(line, []byte(`\`)) { // "\ No newline at end of file"
				content--
			}
			continue
		}
		if file, ok := bytes.CutPrefix(line, []byte("+++ ")); ok {
			name, inProject = strings.CutPrefix(fileName(string(file)), "b/"+prefix)
			continue
		}
		m := hunk.FindSubmatch(line)
		if m == nil {
			continue
		}
		start, _ := strconv.Atoi(string(m[2]))
		removed, added := count(m[1]), count(m[3])
		content = removed + added
		if inProject && added > 0 {
			l.files[name] = append(l.files[name], span{start, start + added})
		}
	}
}

// count reads the number of lines in "@@ -12,3 +13 @@". Without a number, it is one.
func count(number []byte) int {
	if len(number) == 0 {
		return 1
	}
	n, _ := strconv.Atoi(string(number))
	return n
}

// firstPart reads one line, but returns only its first part if it is very long. The slice is
// only valid until the next call.
func firstPart(br *bufio.Reader) ([]byte, error) {
	line, err := br.ReadSlice('\n')
	if errors.Is(err, bufio.ErrBufferFull) {
		line = bytes.Clone(line)
		for errors.Is(err, bufio.ErrBufferFull) {
			_, err = br.ReadSlice('\n')
		}
	}
	if len(line) > 0 && errors.Is(err, io.EOF) {
		err = nil
	}
	return bytes.TrimSuffix(line, []byte("\n")), err
}

// fileName reads a name as Git prints it. One with a space ends with a tab, and one with
// quotes or control characters is in quotes, like "b/a\tb.go".
func fileName(name string) string {
	quoted, ok := strings.CutPrefix(name, `"`)
	if !ok {
		return strings.TrimSuffix(name, "\t")
	}
	quoted = strings.TrimSuffix(quoted, `"`)
	var out []byte
	for i := 0; i < len(quoted); i++ {
		c := quoted[i]
		if c != '\\' || i+1 == len(quoted) {
			out = append(out, c)
			continue
		}
		i++
		if i+3 <= len(quoted) {
			if n, err := strconv.ParseUint(quoted[i:i+3], 8, 8); err == nil {
				out = append(out, byte(n))
				i += 2
				continue
			}
		}
		if at := strings.IndexByte(`abtnvfr`, quoted[i]); at >= 0 {
			out = append(out, "\a\b\t\n\v\f\r"[at])
		} else {
			out = append(out, quoted[i]) // \" and \\
		}
	}
	return string(out)
}

// git runs Git in a folder. It starts the program directly and not through a shell.
type git struct{ folder string }

func (g git) run(args ...string) (string, error) {
	var out []byte
	err := g.read(func(r io.Reader) (err error) {
		out, err = io.ReadAll(r)
		return err
	}, args...)
	return string(out), err
}

// read gives the output to a function while Git is still writing it.
func (g git) read(use func(io.Reader) error, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.folder
	// English messages, and no changes to the repo, not even to speed up the next command.
	cmd.Env = append(os.Environ(), "LC_ALL=C", "GIT_OPTIONAL_LOCKS=0")
	var problem bytes.Buffer
	cmd.Stderr = &problem
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return errors.New("--since needs Git, and it isn't installed: https://git-scm.com/downloads")
		}
		return fmt.Errorf("couldn't start Git: %w", err)
	}
	useErr := use(out)
	io.Copy(io.Discard, out) // otherwise Git could wait forever
	if err := cmd.Wait(); err != nil {
		if text := strings.TrimSpace(problem.String()); text != "" {
			return fmt.Errorf("Git says: %s", text)
		}
		return fmt.Errorf("git: %w", err)
	}
	return useErr
}
