// Package update finds out whether this copy of Oopsdex is old, and how to get a newer
// one. It never changes anything on the computer.
package update

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

// Releases always leads to the page of the newest release.
const Releases = "https://github.com/ultradevx/oopsdex/releases/latest"

// Program is a copy of Oopsdex on a computer.
type Program struct {
	Version   string    // like v0.5.0. Go makes up longer ones for code between two releases.
	Release   bool      // whether it was downloaded, and not built by Go
	Path      string    // where the program is
	Installed time.Time // or updated
	System    string    // like windows
	Processor string    // like amd64
}

// This returns the running copy. release is the version of a release build, or empty.
func This(release string) Program {
	p := Program{Version: release, Release: release != "", System: runtime.GOOS, Processor: runtime.GOARCH}
	if p.Version == "" {
		p.Version = "(development)"
		// Set by "go install github.com/ultradevx/oopsdex@latest".
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
			p.Version = info.Main.Version
		}
	}
	path, err := os.Executable()
	if err != nil {
		return p
	}
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	p.Path = path
	// Every way to install Oopsdex writes the file again, so its age tells how old the
	// copy is, without the internet.
	if info, err := os.Stat(path); err == nil {
		p.Installed = info.ModTime()
	}
	return p
}

// Old returns the age in days, and whether that is long enough to look for an update.
func (p Program) Old(now time.Time) (days int, old bool) {
	if p.Installed.IsZero() {
		return 0, false
	}
	days = int(now.Sub(p.Installed).Hours() / 24)
	return days, days > 30
}

// Command returns what the user can run to replace this copy with the newest version.
// It updates the file where it is, so nobody gets a second copy.
func (p Program) Command(newest string) string {
	if !p.Release {
		// Not @latest, because Go needs some time to notice a new release.
		return "go install github.com/ultradevx/oopsdex@" + newest
	}
	file := "oopsdex_" + p.System + "_" + p.Processor
	if p.System == "windows" {
		// It works in PowerShell and in the old command prompt.
		return fmt.Sprintf(`curl.exe -fL -o "%s" %s/download/%s.exe`, p.Path, Releases, file)
	}
	return fmt.Sprintf("curl -fL -o /tmp/oopsdex %s/download/%s && sudo install /tmp/oopsdex %s", Releases, file, quote(p.Path))
}

var plain = regexp.MustCompile(`^[A-Za-z0-9/._-]+$`)

// quote writes a path so that a shell reads it as one word.
func quote(path string) string {
	if plain.MatchString(path) {
		return path
	}
	return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
}

var tag = regexp.MustCompile(`/releases/tag/(v\d+\.\d+\.\d+)$`)

// Newest asks GitHub for the version of the newest release. It sends nothing about the
// user: it opens the address like a browser, and reads where that leads.
func Newest(releases string) (string, error) {
	client := http.Client{
		Timeout:       10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	res, err := client.Get(releases)
	if err != nil {
		return "", errors.New("can't reach GitHub to ask for the newest version. Check your internet connection, or look at " + Releases)
	}
	res.Body.Close()
	m := tag.FindStringSubmatch(res.Header.Get("Location"))
	if m == nil {
		return "", errors.New("GitHub didn't say what the newest version is. Look at " + Releases)
	}
	return m[1], nil
}

var number = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)(-)?`)

// Compare returns -1 if version a is older than b, 0 if they are the same and 1 if a is
// newer. ok is false if one of them isn't a version, like "(devel)".
func Compare(a, b string) (order int, ok bool) {
	x, y := number.FindStringSubmatch(a), number.FindStringSubmatch(b)
	if x == nil || y == nil {
		return 0, false
	}
	for i := 1; i <= 3; i++ {
		m, _ := strconv.Atoi(x[i])
		n, _ := strconv.Atoi(y[i])
		if m != n {
			if m < n {
				return -1, true
			}
			return 1, true
		}
	}
	// v0.5.1-0.2026… is code from before v0.5.1.
	switch {
	case x[4] == y[4]:
		return 0, true
	case x[4] != "":
		return -1, true
	}
	return 1, true
}
