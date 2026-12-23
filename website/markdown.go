package main

import (
	"html"
	"html/template"
	"regexp"
	"strings"
)

var (
	listMark = regexp.MustCompile(`^( *)([0-9]+\.|-) `)
	// A command at the end of a sentence, like "Create a key: `php artisan key:generate`".
	lastCommand = regexp.MustCompile("^(.*[^`]:) `([^`]+)`$")
)

// markdown turns the small part of Markdown that the handbook uses into HTML:
// paragraphs, lists, `code` and ``` blocks. Everything else stays plain text, so an
// entry can't bring its own HTML.
func markdown(text string) template.HTML {
	var out strings.Builder
	type list struct {
		indent int
		tag    string
	}
	var open []list // the lists we are in, the outer one first
	var para []string
	flush := func() {
		if len(para) > 0 {
			out.WriteString(paragraph(strings.Join(para, " ")))
			para = nil
		}
	}
	// leave closes the lists that text with this indent isn't part of.
	leave := func(indent int) {
		for len(open) > 0 && open[len(open)-1].indent >= indent {
			out.WriteString("</li></" + open[len(open)-1].tag + ">\n")
			open = open[:len(open)-1]
		}
	}

	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], " ")
		body := strings.TrimLeft(line, " ")
		indent := len(line) - len(body)
		mark := listMark.FindStringSubmatch(line)
		switch {
		case strings.HasPrefix(body, "```"):
			flush()
			leave(indent)
			var code []string
			for i++; i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```"); i++ {
				code = append(code, cutIndent(lines[i], indent))
			}
			out.WriteString(codeBlock(strings.Join(code, "\n")))
		case body == "":
			flush()
		case mark != nil:
			flush()
			tag := "ol"
			if mark[2] == "-" {
				tag = "ul"
			}
			leave(indent + 1)
			if n := len(open); n > 0 && open[n-1].indent == indent {
				out.WriteString("</li>\n<li>")
			} else {
				out.WriteString("<" + tag + "><li>")
				open = append(open, list{indent, tag})
			}
			para = []string{body[len(mark[2])+1:]}
		default:
			if len(para) == 0 {
				leave(indent)
			}
			para = append(para, body)
		}
	}
	flush()
	leave(0)
	return template.HTML(out.String())
}

func cutIndent(line string, n int) string {
	for ; n > 0 && strings.HasPrefix(line, " "); n-- {
		line = line[1:]
	}
	return line
}

// paragraph gives a command at the end its own box, with a button to copy it.
func paragraph(text string) string {
	if m := lastCommand.FindStringSubmatch(text); m != nil && strings.Count(m[1], "`")%2 == 0 {
		return "<p>" + inline(m[1]) + "</p>\n" + codeBlock(m[2])
	}
	if code := strings.Trim(text, "`"); len(code) == len(text)-2 && !strings.Contains(code, "`") {
		return codeBlock(code)
	}
	return "<p>" + inline(text) + "</p>\n"
}

func inline(text string) string {
	parts := strings.Split(text, "`")
	for i, p := range parts {
		parts[i] = html.EscapeString(p)
		if i%2 == 1 {
			parts[i] = "<code>" + parts[i] + "</code>"
		}
	}
	return strings.Join(parts, "")
}

func codeBlock(code string) string {
	return "<div class=\"code\"><pre><code>" + html.EscapeString(code) + "</code></pre></div>\n"
}
