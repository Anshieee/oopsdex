package requests

import (
	"encoding/base64"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// hidden replaces a secret.
const hidden = "[hidden]"

// secretNames are parts of names whose value is a secret. Names are compared in lower
// case and without signs, so "api_key" and "X-Api-Key" are the same.
var secretNames = []string{
	"password", "passwd", "passphrase", "passcode", "passwort", "contraseña", "motdepasse", "senha", "pwd",
	"secret", "token", "apikey", "accesskey", "privatekey", "encryptionkey", "credential", "authorization",
	"csrf", "xsrf", "jwt", "cookie", "sessionid", "sessid", "signature", "recoverycode", "otp",
	"cardnumber", "creditcard", "cvv", "cvc", "iban", "ssn",
}

// exactNames are too short to look for inside of other names.
var exactNames = []string{"pass", "pin", "auth", "session", "sid", "key", "sig"}

func isSecret(name string) bool {
	name = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, name)
	return slices.Contains(exactNames, name) || strings.HasSuffix(name, "session") ||
		slices.ContainsFunc(secretNames, func(part string) bool { return strings.Contains(name, part) })
}

// hider hides the secrets of one request and its answer.
type hider struct {
	found []string
}

// remember keeps a secret, so it is hidden in other places too.
func (h *hider) remember(secret string) {
	const most = 500
	// Hiding every "password" because that is somebody's password helps nobody.
	if len(secret) < 4 || secret == hidden || len(h.found) >= most || slices.Contains(secretNames, strings.ToLower(secret)) {
		return
	}
	h.found = append(h.found, secret)
}

// rememberLong is for cookies and headers. Many of them hold a common word, like "dark".
func (h *hider) rememberLong(secret string) {
	if len(secret) >= 16 {
		h.remember(secret)
	}
}

// known hides the secrets that were found before, also in the forms that they get in a
// link, a web page or JSON.
func (h *hider) known(text string) string {
	if len(h.found) == 0 || text == "" {
		return text
	}
	var forms []string
	for _, s := range h.found {
		quoted := quote(s)
		forms = append(forms, s, url.QueryEscape(s), url.PathEscape(s), html.EscapeString(s), quoted[1:len(quoted)-1])
	}
	slices.SortFunc(forms, func(a, b string) int { return len(b) - len(a) }) // the longest first
	var pairs []string
	for _, f := range forms {
		pairs = append(pairs, f, hidden)
	}
	return strings.NewReplacer(pairs...).Replace(text)
}

// headers returns the headers as lines.
func (h *hider) headers(header http.Header) []string {
	var lines []string
	for name, values := range header {
		for _, v := range values {
			lines = append(lines, name+": "+h.header(name, v))
		}
	}
	slices.Sort(lines)
	return lines
}

func (h *hider) header(name, value string) string {
	switch name {
	case "Cookie":
		cookies := strings.Split(value, ";")
		for i, c := range cookies {
			cookies[i] = h.cookie(strings.TrimSpace(c))
		}
		return strings.Join(cookies, "; ")
	case "Set-Cookie":
		// What comes after the value is about the cookie, and good to know.
		cookie, rest, more := strings.Cut(value, ";")
		if cookie = h.cookie(cookie); more {
			cookie += ";" + rest
		}
		return cookie
	case "Authorization", "Proxy-Authorization":
		scheme, secret, ok := strings.Cut(value, " ")
		if !ok {
			h.rememberLong(value)
			return hidden
		}
		h.rememberLong(secret)
		if login, err := base64.StdEncoding.DecodeString(secret); err == nil && strings.EqualFold(scheme, "basic") {
			_, password, _ := strings.Cut(string(login), ":")
			h.remember(password)
		}
		return scheme + " " + hidden
	case "Location", "Referer", "Content-Location":
		return h.url(value)
	}
	if isSecret(name) && value != "" {
		h.rememberLong(value)
		return hidden
	}
	return h.text(value)
}

func (h *hider) cookie(c string) string {
	name, value, ok := strings.Cut(c, "=")
	if !ok || value == "" {
		if !ok && c != "" {
			return hidden // a value without a name
		}
		return c
	}
	h.rememberLong(value)
	if plain, err := url.QueryUnescape(value); err == nil {
		h.rememberLong(plain) // Laravel's XSRF-TOKEN comes back like this in a header
	}
	return name + "=" + hidden
}

var uuid = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)

// url hides secrets in a link, also if it isn't a correct one.
func (h *hider) url(link string) string {
	path, query, hasQuery := strings.Cut(link, "?")
	path = h.text(path)
	segments := strings.Split(path, "/")
	for i, s := range segments {
		// Long random parts are often a secret, like in a link for a new password.
		if len(s) >= 32 && !uuid.MatchString(s) && strings.ContainsAny(s, "0123456789") && !strings.ContainsAny(s, ". %") {
			h.remember(s)
			segments[i] = hidden
		}
	}
	path = strings.Join(segments, "/")
	if !hasQuery {
		return path
	}
	query, fragment, hasFragment := strings.Cut(query, "#")
	pairs := strings.Split(query, "&")
	for i, pair := range pairs {
		pairs[i] = h.pair(pair)
	}
	out := path + "?" + strings.Join(pairs, "&")
	if hasFragment {
		parts := strings.Split(fragment, "&")
		for i, pair := range parts {
			parts[i] = h.pair(pair)
		}
		out += "#" + strings.Join(parts, "&")
	}
	return out
}

func (h *hider) pair(pair string) string {
	name, value, _ := strings.Cut(pair, "=")
	plainName, plainValue := unescape(name), unescape(value)
	// "code" is what a login with Google or GitHub sends back.
	if value != "" && (isSecret(plainName) || plainName == "code" && len(value) >= 12) {
		h.remember(plainValue)
		return name + "=" + hidden
	}
	if safe := h.text(plainValue); safe != plainValue {
		return name + "=" + safe
	}
	return pair
}

func unescape(text string) string {
	if plain, err := url.QueryUnescape(text); err == nil {
		return plain
	}
	return text
}

var (
	// shapes are secrets that can be recognized without a name.
	shapes = regexp.MustCompile(`eyJ[\w-]{8,}\.[\w-]*(?:\.[\w-]*)*` + // JWT
		`|\b(?:sk|pk|rk|whsec)_(?:live_|test_)?\w{16,}|\bsk-[\w-]{20,}` + // Stripe, AI services
		`|\bgh[pousr]_\w{20,}|\bgithub_pat_\w{20,}|\bglpat-[\w-]{16,}|\bxox[abeprs]-[\w-]{10,}` +
		`|\b(?:AKIA|ASIA)[0-9A-Z]{16}\b|\bAIza[\w-]{30,}` +
		`|(?s:-----BEGIN [A-Z ]*PRIVATE KEY-----.*?(?:-----END [A-Z ]*PRIVATE KEY-----|$))`)
	bearer = regexp.MustCompile(`(?i)\b((?:bearer|basic) +)([\w.~+/=-]{12,})`)
	login  = regexp.MustCompile(`(://[^\s/:@"'<>]*:)([^\s/@"'<>]+)@`)

	// named is a name and its value, like in code, settings, or JSON inside of a web page.
	named = regexp.MustCompile(`(?i)([\pL\pN_.\[\]-]*(?:` + looseNames() + `)[\pL\pN_.\[\]-]*)` +
		`((?:\\*["']|&quot;|&#0?3[49];)?\s*(?:=>|[:=])\s*)` +
		`(\\+"(?s:.*?)(?:\\+"|$)|"(?:[^"\\]|\\.)*(?:"|$)|'(?:[^'\\]|\\.)*(?:'|$)|&quot;(?s:.*?)(?:&quot;|$)|&#0?34;(?s:.*?)(?:&#0?34;|$)|[^\s"'&,;<>(){}\[\]]+)`)

	tag       = regexp.MustCompile(`(?i)<(?:input|meta|button)\b(?:"[^"]*"|'[^']*'|[^>"'])*(?:>|$)`)
	attribute = regexp.MustCompile(`([\w:-]+)(\s*=\s*)("[^"]*(?:"|$)|'[^']*(?:'|$)|[^\s"'>]+)`)
	element   = regexp.MustCompile(`<([\w:.-]+)((?:\s[^<>]*)?>)([^<]+)`)
)

// looseNames allows signs between the words of a name: "api_key" and "api-key".
func looseNames() string {
	var parts []string
	for _, n := range secretNames {
		n = regexp.MustCompile(`(api|access|private|encryption|card|recovery|session|credit)`).ReplaceAllString(n, `$1[_ -]?`)
		parts = append(parts, n)
	}
	return strings.Join(parts, "|")
}

// text hides secrets in text of any kind.
func (h *hider) text(text string) string {
	text = shapes.ReplaceAllStringFunc(text, func(s string) string { h.remember(s); return hidden })
	text = replace(bearer, text, func(m []string) string { h.remember(m[2]); return m[1] + hidden })
	text = replace(login, text, func(m []string) string { h.remember(m[2]); return m[1] + hidden + "@" })
	text = tag.ReplaceAllStringFunc(text, h.tag)
	text = replace(element, text, func(m []string) string {
		if !isSecret(m[1]) || strings.TrimSpace(m[3]) == "" {
			return m[0]
		}
		h.remember(strings.TrimSpace(html.UnescapeString(m[3])))
		return "<" + m[1] + m[2] + hidden
	})
	return replace(named, text, func(m []string) string {
		value := strings.Trim(html.UnescapeString(strings.ReplaceAll(m[3], `\`, "")), `"'`)
		switch strings.ToLower(value) {
		case "", "null", "none", "true", "false", "undefined", hidden, "hidden":
			return m[0]
		}
		h.rememberLong(value)
		return m[1] + m[2] + hidden
	})
}

// tag hides what is in a form field for a secret, and tokens that a page keeps for its
// own scripts.
func (h *hider) tag(tag string) string {
	secret := false
	for _, a := range attribute.FindAllStringSubmatch(tag, -1) {
		value := strings.Trim(a[3], `"'`)
		switch strings.ToLower(a[1]) {
		case "name", "id", "property":
			secret = secret || isSecret(value)
		case "type":
			secret = secret || strings.EqualFold(value, "password")
		}
	}
	if !secret {
		return tag
	}
	return replace(attribute, tag, func(a []string) string {
		value := html.UnescapeString(strings.Trim(a[3], `"'`))
		if name := strings.ToLower(a[1]); name != "value" && name != "content" || value == "" {
			return a[0]
		}
		h.remember(value)
		return a[1] + a[2] + `"` + hidden + `"`
	})
}

// replace is ReplaceAllStringFunc with the groups of each match.
func replace(re *regexp.Regexp, text string, with func(groups []string) string) string {
	var b strings.Builder
	last := 0
	for _, at := range re.FindAllStringSubmatchIndex(text, -1) {
		groups := make([]string, len(at)/2)
		for i := range groups {
			if at[2*i] >= 0 {
				groups[i] = text[at[2*i]:at[2*i+1]]
			}
		}
		b.WriteString(text[last:at[0]])
		b.WriteString(with(groups))
		last = at[1]
	}
	return b.String() + text[last:]
}
