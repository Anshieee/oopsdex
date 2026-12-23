package update

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestCompare(t *testing.T) {
	for _, tt := range []struct {
		a, b  string
		order int
		ok    bool
	}{
		{"v0.5.0", "v0.6.0", -1, true},
		{"v0.9.0", "v0.10.0", -1, true},
		{"v0.5.0", "v0.5.0", 0, true},
		{"v1.0.0", "v0.9.9", 1, true},
		{"v0.3.1-0.20261223175036-4d621a6ab74d", "v0.5.0", -1, true},
		{"v0.5.1-0.20261223175036-4d621a6ab74d", "v0.5.0", 1, true},
		{"v0.5.1-0.20261223175036-4d621a6ab74d", "v0.5.1", -1, true},
		{"v0.5.0+dirty", "v0.5.0", 0, true},
		{"(devel)", "v0.5.0", 0, false},
		{"(development)", "v0.5.0", 0, false},
	} {
		if order, ok := Compare(tt.a, tt.b); order != tt.order || ok != tt.ok {
			t.Errorf("Compare(%s, %s) = %d, %v, want %d, %v", tt.a, tt.b, order, ok, tt.order, tt.ok)
		}
	}
}

func TestCommand(t *testing.T) {
	const latest = "https://github.com/ultradevx/oopsdex/releases/latest/download/"
	for _, tt := range []struct {
		name string
		p    Program
		want string
	}{
		{"built by Go", Program{System: "windows", Processor: "amd64", Path: `C:\Users\Ana\go\bin\oopsdex.exe`},
			"go install github.com/ultradevx/oopsdex@v0.6.0"},
		{"Windows", Program{Release: true, System: "windows", Processor: "amd64", Path: `C:\Users\Ana Ali\oopsdex.exe`},
			`curl.exe -fL -o "C:\Users\Ana Ali\oopsdex.exe" ` + latest + "oopsdex_windows_amd64.exe"},
		{"macOS", Program{Release: true, System: "darwin", Processor: "arm64", Path: "/usr/local/bin/oopsdex"},
			"curl -fL -o /tmp/oopsdex " + latest + "oopsdex_darwin_arm64 && sudo install /tmp/oopsdex /usr/local/bin/oopsdex"},
		{"strange folder", Program{Release: true, System: "linux", Processor: "amd64", Path: "/home/ana/it's mine/oopsdex"},
			"curl -fL -o /tmp/oopsdex " + latest + `oopsdex_linux_amd64 && sudo install /tmp/oopsdex '/home/ana/it'\''s mine/oopsdex'`},
	} {
		if got := tt.p.Command("v0.6.0"); got != tt.want {
			t.Errorf("%s:\n got %s\nwant %s", tt.name, got, tt.want)
		}
	}
}

// TestQuote asks a real shell whether it reads the path as we mean it.
func TestQuote(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs sh")
	}
	for _, path := range []string{"/usr/local/bin/oopsdex", "/a b/$HOME/`id`/x", `/it's "mine"; echo no`} {
		out, err := exec.Command("sh", "-c", "printf %s "+quote(path)).Output()
		if err != nil || string(out) != path {
			t.Errorf("the shell reads %q as %q (%v)", path, out, err)
		}
	}
}

func TestNewest(t *testing.T) {
	answer := func(status int, location string) string {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.RawQuery != "" || r.Header.Get("Cookie") != "" || r.ContentLength > 0 {
				t.Errorf("the request says too much: %s %v", r.URL, r.Header)
			}
			w.Header().Set("Location", location)
			w.WriteHeader(status)
		}))
		t.Cleanup(s.Close)
		return s.URL
	}
	got, err := Newest(answer(http.StatusFound, "https://github.com/ultradevx/oopsdex/releases/tag/v0.6.0"))
	if got != "v0.6.0" || err != nil {
		t.Errorf("got %q, %v", got, err)
	}
	for name, address := range map[string]string{
		"an error page":    answer(http.StatusInternalServerError, ""),
		"a login page":     answer(http.StatusFound, "https://wifi.example.com/login"),
		"a strange answer": answer(http.StatusFound, "https://github.com/x/releases/tag/v0.6.0;rm"),
		"no internet":      "http://127.0.0.1:1",
	} {
		if got, err := Newest(address); err == nil || !strings.Contains(err.Error(), Releases) {
			t.Errorf("%s: got %q, %v, want an error with the address of the releases", name, got, err)
		}
	}
}

func TestOld(t *testing.T) {
	now := time.Now()
	for days, want := range map[int]bool{-5: false, 0: false, 30: false, 31: true, 400: true} {
		got, old := Program{Installed: now.Add(-time.Duration(days) * 24 * time.Hour)}.Old(now)
		if got != days || old != want {
			t.Errorf("after %d days: got %d, %v, want %v", days, got, old, want)
		}
	}
	if _, old := (Program{}).Old(now); old {
		t.Error("a copy with an unknown age isn't old")
	}
}

func TestThis(t *testing.T) {
	p := This("v0.6.0")
	if !p.Release || p.Version != "v0.6.0" || !filepath.IsAbs(p.Path) || time.Since(p.Installed) > 24*time.Hour {
		t.Errorf("got %+v", p)
	}
	if _, err := os.Stat(p.Path); err != nil {
		t.Error(err)
	}
	if p := This(""); p.Release || p.Version == "" {
		t.Errorf("got %+v", p)
	}
}
