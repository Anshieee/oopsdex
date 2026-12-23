// Oopsdex finds known errors in logs and explains their cause and fix, using a
// handbook written by developers (the errors/ folder). It works offline.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"unicode"
)

const usage = `Oopsdex explains error messages: what they mean and how to fix them.

Usage:
  oopsdex explain <file>...        explain the errors in one or more logs
  oopsdex explain "<error text>"   explain an error you paste in quotes
  <command> 2>&1 | oopsdex explain explain what a command prints
  oopsdex list [stack]             list the errors in the handbook
  oopsdex show <id>                show one handbook entry

Outage check (needs internet):
  oopsdex status                   check every service Oopsdex knows
  oopsdex scan [folder]            check the services a project uses
  oopsdex serve [folder]           the same as a dashboard at http://localhost:8080

Options:
  --json                           print the result of explain as JSON
  --version, --help

Exit codes: 0 = explained, 1 = no known error found (for scan: a service is
down), 2 = something went wrong.
`

const (
	exitOK      = 0
	exitNothing = 1 // no known error, or for scan: a service is down
	exitFailure = 2
)

// version is set when a release is built (see .github/workflows/release.yml).
var version = ""

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run is the whole program without its connection to the terminal, so tests
// can call it. It returns the exit code.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fail := func(err error) int {
		fmt.Fprintln(stderr, "Error:", err)
		return exitFailure
	}
	if len(args) == 0 {
		fmt.Fprint(stdout, usage)
		return exitOK
	}
	cmd, args := args[0], args[1:]

	switch cmd {
	case "help", "--help", "-h":
		fmt.Fprint(stdout, usage)
		return exitOK

	case "version", "--version":
		fmt.Fprintln(stdout, "oopsdex", versionString())
		return exitOK

	case "explain", "list", "show":
		entries, err := loadHandbook(handbookFiles)
		if err != nil {
			return fail(err)
		}
		var code int
		switch cmd {
		case "explain":
			code, err = runExplain(args, entries, stdin, stdout, stderr)
		case "list":
			code, err = runList(args, entries, stdout)
		case "show":
			code, err = runShow(args, entries, stdout)
		}
		if err != nil {
			return fail(err)
		}
		return code

	case "status":
		printResults(stdout, checkAll(allServices()))
		return exitOK

	case "scan":
		folder := "."
		if len(args) > 0 {
			folder = args[0]
		}
		found, err := scan(folder)
		if err != nil {
			return fail(err)
		}
		if len(found) == 0 {
			fmt.Fprintln(stdout, "No known services detected in", folder)
			return exitOK
		}
		fmt.Fprintf(stdout, "Detected %s in %s:\n", plural(len(found), "service"), folder)
		for _, d := range found {
			fmt.Fprintf(stdout, "  - %-20s (%s)\n", d.Service.Name, d.Reason)
		}
		fmt.Fprintln(stdout, "\nStatus:")
		if printResults(stdout, checkAll(found)) {
			return exitNothing // lets scripts and CI notice a real outage
		}
		return exitOK

	case "serve":
		title, list := "All services", allServices()
		if len(args) > 0 {
			found, err := scan(args[0])
			if err != nil {
				return fail(err)
			}
			title, list = "Services used by "+args[0], found
		}
		return fail(serve(title, list, stdout))
	}

	fmt.Fprintf(stderr, "Unknown command %q.\n\n%s", cmd, usage)
	return exitFailure
}

func runExplain(args []string, entries []Entry, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	asJSON := false
	var inputs []string
	for _, a := range args {
		switch {
		case a == "--json":
			asJSON = true
		case strings.HasPrefix(a, "--") && !strings.ContainsFunc(a, unicode.IsSpace):
			return 0, fmt.Errorf("unknown option %s", a)
		default:
			inputs = append(inputs, a)
		}
	}
	if len(inputs) == 0 {
		inputs = []string{"-"}
	}

	var sources []source
	for _, in := range inputs {
		s, err := explainInput(in, len(inputs) == 1, entries, stdin, stderr)
		if err != nil {
			return 0, err
		}
		sources = append(sources, s)
	}

	code := exitNothing
	for _, s := range sources {
		if len(s.report.Findings) > 0 {
			code = exitOK
		}
	}
	if asJSON {
		return code, printJSON(stdout, sources)
	}
	printReports(stdout, sources)
	return code, nil
}

// source is one thing the user asked to explain. The name is empty when it
// isn't a file.
type source struct {
	name   string
	report Report
}

// explainInput reads a file, standard input ("-"), or, if the user gave a
// single argument that has spaces and isn't a file, the text itself.
func explainInput(in string, only bool, entries []Entry, stdin io.Reader, stderr io.Writer) (source, error) {
	if in == "-" {
		if f, ok := stdin.(*os.File); ok && isTerminal(f) {
			fmt.Fprintln(stderr, "Paste the error, then press Ctrl+D (on Windows: Ctrl+Z, then Enter).")
		}
		report, err := explain(stdin, entries)
		return source{report: report}, err
	}

	f, err := os.Open(in)
	if err != nil {
		if only && strings.ContainsFunc(in, unicode.IsSpace) {
			report, err := explain(strings.NewReader(in), entries)
			return source{report: report}, err
		}
		if errors.Is(err, os.ErrNotExist) {
			return source{}, fmt.Errorf("there is no file called %q. To explain an error message, put all of it in quotes", in)
		}
		return source{}, err
	}
	defer f.Close()
	if info, err := f.Stat(); err == nil && info.IsDir() {
		return source{}, fmt.Errorf("%s is a folder. Give a log file, like %s", in, filepath.Join(in, "error.log"))
	}
	report, err := explain(f, entries)
	return source{name: in, report: report}, err
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func runList(args []string, entries []Entry, stdout io.Writer) (int, error) {
	prefix := ""
	if len(args) > 0 {
		prefix = strings.Trim(args[0], "/")
	}
	count := 0
	for _, e := range entries {
		if prefix == "" || strings.Contains("/"+e.ID+"/", "/"+prefix+"/") {
			fmt.Fprintf(stdout, "%-48s %s\n", e.ID, e.Title)
			count++
		}
	}
	if count == 0 {
		return exitNothing, fmt.Errorf("the handbook has no errors for %q yet", prefix)
	}
	return exitOK, nil
}

func runShow(args []string, entries []Entry, stdout io.Writer) (int, error) {
	if len(args) != 1 {
		return 0, errors.New(`give one entry ID. "oopsdex list" shows them all`)
	}
	id := strings.TrimSuffix(args[0], ".md")
	for i := range entries {
		// The last part is enough: "missing-app-key".
		if e := &entries[i]; e.ID == id || strings.HasSuffix(e.ID, "/"+id) {
			printEntry(stdout, e)
			return exitOK, nil
		}
	}
	return 0, fmt.Errorf(`there is no entry %q. "oopsdex list" shows them all`, id)
}

func versionString() string {
	if version != "" {
		return version
	}
	// Set by "go install github.com/ultradevx/oopsdex@latest".
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(development)"
}
