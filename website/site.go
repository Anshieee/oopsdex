package main

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"strings"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/packages"
)

//go:embed pages
var pageFiles embed.FS

//go:embed static
var staticFiles embed.FS

// site is everything the website shows.
type site struct {
	files    fs.FS  // the repository
	URL      string // where the website will be, with / at the end
	Errors   []entry
	Checks   []entry
	Version  string            // the newest release, if we asked GitHub
	People   []person          // everybody who helped, if we asked GitHub
	pictures map[string][]byte // of these people
	program  map[string][]byte // what the page check/ runs, see buildProgram
	checks   []handbook.Check
}

// entry is the page of one error or one security check.
type entry struct {
	Path      string // like "errors/php/laravel/missing-app-key"
	Title     string
	Message   string // the part of an error that is always the same
	Example   string
	WhyTitle  string // "Cause" or "Risk"
	Why       template.HTML
	Fix       template.HTML
	Unsafe    []string // code that a security check finds
	Safe      []string
	Links     []string
	TestedOn  string // like "Laravel 13.49.0, PHP 8.3.6"
	Evidence  bool
	Summary   string // for search engines
	Near      []entry
	Author    *person // who added it, if we asked GitHub
	matchText []string
	search    searchItem
}

// searchItem is what the search in bot/search.js needs to know about an entry.
type searchItem struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Labels string   `json:"labels"`
	Match  []string `json:"match"`
	Found  []string `json:"found"`
	Why    string   `json:"why"`
	Fix    string   `json:"fix"`
}

// folder is one of the folders of an entry, like Laravel, with the list of its entries.
type folder struct{ Name, Link string }

// Folders are the folders of an entry. A language has its own part in the list, and the list
// searches for the others.
func (e entry) Folders() []folder {
	parts := strings.Split(e.Path, "/")
	out := []folder{{map[bool]string{true: "Security", false: "Errors"}[e.IsCheck()], parts[0] + "/"}}
	for i, name := range parts[1 : len(parts)-1] {
		link := parts[0] + "/#" + name
		if i > 0 {
			link = parts[0] + "/?find=" + name
		}
		out = append(out, folder{handbook.FolderName(name), link})
	}
	return out
}

// Labels are the names of an entry's folders, like PHP and Laravel.
func (e entry) Labels() []string {
	var out []string
	parts := strings.Split(e.Path, "/")
	for _, folder := range parts[1 : len(parts)-1] {
		out = append(out, handbook.FolderName(folder))
	}
	return out
}

// language is the folder of an entry in errors/ or security/, like "php".
func language(e entry) string { return strings.Split(e.Path, "/")[1] }

// IsCheck says whether it is a security check.
func (e entry) IsCheck() bool { return strings.HasPrefix(e.Path, "security/") }

// group is all entries of one language.
type group struct {
	ID      string
	Title   string
	Entries []entry
}

func load(files fs.FS, url string) (*site, error) {
	errs, err := handbook.LoadErrors(files)
	if err != nil {
		return nil, err
	}
	checks, err := handbook.LoadChecks(files)
	if err != nil {
		return nil, err
	}
	s := &site{files: files, URL: url, checks: checks}
	for _, e := range errs {
		p := entry{Path: "errors/" + e.ID, Title: e.Title, Example: e.Examples[0], WhyTitle: "Cause",
			Why: markdown(e.Cause), Fix: markdown(e.Fix), Links: e.Links, Summary: summary(e.Cause)}
		for _, pattern := range e.Patterns {
			p.matchText = append(p.matchText, pattern.String())
		}
		p.Message = message(p.matchText, p.Example)
		p.search = searchItem{p.Path, p.Title, strings.Join(p.Labels(), " / "), p.matchText, e.Examples, e.Cause, e.Fix}
		if err := s.addEvidence(&p, e.ID); err != nil {
			return nil, err
		}
		s.Errors = append(s.Errors, p)
	}
	for _, c := range checks {
		p := entry{Path: c.ID, Title: c.Title, Example: c.Unsafe[0], WhyTitle: "Risk", Why: markdown(c.Risk),
			Fix: markdown(c.Fix), Unsafe: c.Unsafe, Safe: c.Safe, Links: c.Links, Summary: summary(c.Risk)}
		for _, pattern := range c.Patterns {
			p.matchText = append(p.matchText, pattern.String())
		}
		p.search = searchItem{p.Path, p.Title, "Security / " + strings.Join(p.Labels(), " / "), p.matchText, c.Unsafe, c.Risk, c.Fix}
		if err := s.addEvidence(&p, c.ID); err != nil {
			return nil, err
		}
		s.Checks = append(s.Checks, p)
	}
	addNear(s.Errors)
	addNear(s.Checks)
	return s, nil
}

// message returns what the patterns find in the example, without the parts around it
// that are different for everybody.
func message(patterns []string, example string) string {
	for _, p := range patterns {
		if m := regexp.MustCompile(p).FindString(example); m != "" {
			return strings.TrimRight(m, " :[('\"")
		}
	}
	return example
}

var tested = regexp.MustCompile(`(?m)^Tested on [0-9-]+ with (.+)\.$`)

func (s *site) addEvidence(e *entry, id string) error {
	data, err := fs.ReadFile(s.files, "labs/evidence/"+id+".md")
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	e.Evidence = true
	if m := tested.FindSubmatch(data); m != nil {
		e.TestedOn = string(m[1])
	}
	return nil
}

// summary makes one line of plain text for search engines, which show about 160 characters.
func summary(text string) string {
	words := strings.Fields(strings.ReplaceAll(text, "`", ""))
	out := ""
	for _, w := range words {
		if len(out)+len(w) > 155 {
			return out + " …"
		}
		out = strings.TrimSpace(out + " " + w)
	}
	return out
}

// groups sorts entries by language. The largest group comes first.
func groups(entries []entry) []group {
	var out []group
	for _, e := range entries {
		id := language(e)
		i := 0
		for i < len(out) && out[i].ID != id {
			i++
		}
		if i == len(out) {
			out = append(out, group{ID: id, Title: handbook.FolderName(id)})
		}
		out[i].Entries = append(out[i].Entries, e)
	}
	for i := range out {
		for j := i; j > 0 && len(out[j].Entries) > len(out[j-1].Entries); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// page is what a template gets.
type page struct {
	Site        *site
	Path        string // where the page is, like "errors/"; empty for the start page
	Root        string // the way from there to the start page, like "../"
	URL         string // its full address
	Title       string
	Description string
	Groups      []group
	Entry       entry
	Systems     []system
	Hint        string // example words for the search in a list
	Policy      string // what the browser allows the page to do, see checkPolicy
}

// In says whether the page belongs to a part of the website, like "errors/".
func (p page) In(part string) bool { return strings.HasPrefix(p.Path, part) }

// Languages and Lists say what the page check/ can read.
func (p page) Languages() string { return check.Languages(p.Site.checks) }
func (p page) Lists() string     { return packages.Formats }

// Search says whether the page needs the small search at the top. The start page and the
// lists have a larger one.
func (p page) Search() bool {
	start := p.Path == "" && p.Title != notFound
	return !start && p.Hint == ""
}

const notFound = "This page doesn't exist"

// build returns every file of the website.
func (s *site) build() (map[string][]byte, error) {
	files := map[string][]byte{}
	var addresses []string
	add := func(name, template string, p page) error {
		p.Site, p.URL = s, s.URL+p.Path
		if p.Root == "" {
			p.Root = strings.Repeat("../", strings.Count(p.Path, "/"))
		}
		if p.Root == "" {
			p.Root = "./"
		}
		if name != "404.html" {
			addresses = append(addresses, p.URL)
		}
		data, err := render(template, p)
		files[name] = data
		return err
	}

	err := errors.Join(
		add("index.html", "start.html", page{Title: "Oopsdex: paste your error, get the fix", Groups: groups(s.Errors), Systems: systems,
			Description: "Paste an error from your app and see what it means and how to fix it. Free and open source."}),
		add("errors/index.html", "list.html", page{Path: "errors/", Title: "All errors", Groups: groups(s.Errors), Hint: "module, port",
			Description: fmt.Sprintf("%d errors, explained in simple words: the cause and the fix.", len(s.Errors))}),
		add("security/index.html", "list.html", page{Path: "security/", Title: "All security checks", Groups: groups(s.Checks), Hint: "SQL, HTML",
			Description: fmt.Sprintf("%d security problems in code: the risk, and how to write it safely.", len(s.Checks))}),
		add("install/index.html", "install.html", page{Path: "install/", Title: "Install Oopsdex", Systems: systems,
			Description: "Download Oopsdex for Windows, macOS or Linux, or install it with one command. Free and open source."}),
		add("check/index.html", "check.html", page{Path: "check/", Title: "Check your project for security problems", Policy: checkPolicy,
			Description: "Open a folder, a ZIP or a lock file and see passwords, risky code and packages with known problems. Your code stays on your device."}),
		// GitHub shows it for every wrong address, so it needs full links.
		add("404.html", "missing.html", page{Root: s.URL, Title: notFound}),
	)
	for _, e := range append(append([]entry{}, s.Errors...), s.Checks...) {
		title := e.Title
		if e.Message != "" && len(e.Message) <= 90 {
			title = e.Message // people search for the message
		}
		err = errors.Join(err, add(e.Path+"/index.html", "entry.html",
			page{Path: e.Path + "/", Title: title, Description: e.Summary, Entry: e}))
	}
	if err != nil {
		return nil, err
	}

	files["sitemap.xml"] = sitemap(addresses)
	if files["search.json"], err = s.searchData(); err != nil {
		return nil, err
	}
	// The search is the one that our Discord bot uses.
	for name, from := range map[string]string{"search.js": "bot/search.js", "logo.svg": "docs/logo.svg",
		"dashboard.png": "docs/dashboard.png"} {
		if files[name], err = fs.ReadFile(s.files, from); err != nil {
			return nil, err
		}
	}
	if files["check/data.json"], err = s.checkData(); err != nil {
		return nil, err
	}
	maps.Copy(files, s.pictures)
	maps.Copy(files, s.program)
	err = fs.WalkDir(staticFiles, "static", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files[strings.TrimPrefix(name, "static/")], err = staticFiles.ReadFile(name)
		return err
	})
	addVersion(files)
	return files, err
}

// addVersion lets the pages ask for "style.css?v=1a2b3c4d" instead of "style.css". Browsers
// keep files for a while, and the new name stops them from mixing a new page with old files.
func addVersion(files map[string][]byte) {
	kept := []string{"style.css", "page.js", "search.js", "search.json", "check/report.js", "check/worker.js", "check/run.js",
		"check/files.js", "check/data.json", "check/program.wasm.gz", "check/wasm_exec.js"}
	hash := sha256.New()
	for _, name := range kept {
		hash.Write(files[name])
	}
	version := fmt.Sprintf("?v=%x", hash.Sum(nil)[:4])
	var names []string
	for _, name := range kept {
		names = append(names, path.Base(name)+`"`, path.Base(name)+version+`"`)
	}
	add := strings.NewReplacer(names...)
	for name, data := range files {
		ours := path.Ext(name) == ".js" && name != "check/wasm_exec.js"
		if ours || path.Ext(name) == ".html" {
			files[name] = []byte(add.Replace(string(data)))
		}
	}
}

// sitemap lists all pages for search engines.
func sitemap(addresses []string) []byte {
	var out bytes.Buffer
	out.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" +
		`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, a := range addresses {
		fmt.Fprintf(&out, "<url><loc>%s</loc></url>\n", template.HTMLEscapeString(a))
	}
	out.WriteString("</urlset>\n")
	return out.Bytes()
}

// searchData is every error and security check, for the search.
func (s *site) searchData() ([]byte, error) {
	var out struct {
		Errors []searchItem `json:"errors"`
		Checks []searchItem `json:"checks"`
	}
	for _, e := range s.Errors {
		out.Errors = append(out.Errors, e.search)
	}
	for _, c := range s.Checks {
		out.Checks = append(out.Checks, c.search)
	}
	return json.Marshal(out)
}

var functions = template.FuncMap{
	// before and after are the parts of an example around the message.
	"before":    func(e entry) string { b, _, _ := strings.Cut(e.Example, e.Message); return b },
	"after":     func(e entry) string { _, a, _ := strings.Cut(e.Example, e.Message); return a },
	"checksums": func() string { return newest + "checksums.txt" },
	"short":     func(link string) string { return strings.TrimSuffix(strings.TrimPrefix(link, "https://"), "/") },
}

func render(name string, p page) ([]byte, error) {
	t, err := template.New(path.Base(name)).Funcs(functions).ParseFS(pageFiles, "pages/layout.html", "pages/icons.html", "pages/"+name)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	err = t.ExecuteTemplate(&buf, "layout.html", p)
	return buf.Bytes(), err
}
