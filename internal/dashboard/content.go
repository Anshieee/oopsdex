package dashboard

import (
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/project"
)

// maxPlaces is how many places of one problem are shown. Nobody reads more on a
// screen, and "oopsdex check --json" has them all.
const maxPlaces = 200

// Data is everything that the dashboard shows about a project.
type Data struct {
	Name       string   // the project's folder
	Frameworks []string // what it is built with
	Errors     Tab
	Security   Tab
}

// Tab is one of the lists.
type Tab struct {
	items []item
	notes []block // below the list, or the whole text if there are no items
}

// item is one error, one possible security problem or one request.
type item struct {
	id     string
	title  string
	dot    style    // the color of the mark in front
	facts  []string // the most important first; a small window drops the last
	file   string   // the first place, if there is one
	detail []block  // what opens with Enter
}

// block is a piece of text that isn't laid out yet, because that depends on the
// size of the window.
type block struct {
	kind blockKind
	text string
}

type blockKind int

const (
	heading    blockKind = iota
	paragraphs           // Markdown from the handbook or this package
	literal              // code or a log line, shown exactly as it is
	source               // the same with many lines, which stay as they are
	place                // a file name
	remark               // less important
	gap                  // an empty line
)

// Read reads a project. It never changes a file and doesn't need internet.
func Read(root string, entries []handbook.Entry, checks []handbook.Check) Data {
	data := Data{Name: root}
	if full, err := filepath.Abs(root); err == nil {
		data.Name = filepath.Base(full)
	}
	data.Frameworks, _ = project.Frameworks(root) // only decoration

	if logs, err := explain.Project(root, entries); err != nil {
		data.Errors = unreadable(err)
	} else {
		data.Errors = errorsTab(logs)
	}
	if code, err := check.Project(root, checks); err != nil {
		data.Security = unreadable(err)
	} else {
		data.Security = securityTab(code, checks)
	}
	return data
}

func unreadable(err error) Tab {
	return Tab{notes: []block{{heading, "Couldn't read the project"}, {literal, err.Error()}}}
}

// errorsTab puts every error in the list once, with all logs that contain it.
// Errors from the newest log come first.
func errorsTab(r explain.ProjectReport) Tab {
	type group struct {
		item   *item
		entry  *handbook.Entry
		sample string
		lines  int
		places []block
		logs   int
	}
	var groups []*group
	byID := map[string]*group{}
	var strange []explain.ProjectLog // logs with errors that nobody has explained yet
	huge := false
	for _, l := range r.Logs {
		huge = huge || l.Cut
		if len(l.Report.Unknown) > 0 {
			strange = append(strange, l)
		}
		found := append([]explain.Finding(nil), l.Report.Findings...)
		// The end of a log is the newest part.
		sort.SliceStable(found, func(i, j int) bool { return found[i].LastLine > found[j].LastLine })
		for _, f := range found {
			g := byID[f.Entry.ID]
			if g == nil {
				g = &group{entry: f.Entry, sample: f.Text, item: &item{id: f.Entry.ID, title: f.Entry.Title, dot: red, file: l.File}}
				byID[f.Entry.ID] = g
				groups = append(groups, g)
			}
			g.lines += f.Count
			g.logs++
			name, where := fmt.Sprintf("%s:%d", l.File, f.FirstLine), "on 1 line"
			if f.Count > 1 {
				where = fmt.Sprintf("on %s, last on line %d", plural(f.Count, "line"), f.LastLine)
			}
			if l.Cut {
				name, where = l.File, fmt.Sprintf("on %s in the last %d MB", plural(f.Count, "line"), explain.MaxTail>>20)
			}
			g.places = append(g.places, block{place, name},
				block{remark, where + " · log changed " + l.Modified.Format("2006-01-02 15:04")})
		}
	}

	var tab Tab
	for _, g := range groups {
		g.item.facts = []string{"on " + plural(g.lines, "line")}
		if g.logs > 1 {
			g.item.facts = []string{fmt.Sprintf("on %s in %s", plural(g.lines, "line"), plural(g.logs, "log")), "newest"}
		}
		g.item.detail = detail(g.sample, "Cause", g.entry.Cause, g.entry.Fix, g.places, g.entry.Links)
		tab.items = append(tab.items, *g.item)
	}

	switch {
	case len(r.Logs)+len(r.Unread) == 0:
		tab.notes = []block{
			{heading, "No log files found"},
			{paragraphs, "Oopsdex looked in this folder for:\n" +
				"- `*.log` in the folder itself\n" +
				"- `*.log` in every folder called `log` or `logs`, like `storage/logs`\n" +
				"- `npm-debug.log` and `yarn-error.log` everywhere\n\n" +
				"Installed packages and tests are left out."},
			{gap, ""},
			{heading, "Is the error somewhere else?"},
			{paragraphs, "Close the dashboard with q and explain it directly:\n" +
				"- a log file: `oopsdex explain path/to/error.log`\n" +
				"- what a command prints: `npm run build 2>&1 | oopsdex explain`\n" +
				"- a message you copied: `oopsdex explain \"the error message\"`"},
		}
		return tab
	case len(tab.items) == 0 && len(strange) == 0:
		tab.notes = []block{{heading, "No errors found"}}
	case len(tab.items) == 0:
		tab.notes = []block{{heading, "No known errors found"},
			{paragraphs, "These lines look like errors:"}, {gap, ""}}
		for _, l := range strange {
			for _, u := range l.Report.Unknown {
				name := fmt.Sprintf("%s:%d", l.File, u.Line)
				if l.Cut {
					name = l.File
				}
				tab.notes = append(tab.notes, block{place, name}, block{literal, u.Text})
			}
			for _, e := range l.Report.Similar {
				tab.notes = append(tab.notes, block{paragraphs, "Looks similar to: " + e.Title}, block{place, "oopsdex show " + e.ID})
			}
		}
		tab.notes = append(tab.notes, block{gap, ""},
			block{paragraphs, "Solved a new one? Help the next developer by adding it. Remove passwords, keys and personal data first:"},
			block{place, handbook.NewEntryURL})
	}

	read := fmt.Sprintf("Read %s, the newest first.", plural(len(r.Logs), "log"))
	if r.Older > 0 {
		read = fmt.Sprintf("Read the newest %s. %s left out.", plural(len(r.Logs), "log"), plural(r.Older, "older log")+isOrAre(r.Older))
	}
	if huge {
		read += fmt.Sprintf(" Of very large logs, only the last %d MB were read. `oopsdex explain <file>` reads all of it.", explain.MaxTail>>20)
	}
	tab.notes = append(tab.notes, block{gap, ""}, block{remark, read})
	if len(tab.items) > 0 && len(strange) > 0 {
		text := "Another log has errors that aren't in the handbook yet. `oopsdex explain <file>` shows them:"
		if len(strange) > 1 {
			text = fmt.Sprintf("%d other logs have errors that aren't in the handbook yet. `oopsdex explain <file>` shows them:", len(strange))
		}
		tab.notes = append(tab.notes, block{gap, ""}, block{remark, text})
		for _, l := range strange {
			tab.notes = append(tab.notes, block{place, l.File})
		}
	}
	tab.notes = append(tab.notes, unread(r.Unread)...)
	return tab
}

func securityTab(r check.Report, checks []handbook.Check) Tab {
	var tab Tab
	for _, f := range r.Findings {
		first := f.Places[0]
		it := item{
			id: f.Check.ID, title: f.Check.Title, dot: yellow, file: fmt.Sprintf("%s:%d", first.File, first.Line),
			facts: []string{plural(len(f.Places), "place")},
		}
		if len(f.Places) > 1 {
			it.facts = append(it.facts, "first")
		}
		var places []block
		for i, p := range f.Places {
			if i == maxPlaces {
				places = append(places, block{remark, fmt.Sprintf("… and %s. `oopsdex check --json` shows all.", plural(len(f.Places)-i, "more place"))})
				break
			}
			places = append(places, block{place, fmt.Sprintf("%s:%d", p.File, p.Line)}, block{literal, p.Text})
		}
		it.detail = append(detail(first.Text, "Risk", f.Check.Risk, f.Check.Fix, places, f.Check.Links),
			block{gap, ""}, block{heading, "Is this code fine?"},
			block{paragraphs, "Oopsdex reads single lines and can't know where a value comes from. If this code is fine, add a comment to its line: `oopsdex:ignore` and the reason."})
		tab.items = append(tab.items, it)
	}

	read := fmt.Sprintf("Read %s. Tests and installed packages are left out.", plural(r.Files, "file"))
	if r.Others > 0 {
		read += fmt.Sprintf(" Looked for passwords and keys in %s too.", plural(r.Others, "other file"))
	}
	switch {
	case r.Files == 0 && len(r.Findings) == 0:
		// Not "no problems found": a wrong folder must not look like good news.
		tab.notes = []block{
			{heading, "Found no code to check"},
			{paragraphs, "Oopsdex knows " + check.Languages(checks) + ". Tests and installed packages are left out."},
			{gap, ""},
			{paragraphs, "Is your project in another folder? Close the dashboard with q and give its path: `oopsdex dashboard path/to/project`"},
		}
	case len(r.Findings) == 0:
		tab.notes = []block{
			{heading, "No known security problems found"},
			{paragraphs, "That doesn't prove that the project is secure. Oopsdex only finds the patterns in its handbook, and it reads one line at a time."},
			{gap, ""},
			{remark, read},
		}
	default:
		tab.notes = []block{
			{gap, ""},
			{remark, read + " These are possible problems: look at each one, because Oopsdex can't know where a value comes from."},
		}
	}
	tab.notes = append(tab.notes, unread(r.Unread)...)
	return tab
}

func unread(files []string) []block {
	if len(files) == 0 {
		return nil
	}
	return []block{{gap, ""}, {remark, "Couldn't read " + plural(len(files), "file or folder") + ", for example:"}, {place, files[0]}}
}

// detail is what opens with Enter. It is the same for errors and security
// problems, so both read the same way.
func detail(sample, why, text, fix string, places []block, links []string) []block {
	out := []block{
		{literal, sample}, {gap, ""},
		{heading, why}, {paragraphs, text}, {gap, ""},
		{heading, "Fix"}, {paragraphs, fix}, {gap, ""},
		{heading, "Where"},
	}
	out = append(out, places...)
	if len(links) > 0 {
		out = append(out, block{gap, ""}, block{heading, "More"})
		for _, l := range links {
			out = append(out, block{place, l})
		}
	}
	return out
}

func isOrAre(n int) string {
	if n == 1 {
		return " was"
	}
	return " were"
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if singular, rest, ok := strings.Cut(word, " or "); ok {
		return s + " " + singular + "s or " + rest + "s"
	}
	return s + " " + word + "s"
}
