package dashboard

import (
	"fmt"
	"strings"
)

const (
	minColumns, minRows = 36, 8 // smaller windows only get a message
	maxText             = 92    // longer lines are hard to read
)

// page is the text of a tab. It can be longer than the window.
type page struct {
	lines []line
	items []lineRange // which lines belong to each item of a list
}

type lineRange struct{ first, last int }

// Draw returns the rows of the window from top to bottom.
func (s *Screen) Draw() []line {
	if s.columns < minColumns || s.rows < minRows {
		out := line{{"Make the window larger to see the dashboard. q quits.", plain}}.wrap(s.columns)
		return fill(out, s.rows)
	}
	v := s.tabs[s.active]
	p, rows := s.page(), s.bodyRows()
	top := v.top
	if v.open {
		top = v.openTop
	}

	out := []line{s.header(), s.tabTitles(), s.rule("")}
	if s.tall() {
		out = []line{s.header(), nil, s.tabTitles(), s.rule(""), nil}
	}
	out = append(out, fill(p.lines[min(top, len(p.lines)):], rows)...)
	position := ""
	if len(p.lines) > rows {
		position = fmt.Sprintf(" %d%% ", 100*(top+rows)/len(p.lines))
		switch {
		case top == 0:
			position = " ↓ more "
		case top+rows >= len(p.lines):
			position = " end "
		}
	}
	out = append(out, s.rule(position))
	return append(out, s.keys()...)
}

// fill returns exactly this many rows.
func fill(lines []line, rows int) []line {
	out := make([]line, max(0, rows))
	copy(out, lines)
	return out
}

// bodyRows is how many rows are left for the list or the open item.
func (s *Screen) bodyRows() int {
	rows := s.rows - 4 - len(s.keys())
	if s.tall() {
		rows -= 2
	}
	return max(1, rows)
}

// tall reports whether there is room for empty rows around the tab titles.
func (s *Screen) tall() bool { return s.rows >= 26 }

func (s *Screen) header() line {
	left := line{{" Oopsdex  ", strong}}
	if s.data == nil {
		return left
	}
	left = append(left, span{clean(s.data.Name), plain}).cut(s.columns - 1)
	return s.between(left, line{{strings.Join(s.data.Frameworks, ", ") + " ", faint}})
}

// between puts one text on the left and one on the right, if both fit.
func (s *Screen) between(left, right line) line {
	space := s.columns - left.width() - right.width()
	if space < 2 {
		return left
	}
	return append(append(left, span{strings.Repeat(" ", space), plain}), right...)
}

func (s *Screen) tabTitles() line {
	out := s.tabNames(true)
	if out.width() > s.columns {
		out = s.tabNames(false)
	}
	if s.reading && s.data != nil {
		out = append(out, span{" Reading…", accent})
	}
	return out.cut(s.columns)
}

// tabNames is the names of all tabs. In a narrow window the others are only a number.
func (s *Screen) tabNames(all bool) line {
	out := line{{" ", plain}}
	for i, name := range []string{"Errors", "Security", "Requests"} {
		title, st := fmt.Sprintf(" %d %s ", i+1, name), faint
		if tab := s.tab(i); tab != nil && (i != requestsPage || len(tab.items) > 0) {
			title = fmt.Sprintf(" %d %s (%d) ", i+1, name, len(tab.items))
		}
		if i == s.active {
			st = tabOpen
		} else if !all {
			title = fmt.Sprintf(" %d ", i+1)
		}
		out = append(out, span{title, st}, span{" ", plain})
	}
	return out
}

func (s *Screen) rule(right string) line {
	return line{{strings.Repeat("─", max(0, s.columns-width(right)-2*min(1, len(right)))), faint},
		{right, plain}, {strings.Repeat("─", 2*min(1, len(right))), faint}}
}

// keys lists the keys that work now, on two rows if the window is narrow.
func (s *Screen) keys() []line {
	hints := [][2]string{{"↑↓ jk", "move"}, {"Enter", "open"}, {"Tab", "switch"}, {"r", "read again"}, {"q", "quit"}}
	if v := s.tabs[s.active]; v.open {
		hints = [][2]string{{"↑↓ jk", "scroll"}, {"Esc", "back"}, {"Tab", "switch"}, {"r", "read again"}, {"q", "quit"}}
	} else if tab := s.tab(s.active); tab == nil || len(tab.items) == 0 {
		hints = [][2]string{{"↑↓ jk", "scroll"}, {"Tab", "switch"}, {"r", "read again"}, {"q", "quit"}}
	}
	rows := []line{nil}
	for _, h := range hints {
		if h[0] == "r" && s.active == requestsPage {
			continue // new requests appear without it
		}
		row := &rows[len(rows)-1]
		if row.width()+width(h[0]+h[1])+4 > s.columns && len(rows) < 2 {
			rows = append(rows, nil)
			row = &rows[1]
		}
		*row = append(*row, span{"  ", plain}, span{h[0], strong}, span{" " + h[1], faint})
	}
	for i := range rows {
		rows[i] = rows[i].cut(s.columns)
	}
	return rows
}

// page lays out what the active tab shows.
func (s *Screen) page() page {
	tab, v := s.tab(s.active), s.tabs[s.active]
	if tab == nil {
		return page{lines: []line{{{"  Reading the project…", plain}}}}
	}
	switch {
	case len(tab.items) == 0:
		return page{lines: s.layout(tab.notes)}
	case v.open:
		it := tab.items[v.selected]
		lines := s.title(it, false)
		lines = append(lines, s.facts(it, plain), nil)
		return page{lines: append(lines, s.layout(it.detail)...)}
	}

	// With enough room, an empty line between the items makes them easier to read.
	roomy := 3*len(tab.items) <= s.bodyRows()
	var p page
	for i, it := range tab.items {
		first := len(p.lines)
		selected := i == v.selected
		p.lines = append(p.lines, s.title(it, selected)[0].cut(s.columns-1))
		st := faint
		if selected {
			st = accent
		}
		facts := s.facts(it, faint)
		facts[0] = span{" " + mark(selected) + "  ", st}
		p.lines = append(p.lines, facts)
		p.items = append(p.items, lineRange{first, first + 1})
		if roomy {
			p.lines = append(p.lines, nil)
		}
	}
	notes := s.layout(tab.notes)
	if roomy && len(notes) > 0 && len(notes[0]) == 0 {
		notes = notes[1:]
	}
	p.lines = append(p.lines, notes...)
	return p
}

// mark is the bar in front of the selected item. It isn't only a color, so it
// also works without colors.
func mark(selected bool) string {
	if selected {
		return "▌"
	}
	return " "
}

// title returns the title of an item. In a list only the first line is used.
func (s *Screen) title(it item, selected bool) []line {
	st := strong
	bar := line{{" " + mark(selected), accent}, {"● ", it.dot}}
	if selected {
		st = accent
	}
	if !selected && !s.tabs[s.active].open {
		st = plain
	}
	text := line{{clean(it.title), st}}
	if !s.tabs[s.active].open {
		return []line{append(bar, text...)}
	}
	var out []line
	for i, l := range text.wrap(s.textColumns()) {
		if i > 0 {
			bar = line{{"    ", plain}}
		}
		out = append(out, append(append(line{}, bar...), l...))
	}
	return out
}

// facts returns the line below a title: how often and where. In a narrow window
// the file name matters more than the rest.
func (s *Screen) facts(it item, st style) line {
	facts := it.facts
	room := s.columns - 5
	file := clean(it.file)
	if file == "" {
		for len(facts) > 1 && width(strings.Join(facts, " · ")) > room {
			facts = facts[:len(facts)-1]
		}
		return line{{"    ", plain}, {clean(strings.Join(facts, " · ")), st}}.cut(s.columns)
	}
	for len(facts) > 0 && width(strings.Join(facts, " · "))+3+min(width(file), 20) > room {
		facts = facts[:len(facts)-1]
	}
	text := ""
	if len(facts) > 0 {
		text = strings.Join(facts, " · ") + " · "
		if n := len(facts); n > 1 && n == len(it.facts) {
			text = strings.Join(facts, " · ") + ": "
		}
	}
	return line{{"    ", plain}, {clean(text) + cutPath(file, room-width(text)), st}}
}

func (s *Screen) textColumns() int { return min(s.columns-6, maxText) }

// layout turns blocks into lines that fit the window.
func (s *Screen) layout(blocks []block) []line {
	var out []line
	add := func(indent int, lines ...line) {
		for _, l := range lines {
			if len(l) > 0 {
				l = append(line{{strings.Repeat(" ", indent), plain}}, l...)
			}
			out = append(out, l)
		}
	}
	for i, b := range blocks {
		columns, indent := s.textColumns(), 4
		if i > 0 && blocks[i-1].kind == place && (b.kind == literal || b.kind == remark) {
			columns, indent = columns-2, 6 // it belongs to the place above
		}
		text := strings.ReplaceAll(b.text, "\n", " ")
		switch b.kind {
		case heading:
			add(2, line{{clean(text), strong}}.wrap(columns)...)
		case paragraphs:
			add(4, markdown(b.text, columns, s.color)...)
		case literal:
			add(indent, line{{clean(text), code}}.wrap(columns)...)
		case source:
			for _, text := range strings.Split(b.text, "\n") {
				text = clean(text)
				body := strings.TrimLeft(text, " ")
				hang := min(len(text)-len(body), columns/2)
				add(indent+hang, line{{body, code}}.wrap(columns-hang)...)
			}
		case place:
			add(4, line{{clean(text), plain}}.wrap(columns)...)
		case remark:
			for _, l := range markdown(b.text, columns, s.color) {
				for i := range l {
					if l[i].style == plain {
						l[i].style = faint
					}
				}
				add(indent, l)
			}
		case gap:
			out = append(out, nil)
		}
	}
	return out
}
