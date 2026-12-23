package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/cli"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

// TestBuiltInHandbook makes sure the program contains every entry. The other
// tests read the files from disk, so they wouldn't notice a missing one.
func TestBuiltInHandbook(t *testing.T) {
	onDisk, err := handbook.LoadErrors(os.DirFS("."))
	if err != nil {
		t.Fatal(err)
	}
	checks, err := handbook.LoadChecks(os.DirFS("."))
	if err != nil {
		t.Fatal(err)
	}
	services, err := handbook.LoadServices(os.DirFS("."))
	if err != nil {
		t.Fatal(err)
	}
	want := len(onDisk) + len(checks) + len(services)
	var out bytes.Buffer
	app := cli.App{Handbook: handbookFiles, Stdout: &out, Stderr: &out}
	if code := app.Run([]string{"list"}); code != 0 {
		t.Fatalf("exit code %d: %s", code, out.String())
	}
	if n := strings.Count(out.String(), "\n"); n != want {
		t.Errorf("the program has %d entries, handbook/ has %d", n, want)
	}
}
