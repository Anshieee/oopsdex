package watch

import (
	"net/netip"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// found is one address in a line of code.
type found struct {
	host     string // in lowercase; empty if it is put together while the app runs
	plain    bool   // without encryption
	disguise string // the name that a reader would think it is
}

// lineReader finds addresses in the lines of one file.
type lineReader struct {
	file string
	tag  string // the HTML tag that was opened last
}

var (
	// A part that the app fills in: {id}, ${id}, {{ id }}, #{id}, %s or $id.
	filledIn = `[$#]?\{\{?[^{}]*\}?\}|%[sdv]|\$\w+`
	filled   = regexp.MustCompile(filledIn)

	// In JSON and JavaScript, "/" can be written as "\/".
	withScheme = regexp.MustCompile(`(?i)([a-z][a-z0-9+]*):(?:\\?/){2}((?:` + filledIn + `|[^\s"'` + "`" + `<>{}()/?#\\,;|])*)`)

	// src="//cdn.shop.com/x.js" uses the scheme of the page.
	withoutScheme = regexp.MustCompile(`(?i)(?:["'(]|=)//([a-z0-9-]+(?:\.[a-z0-9-]+)*\.[a-z]{2,})(?::\d+)?[/"')?]`)

	// A number like 8.8.8.8 after a quote, "/", "@" or "=". Not a range like 8.0.0.0/8.
	bareIP = regexp.MustCompile(`["'/@=` + "`" + `](\d{1,3}(?:\.\d{1,3}){3})(?:/(?:\D|\d{3})|[:"'` + "`" + `\s]|$)`)

	// A name next to a word that says what it is: MAIL_HOST=smtp.shop.com,
	// env('MAIL_HOST', 'smtp.shop.com') or host: "smtp.shop.com".
	namedKey  = `(?i)(?:host|hostname|server|endpoint|relay)["'\]]*\s*(?:=>|:=|[:=,(])\s*`
	name      = `([a-z0-9-]+(?:\.[a-z0-9-]+)*\.[a-z][a-z0-9-]*[a-z0-9])`
	quotedKey = regexp.MustCompile(namedKey + "[\"'`]" + name + "(?::\\d+)?[\"'`/]")
	plainKey  = regexp.MustCompile(`^\s*(?:export\s+)?[\w.-]*` + namedKey + name + `(?::\d+)?\s*$`)

	// connect(("shop.com", 4444)) or Dial("tcp", "shop.com:4444")
	withPort = regexp.MustCompile(`(?i)["']` + name + `(?::\d{2,5}["']|["']\s*,\s*\d{2,5}\b)`)

	// "https://" + host, or "https://" . $host
	joined = regexp.MustCompile("^[\"'`]\\s*[+.]")

	openTag = regexp.MustCompile(`^<([A-Za-z][\w.-]*)`)
	// <a href="…">, 'href' => '…' or a text like [name](…)
	clicked = regexp.MustCompile(`(?:(?:^|\s):?(?:href|cite|placeholder)=["'{` + "`" + `]*|["'\s]href["']?\s*(?:=>|:)\s*["'` + "`" + `]|\]\()$`)
	loads   = regexp.MustCompile(`(?i)stylesheet|preload|preconnect|icon`)

	// Lines that only name an XML or JSON format.
	formatLine = regexp.MustCompile(`(?i)xmlns|<!DOCTYPE|"\$schema"|schemaLocation|xml:"|namespace|"@context"`)
	// Lines of a package file that only describe the package.
	aboutLine = regexp.MustCompile(`(?i)^\s*"?(homepage|bugs|issues|license|authors?|funding|documentation|docs|forum|wiki|source|chat|changelog|repository)"?\s*[:=]`)
)

// schemes are the ones that open a connection. The value says whether it is
// surely without encryption.
var schemes = map[string]bool{
	"http": true, "ws": true,
	"https": false, "wss": false, "ftp": false, "sftp": false, "ssh": false, "git": false, "git+ssh": false, "git+https": false,
	"smtp": false, "smtps": false, "mysql": false, "mariadb": false, "postgres": false, "postgresql": false,
	"redis": false, "rediss": false, "mongodb": false, "mongodb+srv": false, "amqp": false, "amqps": false,
	"mqtt": false, "mqtts": false, "tcp": false, "udp": false, "ldap": false, "ldaps": false, "grpc": false,
}

// formats are addresses that only name a format. Nothing connects to them.
var formats = []string{"www.w3.org", "schema.org", "json-schema.org", "ogp.me", "www.sitemaps.org"}

func (r *lineReader) read(line string) []found {
	var list []found
	rest := line
	if strings.Contains(line, "//") || strings.Contains(line, `\/\/`) {
		if formatLine.MatchString(line) || isPackageFile(path.Base(r.file)) && aboutLine.MatchString(line) {
			return nil
		}
		list = r.withScheme(line[:r.textAt(line)])
		// What was found is taken out, so that it isn't found again in another way.
		rest = withScheme.ReplaceAllStringFunc(line, func(s string) string { return strings.Repeat(" ", len(s)) })
	}
	r.tag = lastTag(line, r.tag)
	if !strings.Contains(rest, ".") {
		return list // no name or number of a computer
	}

	rest = rest[:r.textAt(rest)]
	add := func(re *regexp.Regexp) {
		for _, m := range re.FindAllStringSubmatchIndex(rest, -1) {
			host := strings.ToLower(rest[m[2]:m[3]])
			if !r.isLink(rest[:m[2]]) && (re == bareIP || hasRealEnd(host)) {
				list = append(list, found{host: host})
			}
		}
	}
	has := func(words ...string) bool {
		lower := strings.ToLower(rest)
		return slices.ContainsFunc(words, func(w string) bool { return strings.Contains(lower, w) })
	}
	if strings.Contains(rest, "//") {
		add(withoutScheme)
	}
	if strings.ContainsAny(rest, "0123456789") && !has("version", "v='", `v="`) {
		add(bareIP)
	}
	if has("host", "server", "endpoint", "relay") {
		add(quotedKey)
		if r.isSettings() {
			add(plainKey)
		}
	}
	if has("connect", "socket", "dial", "ssh", "smtp") {
		add(withPort)
	}
	return list
}

func (r *lineReader) withScheme(line string) []found {
	var list []found
	for _, m := range withScheme.FindAllStringSubmatchIndex(line, -1) {
		scheme := strings.ToLower(line[m[2]:m[3]])
		plain, ok := schemes[scheme]
		if !ok || r.isLink(line[:m[0]]) {
			continue
		}
		if m[4] == m[5] && !joined.MatchString(line[m[1]:]) {
			continue // the text "https://" alone, for example to compare with
		}
		f := parseHost(line[m[4]:m[5]])
		if slices.Contains(formats, f.host) {
			continue
		}
		f.plain = plain && f.host != ""
		list = append(list, f)
	}
	return list
}

// parseHost takes the host out of "user:password@host:port". Everything before
// the last "@" is only a name for logging in, even if it looks like a host.
func parseHost(text string) found {
	var f found
	text = filled.ReplaceAllString(text, "*")
	if at := strings.LastIndex(text, "@"); at >= 0 {
		user, _, _ := strings.Cut(text[:at], ":")
		if looksLikeHost(user) {
			f.disguise = user
		}
		text = text[at+1:]
	}
	if inner, ok := strings.CutPrefix(text, "["); ok {
		inner, _, _ = strings.Cut(inner, "]")
		if ip, err := netip.ParseAddr(inner); err == nil {
			f.host = ip.String()
		}
		return f
	}
	if end := strings.IndexFunc(text, notInHost); end >= 0 {
		text = text[:end] // the port, or a text that follows
	}
	host := strings.ToLower(strings.TrimSuffix(text, "."))
	if strings.HasSuffix(text, ".") && strings.Count(host, ".") == 0 {
		return found{} // "https://api." + region
	}

	// At least the last two parts must be there: "*.shop.com", but not "*.com".
	parts := strings.Split(host, ".")
	last := parts[max(0, len(parts)-2):]
	if host == "" || strings.Contains(strings.Join(last, "."), "*") && !gluedToName(last) || strings.HasSuffix(host, "-") {
		return found{}
	}
	f.host = host
	return f
}

func notInHost(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune(".-_*", r)
}

// gluedToName reports whether a filled-in part is directly before a name, like
// "*shop.com". That can be any address that ends with it.
func gluedToName(last []string) bool {
	return len(last) == 2 && !strings.Contains(last[1], "*") && strings.HasPrefix(last[0], "*") && len(last[0]) > 1
}

func looksLikeHost(s string) bool {
	_, end, ok := strings.Cut(s, ".")
	return ok && len(end) >= 2 && !strings.ContainsAny(s, "* ")
}

// isLink reports whether an address after this text is a link that a visitor
// clicks. The app doesn't open it. <link href=…> does load something.
func (r *lineReader) isLink(before string) bool {
	if before == "" || !strings.ContainsRune("\"'`{(=<", rune(before[len(before)-1])) {
		return false
	}
	near := before[max(0, len(before)-200):] // enough, and fast on very long lines
	if path.Ext(r.file) == ".py" && strings.HasSuffix(near, "<") {
		return true // the way to write a link in a description
	}
	if !clicked.MatchString(near) || loads.MatchString(near) {
		return false
	}
	tag := lastTag(before, r.tag)
	return tag != "link" && tag != "base"
}

// lastTag returns the HTML tag that was opened last in a text, or tag.
func lastTag(text, tag string) string {
	for range 20 { // not all of a line that has thousands of them
		i := strings.LastIndex(text, "<")
		if i < 0 {
			break
		}
		if m := openTag.FindStringSubmatch(text[i:]); m != nil {
			return m[1]
		}
		text = text[:i]
	}
	return tag
}

// textAt returns where the part of a line starts that is written for people: a
// comment at the end or, in Python, a whole line of a description. It returns the
// length of the line if there is none.
func (r *lineReader) textAt(line string) int {
	ext := path.Ext(r.file)
	if ext == ".py" && !strings.ContainsAny(line, `"'=(`) {
		return 0
	}
	mark := "//"
	switch {
	case r.isSettings() || slices.Contains([]string{".py", ".rb", ".sh", ".ps1"}, ext):
		mark = "#"
	case slices.Contains([]string{".html", ".css", ".json"}, ext):
		return len(line)
	}
	// Inside of quotes, the mark is a part of the code. An apostrophe in a text can
	// make this wrong. Then an address too many is shown, which is better than
	// hiding one.
	open := map[byte]bool{}
	for i := 0; i < len(line); i++ {
		switch c := line[i]; {
		case c == '"' || c == '\'' || c == '`':
			if open[c] {
				delete(open, c)
			} else {
				open[c] = true
			}
		case i > 0 && line[i-1] == ' ' && len(open) == 0 && strings.HasPrefix(line[i:], mark):
			return i
		}
	}
	return len(line)
}

func (r *lineReader) isSettings() bool {
	if strings.HasPrefix(path.Base(r.file), ".env") {
		return true
	}
	switch path.Ext(r.file) {
	case ".yml", ".yaml", ".toml", ".ini", ".conf", ".properties":
		return true
	}
	return false
}

// ends are the ones that most names on the internet have. Every end with two
// letters is a country. They tell shop.com from a name in code like user.name.
var ends = []string{
	"com", "net", "org", "info", "biz", "dev", "app", "cloud", "xyz", "online", "site", "top", "shop", "store",
	"tech", "live", "pro", "fun", "space", "website", "club", "link", "click", "icu", "gov", "edu", "email", "network",
}

func hasRealEnd(host string) bool {
	end := host[strings.LastIndex(host, ".")+1:]
	switch end {
	case "js", "ts", "py", "go", "rs", "sh", "id": // files, or a name in code like user.id
		return false
	}
	return len(end) == 2 || slices.Contains(ends, end)
}
