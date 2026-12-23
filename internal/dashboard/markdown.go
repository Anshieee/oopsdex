package dashboard

import (
	"regexp"
	"strings"
)

var listMark = regexp.MustCompile(`^ *([0-9]+\.|-) `)

// markdown lays out the small part of Markdown that the handbook uses:
// paragraphs, lists, `code` and ``` blocks. Handbook files are wrapped by hand
// at 90 characters, so the lines of a paragraph are joined first.
func markdown(text string, columns int, color bool) []line {
	var out []line
	para, hang := "", 0 // hang is how far the lines after the first one are indented
	flush := func() {
		if para == "" {
			return
		}
		start := para[:hang] // the list mark, or only spaces
		for _, l := range inline(para[hang:], color).wrap(columns - hang) {
			if start != "" {
				l = append(line{{start, plain}}, l...)
			}
			out = append(out, l)
			start = strings.Repeat(" ", hang)
		}
		para = ""
	}

	inCode := false
	for _, raw := range strings.Split(text, "\n") {
		raw = strings.TrimRight(clean(raw), " ")
		body := strings.TrimLeft(raw, " ")
		switch {
		case strings.HasPrefix(body, "```"):
			flush()
			inCode = !inCode
		case inCode:
			out = append(out, line{{raw, code}}.wrap(columns)...)
		case body == "":
			flush()
			out = append(out, nil)
		case para == "" || strings.HasSuffix(para, ":") || listMark.MatchString(raw):
			// After a colon, the handbook puts a command on its own line.
			flush()
			para, hang = raw, len(raw)-len(body)
			if mark := listMark.FindString(raw); mark != "" {
				hang = len(mark)
			}
		default:
			para += " " + body
		}
	}
	flush()
	return out
}

// inline gives `code` its own color. Without colors the marks stay, because
// then nothing else shows where a command starts and ends.
func inline(text string, color bool) line {
	if !color {
		return line{{text, plain}}
	}
	var out line
	for i, part := range strings.Split(text, "`") {
		if part == "" {
			continue
		}
		s := plain
		if i%2 == 1 {
			s = code
		}
		out = append(out, span{part, s})
	}
	return out
}
