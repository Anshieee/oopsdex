// Oopsdex tells developers what is wrong with their app, why, and how to fix
// it. See docs/ARCHITECTURE.md for how the code is organized.
package main

import (
	"embed"
	"os"

	"github.com/ultradevx/oopsdex/internal/cli"
	"github.com/ultradevx/oopsdex/internal/packages"
	"github.com/ultradevx/oopsdex/internal/update"
)

// The handbook is built into the program, so it works offline. Files whose
// name starts with "_" or "." (like _template.md) are left out.
//
//go:embed handbook
var handbookFiles embed.FS

// version is set when a release is built (see scripts/build-release.sh).
var version = ""

func main() {
	app := cli.App{
		Handbook:   handbookFiles,
		Program:    update.This(version),
		Releases:   update.Releases,
		Advisories: packages.Public,
		Stdin:      os.Stdin,
		Stdout:     os.Stdout,
		Stderr:     os.Stderr,
	}
	os.Exit(app.Run(os.Args[1:]))
}
