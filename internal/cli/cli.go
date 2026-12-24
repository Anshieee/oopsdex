// Package cli holds the commands of oopsdex: it reads the arguments, calls the
// package that does the work and prints the result.
package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/ultradevx/oopsdex/internal/changes"
	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/outage"
	"github.com/ultradevx/oopsdex/internal/packages"
	"github.com/ultradevx/oopsdex/internal/project"
	"github.com/ultradevx/oopsdex/internal/update"
	"github.com/ultradevx/oopsdex/internal/watch"
)

const usage = `Oopsdex tells you what is wrong with your app, why, and how to fix it.

Usage:
  oopsdex explain <file>...        explain the errors in one or more logs
  oopsdex explain "<error text>"   explain an error you paste, or search with a few words
  <command> 2>&1 | oopsdex explain explain what a command prints
  oopsdex check [folder]           find possible security problems and passwords in your code
  oopsdex check --since main       only on lines that are new or changed since your branch
                                   left main
  oopsdex watch [folder]           list the outside addresses in your code
  oopsdex watch -- <command>       start your app and show which ones it contacts
  oopsdex dashboard [folder]       errors and security problems in one terminal screen
  oopsdex dashboard --app 8000     also the requests to your app on this port
  oopsdex list [stack]             list everything in the handbook
  oopsdex show <id>                show one handbook entry
  oopsdex update                   is there a newer version? (needs internet)
  oopsdex completion <shell>       complete commands with the Tab key in bash, zsh,
                                   fish or powershell. The README says how

Packages with known security problems (needs internet):
  oopsdex packages [folder]        ask OSV.dev about the packages your project installs,
                                   and Packagist about the PHP ones. It sends their
                                   names and versions, and nothing else

Outage check (needs internet):
  oopsdex status                   check every service Oopsdex knows
  oopsdex scan [folder]            check the services a project uses
  oopsdex serve [folder]           the same as a web page at http://localhost:8080

Options:
  --json                           print the result of explain, check, watch or packages as JSON
  --version, --help

Exit codes:
  explain   0 = explained, 1 = no known error found
  check     0 = nothing found, 1 = possible problems found
  watch     0 = fine, 1 = there is an address that you should look at
            with a command: the exit code of the command, if it fails
  packages  0 = nothing found, 1 = known security problems found
  scan      0 = fine, 1 = a service is down
  update    0 = you have the newest version, 1 = there is a newer one
  all       2 = something went wrong
`

const (
	exitOK      = 0
	exitNothing = 1 // explain found no known error
	exitProblem = 1 // check, watch or packages found something to look at, scan a service that is down, or update a newer version
	exitFailure = 2
)

// App is the whole program. What it needs from outside is a field, so tests can
// run it without a terminal.
type App struct {
	Handbook   fs.FS            // contains the handbook/ folder
	Program    update.Program   // this copy of Oopsdex
	Releases   string           // the address that leads to the newest release
	Advisories packages.Sources // who knows the security problems of packages
	Stdin      io.Reader
	Stdout     io.Writer
	Stderr     io.Writer
}

// Run runs one command and returns the exit code.
func (a App) Run(args []string) int {
	stdin, stdout, stderr := a.Stdin, a.Stdout, a.Stderr
	fail := func(err error) int {
		fmt.Fprintln(stderr, "Error:", err)
		return exitFailure
	}
	if len(args) == 0 {
		fmt.Fprint(stdout, usage)
		return exitOK
	}
	cmd, args := args[0], args[1:]
	own := args // without the command after "watch --", which can have its own --help
	if i := slices.Index(args, "--"); cmd == "watch" && i >= 0 {
		own = args[:i]
	}
	if cmd == "__complete" { // its arguments are only what somebody typed so far
		own = nil
	}
	if slices.Contains(own, "--help") || slices.Contains(own, "-h") {
		cmd = "help"
	}

	switch cmd {
	case "help", "--help", "-h":
		fmt.Fprint(stdout, usage)
		return exitOK

	case "version", "--version":
		fmt.Fprintln(stdout, "oopsdex", a.Program.Version)
		if hint := ageHint(a.Program, time.Now()); hint != "" {
			fmt.Fprintln(stderr, hint, "Look for a newer version: oopsdex update")
		}
		return exitOK

	case "update":
		code, err := runUpdate(args, a.Program, a.Releases, stdout)
		if err != nil {
			return fail(err)
		}
		return code

	case "packages":
		code, err := runPackages(args, a.Advisories, stdout, stderr)
		if err != nil {
			return fail(err)
		}
		return code

	case "completion":
		code, err := runCompletion(args, stdout)
		if err != nil {
			return fail(err)
		}
		return code

	case "explain", "check", "watch", "dashboard", "list", "show", "__complete":
		entries, err := handbook.LoadErrors(a.Handbook)
		if err != nil {
			return fail(err)
		}
		checks, err := handbook.LoadChecks(a.Handbook)
		if err != nil {
			return fail(err)
		}
		services, err := handbook.LoadServices(a.Handbook)
		if err != nil {
			return fail(err)
		}
		var code int
		switch cmd {
		case "explain":
			code, err = runExplain(args, entries, ageHint(a.Program, time.Now()), stdin, stdout, stderr)
		case "check":
			code, err = runCheck(args, checks, stdout)
		case "watch":
			code, err = runWatch(args, services, stdin, stdout, stderr)
		case "dashboard":
			code, err = runDashboard(args, entries, checks, stdin, stdout)
		case "list":
			code, err = runList(args, entries, checks, services, stdout)
		case "show":
			code, err = runShow(args, entries, checks, services, stdout)
		case "__complete":
			var ids []string
			for _, e := range entries {
				ids = append(ids, e.ID)
			}
			for _, c := range checks {
				ids = append(ids, c.ID)
			}
			for _, s := range services {
				ids = append(ids, s.ID)
			}
			for _, found := range complete(args, ids) {
				fmt.Fprintln(stdout, found)
			}
		}
		if err != nil {
			return fail(err)
		}
		return code

	case "status":
		outage.Print(stdout, outage.Check(outage.AllServices()))
		return exitOK

	case "scan":
		folder := "."
		if len(args) > 0 {
			folder = args[0]
		}
		found, err := outage.Scan(folder)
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
		if outage.Print(stdout, outage.Check(found)) {
			return exitProblem // lets scripts and CI notice a real outage
		}
		return exitOK

	case "serve":
		title, list := "All services", outage.AllServices()
		if len(args) > 0 {
			found, err := outage.Scan(args[0])
			if err != nil {
				return fail(err)
			}
			title, list = "Services used by "+args[0], found
		}
		return fail(outage.Serve(title, list, stdout))
	}

	fmt.Fprintf(stderr, "Unknown command %q.\n\n%s", cmd, usage)
	return exitFailure
}

func runExplain(args []string, entries []handbook.Entry, ageHint string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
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
	unknown := slices.ContainsFunc(sources, func(s source) bool {
		return len(s.report.Findings) == 0 && len(s.report.Unknown)+len(s.report.Similar) > 0
	})
	if unknown && ageHint != "" {
		fmt.Fprintf(stdout, "\n%s A newer version may know this error: oopsdex update\n", ageHint)
	}
	return code, nil
}

// source is one thing the user asked to explain. The name is empty when it
// isn't a file.
type source struct {
	name   string
	report explain.Report
}

// explainInput reads a file, standard input ("-"), or, if the user gave a
// single argument that has spaces and isn't a file, the text itself.
func explainInput(in string, only bool, entries []handbook.Entry, stdin io.Reader, stderr io.Writer) (source, error) {
	if in == "-" {
		if f, ok := stdin.(*os.File); ok && isTerminal(f) {
			fmt.Fprintln(stderr, "Paste the error, then press Ctrl+D (on Windows: Ctrl+Z, then Enter).")
		}
		report, err := explain.Log(stdin, entries)
		return source{report: report}, err
	}

	f, err := os.Open(in)
	if err != nil {
		if only && strings.ContainsFunc(in, unicode.IsSpace) {
			report, err := explain.Text(in, entries)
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
	report, err := explain.Log(f, entries)
	if errors.Is(err, logs.ErrDamaged) {
		err = fmt.Errorf("%s: %w", in, err)
	}
	return source{name: in, report: report}, err
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// folderAndJSON reads the arguments of a command that reads a folder.
func folderAndJSON(cmd string, args []string) (folder string, asJSON bool, err error) {
	var folders []string
	for _, a := range args {
		switch {
		case a == "--json":
			asJSON = true
		case strings.HasPrefix(a, "-"):
			return "", false, fmt.Errorf("unknown option %s", a)
		default:
			folders = append(folders, a)
		}
	}
	folder, err = projectFolder(cmd, folders)
	return folder, asJSON, err
}

// takeSince takes "--since main" or "--since=main" out of the arguments of check.
func takeSince(args []string) (branch string, given bool, rest []string) {
	for i := 0; i < len(args); i++ {
		if args[i] == "--since" {
			branch, given = "", true
			if i++; i < len(args) {
				branch = args[i]
			}
		} else if b, ok := strings.CutPrefix(args[i], "--since="); ok {
			branch, given = b, true
		} else {
			rest = append(rest, args[i])
		}
	}
	return branch, given, rest
}

func runCheck(args []string, checks []handbook.Check, stdout io.Writer) (int, error) {
	since, onlyNew, args := takeSince(args)
	folder, asJSON, err := folderAndJSON("check", args)
	if err != nil {
		return 0, err
	}
	var changed *changes.Lines
	if onlyNew {
		if changed, err = changes.Since(folder, since); err != nil {
			return 0, err
		}
	}

	report, err := check.Project(folder, checks)
	if err != nil {
		return 0, err
	}
	if report.Files == 0 && len(report.Findings) == 0 {
		// Not "nothing found": in CI, a wrong folder must not look like success.
		return 0, fmt.Errorf("found no code in %s that Oopsdex can check. It knows %s", folder, check.Languages(checks))
	}
	if onlyNew {
		report.Only(changed.Has)
	}
	code := exitOK
	if len(report.Findings) > 0 {
		code = exitProblem
	}
	if asJSON {
		return code, printCheckJSON(stdout, report)
	}
	frameworks, err := project.Frameworks(folder)
	if err != nil {
		return 0, err
	}
	printCheck(stdout, report, frameworks, since)
	return code, nil
}

// runPackages looks for known security problems in the packages that a project installs.
func runPackages(args []string, advisories packages.Sources, stdout, stderr io.Writer) (int, error) {
	folder, asJSON, err := folderAndJSON("packages", args)
	if err != nil {
		return 0, err
	}
	list, err := packages.Read(folder)
	if err != nil {
		return 0, err
	}
	about := stdout
	if asJSON {
		about = stderr // JSON stays clean
	}
	if len(list.Files) > 0 {
		printPackageList(about, list)
	}
	unread := func() error { return fmt.Errorf("couldn't read %s", someFiles(list.Unread)) }
	// Not "nothing found": in CI, a wrong folder must not look like success.
	switch {
	case len(list.Packages) > 0:
	case len(list.Unread) > 0:
		return 0, fmt.Errorf("%w. Nothing was checked", unread())
	case len(list.Files) == 0:
		where := "this folder"
		if folder != "." {
			where = folder
		}
		return 0, fmt.Errorf("found no list of packages in %s, so nothing was checked. Oopsdex reads %s. "+
			"If yours is missing, install the packages first: that writes it", where, packages.Formats)
	case list.Unclear > 0:
		return 0, errors.New(`nothing was checked, because the lists have no exact versions, like flask==3.1.0. "pip freeze" shows them`)
	default:
		return 0, errors.New("nothing was checked, because there is no public package in the lists")
	}
	results, err := packages.Ask(advisories, list.Packages)
	if err != nil {
		return 0, err
	}
	if asJSON {
		err = printPackagesJSON(stdout, results)
	} else {
		printPackages(stdout, list, results)
	}
	switch {
	case err != nil:
		return 0, err
	case len(results) > 0:
		if len(list.Unread) > 0 {
			fmt.Fprintf(stderr, "Error: %v. It wasn't checked\n", unread())
		}
		return exitProblem, nil
	case len(list.Unread) > 0: // a problem could be in there
		return 0, fmt.Errorf("%w. It wasn't checked", unread())
	}
	return exitOK, nil
}

func runWatch(args []string, services []handbook.Service, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	if i := slices.Index(args, "--"); i >= 0 {
		if i > 0 {
			return 0, errors.New(`before "--" there can't be anything. Go to the folder of the app, then use: oopsdex watch -- <command>`)
		}
		return runWatchCommand(args[1:], services, stdin, stdout, stderr)
	}
	folder, asJSON, err := folderAndJSON("watch", args)
	if err != nil {
		return 0, err
	}
	report, err := watch.Project(folder, services)
	if err != nil {
		return 0, err
	}
	if report.Files == 0 {
		return 0, fmt.Errorf("found no code in %s that Oopsdex can read. It knows %s", folder, watch.Languages)
	}
	code := exitOK
	if len(report.Addresses) > 0 && report.Addresses[0].Group == watch.Suspect { // these come first
		code = exitProblem
	}
	if asJSON {
		return code, printWatchJSON(stdout, report)
	}
	printWatch(stdout, report)
	return code, nil
}

func runWatchCommand(args []string, services []handbook.Service, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	if len(args) == 0 {
		return 0, errors.New(`write the command that starts your app after "--", like: oopsdex watch -- npm run dev`)
	}
	cmd := exec.Command(args[0], args[1:]...)
	if cmd.Err != nil {
		return 0, fmt.Errorf("can't start %q: %w", args[0], cmd.Err)
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	fmt.Fprintf(stderr, "oopsdex: watching %q. Stop it as usual, for example with Ctrl+C, to see the result.\n", strings.Join(args, " "))
	live, err := watch.Command(cmd, ".", services, func(a watch.Address) { printContact(stderr, a) })
	if err != nil {
		return 0, err
	}
	printLive(stderr, live) // the output of the app itself stays clean
	switch {
	case live.ExitCode != 0 && !live.Stopped:
		return max(live.ExitCode, 1), nil // -1 if a signal ended it
	case len(live.Addresses) > 0 && live.Addresses[0].Group == watch.Suspect:
		return exitProblem, nil
	}
	return exitOK, nil
}

// projectFolder returns the folder that a command must read: the one the user
// gave, or the current one.
func projectFolder(cmd string, folders []string) (string, error) {
	if len(folders) > 1 {
		return "", fmt.Errorf("%s reads one folder at a time", cmd)
	}
	folder := "."
	if len(folders) == 1 {
		folder = folders[0]
	}
	info, err := os.Stat(folder)
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("there is no folder called %q", folder)
	}
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%s is a file. Give the folder of a project", folder)
	}

	if real, err := filepath.EvalSymlinks(folder); err == nil {
		folder = real // a link to a folder isn't followed otherwise
	}
	return folder, nil
}

func runDashboard(args []string, entries []handbook.Entry, checks []handbook.Check, stdin io.Reader, stdout io.Writer) (int, error) {
	var folders []string
	appPort := 0
	for i := 0; i < len(args); i++ {
		name, value, hasValue := strings.Cut(args[i], "=")
		switch {
		case name == "--app":
			if !hasValue && i+1 < len(args) {
				i++
				value = args[i]
			}
			var err error
			if appPort, err = readPort(value); err != nil {
				return 0, err
			}
		case strings.HasPrefix(name, "-"):
			return 0, fmt.Errorf("unknown option %s", name)
		default:
			folders = append(folders, args[i])
		}
	}
	folder, err := projectFolder("dashboard", folders)
	if err != nil {
		return 0, err
	}
	return exitOK, dashboard.Run(stdin, stdout, folder, appPort, entries, checks)
}

// readPort reads the port of an app on this computer. People often paste its address.
func readPort(text string) (int, error) {
	for _, start := range []string{"http://", "localhost:", "127.0.0.1:"} {
		text = strings.TrimPrefix(text, start)
	}
	port, err := strconv.Atoi(strings.TrimSuffix(text, "/"))
	if err != nil || port < 1 || port > 65535 {
		return 0, errors.New("write the port of your app after --app, like: oopsdex dashboard --app 8000. " +
			"It is the number at the end of http://localhost:8000. The app must run on this computer")
	}
	return port, nil
}

func runList(args []string, entries []handbook.Entry, checks []handbook.Check, services []handbook.Service, stdout io.Writer) (int, error) {
	prefix := ""
	if len(args) > 0 {
		prefix = strings.Trim(args[0], "/")
	}
	count := 0
	list := func(id, title string) {
		if prefix == "" || strings.Contains("/"+id+"/", "/"+prefix+"/") {
			fmt.Fprintf(stdout, "%-48s %s\n", id, title)
			count++
		}
	}
	for _, e := range entries {
		list(e.ID, e.Title)
	}
	for _, c := range checks {
		list(c.ID, c.Title)
	}
	for _, s := range services {
		list(s.ID, s.Title+": "+s.About)
	}
	if count == 0 {
		return exitNothing, fmt.Errorf("the handbook has nothing for %q yet", prefix)
	}
	return exitOK, nil
}

func runShow(args []string, entries []handbook.Entry, checks []handbook.Check, services []handbook.Service, stdout io.Writer) (int, error) {
	if len(args) != 1 {
		return 0, errors.New(`give one ID. "oopsdex list" shows them all`)
	}
	want := strings.TrimSuffix(args[0], ".md")
	// The last part is enough, like "missing-app-key", if only one ID ends with it.
	var ids []string
	var show func()
	add := func(id string, print func()) {
		if id == want {
			ids, show = []string{id}, print
		} else if strings.HasSuffix(id, "/"+want) && !slices.Contains(ids, want) {
			ids, show = append(ids, id), print
		}
	}
	for i := range entries {
		add(entries[i].ID, func() { printEntry(stdout, &entries[i]) })
	}
	for i := range checks {
		add(checks[i].ID, func() { printCheckEntry(stdout, &checks[i]) })
	}
	for i := range services {
		add(services[i].ID, func() { printService(stdout, &services[i]) })
	}
	switch len(ids) {
	case 0:
		return 0, fmt.Errorf(`there is no entry %q. "oopsdex list" shows them all`, want)
	case 1:
		show()
		return exitOK, nil
	}
	return 0, fmt.Errorf("%q can mean several entries. Give the whole ID:\n  %s", want, strings.Join(ids, "\n  "))
}

// runUpdate shows whether there is a newer version, and the command that installs it.
func runUpdate(args []string, p update.Program, releases string, stdout io.Writer) (int, error) {
	if len(args) > 0 {
		return 0, fmt.Errorf("update needs nothing after it, but got %q", args[0])
	}
	newest, err := update.Newest(releases)
	if err != nil {
		return 0, err
	}
	order, known := update.Compare(p.Version, newest)
	switch {
	case !known:
		fmt.Fprintf(stdout, "You built this copy from the code. The newest version is %s.\n", newest)
	case order == 0:
		fmt.Fprintf(stdout, "You have the newest version, %s.\n", newest)
		return exitOK, nil
	case order > 0:
		fmt.Fprintf(stdout, "You have %s. It is newer than the newest release, %s.\n", p.Version, newest)
		return exitOK, nil
	default:
		fmt.Fprintf(stdout, "You have %s. The newest version is %s.\n", p.Version, newest)
	}
	fmt.Fprintf(stdout, "\nTo update, run:\n  %s\n", p.Command(newest))
	fmt.Fprintf(stdout, "\nWhat is new: %s\n", update.Releases)
	return exitProblem, nil
}

// ageHint tells the user that their copy is old, or is empty.
func ageHint(p update.Program, now time.Time) string {
	days, old := p.Old(now)
	if !old {
		return ""
	}
	return fmt.Sprintf("Your copy of Oopsdex is %d days old.", days)
}
