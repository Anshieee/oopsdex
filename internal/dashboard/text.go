package dashboard

import (
	"slices"
	"strings"
	"unicode"
)

// style is how a piece of text looks.
type style int

const (
	plain  style = iota
	strong       // titles and headings
	faint        // less important text
	code         // commands, code and log lines
	accent       // what is selected
	red          // the mark of an error
	yellow       // the mark of a possible security problem
	green        // the mark of a request that worked
	tabOpen
)

// span is a piece of text with one style, and line is one row of the screen.
type span struct {
	text  string
	style style
}

type line []span

func (l line) String() string {
	var b strings.Builder
	for _, s := range l {
		b.WriteString(s.text)
	}
	return b.String()
}

func (l line) width() int { return width(l.String()) }

// clean makes text from logs, code and file names safe to draw. Control
// characters could change the user's terminal, and invisible ones could show a
// name in another order than it is.
func clean(text string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t' || r == '\u2028' || r == '\u2029':
			return ' '
		case unicode.IsControl(r):
			return '?'
		case unicode.In(r, unicode.Cf, unicode.Variation_Selector):
			// This also takes joined emoji apart. Terminals don't agree on how
			// wide a joined one is, and that would break the layout.
			return -1
		}
		return r // broken UTF-8 arrives here as U+FFFD
	}, text)
}

// wide lists the characters that take two columns, as first and last of each
// range: Chinese, Japanese, Korean and emoji.
var wide = [][2]rune{
	{0x1100, 0x115F}, {0x231A, 0x231B}, {0x2329, 0x232A}, {0x23E9, 0x23EC}, {0x23F0, 0x23F0},
	{0x23F3, 0x23F3}, {0x25FD, 0x25FE}, {0x2614, 0x2615}, {0x2648, 0x2653}, {0x267F, 0x267F},
	{0x2693, 0x2693}, {0x26A1, 0x26A1}, {0x26AA, 0x26AB}, {0x26BD, 0x26BE}, {0x26C4, 0x26C5},
	{0x26CE, 0x26CE}, {0x26D4, 0x26D4}, {0x26EA, 0x26EA}, {0x26F2, 0x26F3}, {0x26F5, 0x26F5},
	{0x26FA, 0x26FA}, {0x26FD, 0x26FD}, {0x2705, 0x2705}, {0x270A, 0x270B}, {0x2728, 0x2728},
	{0x274C, 0x274C}, {0x274E, 0x274E}, {0x2753, 0x2755}, {0x2757, 0x2757}, {0x2795, 0x2797},
	{0x27B0, 0x27B0}, {0x27BF, 0x27BF}, {0x2B1B, 0x2B1C}, {0x2B50, 0x2B50}, {0x2B55, 0x2B55},
	{0x2E80, 0x303E}, {0x3041, 0x4DBF}, {0x4E00, 0xA4CF}, {0xA960, 0xA97F}, {0xAC00, 0xD7A3},
	{0xF900, 0xFAFF}, {0xFE10, 0xFE19}, {0xFE30, 0xFE6F}, {0xFF00, 0xFF60}, {0xFFE0, 0xFFE6},
	{0x16FE0, 0x18DFF}, {0x1AFF0, 0x1B2FF}, {0x1F004, 0x1F004}, {0x1F0CF, 0x1F0CF}, {0x1F18E, 0x1F18E},
	{0x1F191, 0x1F19A}, {0x1F200, 0x1F320}, {0x1F32D, 0x1F335}, {0x1F337, 0x1F37C}, {0x1F37E, 0x1F393},
	{0x1F3A0, 0x1F3CA}, {0x1F3CF, 0x1F3D3}, {0x1F3E0, 0x1F3F0}, {0x1F3F4, 0x1F3F4}, {0x1F3F8, 0x1F43E},
	{0x1F440, 0x1F440}, {0x1F442, 0x1F4FC}, {0x1F4FF, 0x1F53D}, {0x1F54B, 0x1F54E}, {0x1F550, 0x1F567},
	{0x1F57A, 0x1F57A}, {0x1F595, 0x1F596}, {0x1F5A4, 0x1F5A4}, {0x1F5FB, 0x1F64F}, {0x1F680, 0x1F6C5},
	{0x1F6CC, 0x1F6CC}, {0x1F6D0, 0x1F6D2}, {0x1F6D5, 0x1F6D7}, {0x1F6DC, 0x1F6DF}, {0x1F6EB, 0x1F6EC},
	{0x1F6F4, 0x1F6FC}, {0x1F7E0, 0x1F7EB}, {0x1F7F0, 0x1F7F0}, {0x1F90C, 0x1F93A}, {0x1F93C, 0x1F945},
	{0x1F947, 0x1F9FF}, {0x1FA70, 0x1FAFF}, {0x20000, 0x3FFFD},
}

// runeWidth returns how many columns a character takes: 0, 1 or 2.
func runeWidth(r rune) int {
	if r < 0x300 {
		return 1
	}
	if unicode.In(r, unicode.Mn, unicode.Me) || r >= 0x1160 && r <= 0x11FF {
		return 0 // drawn on top of the character before it
	}
	_, found := slices.BinarySearchFunc(wide, r, func(pair [2]rune, r rune) int {
		switch {
		case pair[1] < r:
			return -1
		case pair[0] > r:
			return 1
		}
		return 0
	})
	if found {
		return 2
	}
	return 1
}

func width(text string) int {
	n := 0
	for _, r := range text {
		n += runeWidth(r)
	}
	return n
}

// cut shortens a line to a number of columns and marks the place with "…".
func (l line) cut(columns int) line {
	if l.width() <= columns {
		return l
	}
	if columns < 1 {
		return nil
	}
	var out line
	used := 0
	for _, s := range l {
		for i, r := range s.text {
			if used+runeWidth(r) > columns-1 {
				return append(out, span{s.text[:i] + "…", s.style})
			}
			used += runeWidth(r)
		}
		out = append(out, s)
	}
	return out
}

// cutPath shortens a path at the start, because the file name at the end says
// the most.
func cutPath(name string, columns int) string {
	if width(name) <= columns {
		return name
	}
	if columns < 1 {
		return ""
	}
	runes := []rune(name)
	i, used := len(runes), 1
	for i > 0 && used+runeWidth(runes[i-1]) <= columns {
		i--
		used += runeWidth(runes[i])
	}
	return "…" + string(runes[i:])
}

// wrap breaks a line between words so that every part fits. A word that is
// longer than a whole part, like a link, is broken where the space ends.
func (l line) wrap(columns int) []line {
	limit := max(columns, 2) // room for one wide character
	type glyph struct {
		r     rune
		style style
	}
	var rest []glyph
	for _, s := range l {
		for _, r := range s.text {
			rest = append(rest, glyph{r, s.style})
		}
	}
	toLine := func(glyphs []glyph) line {
		var out line
		for _, g := range glyphs {
			if n := len(out); n > 0 && out[n-1].style == g.style {
				out[n-1].text += string(g.r)
			} else {
				out = append(out, span{string(g.r), g.style})
			}
		}
		return out
	}

	var parts []line
	for {
		end, used, space := 0, 0, -1
		for end < len(rest) && used+runeWidth(rest[end].r) <= limit {
			if rest[end].r == ' ' {
				space = end
			}
			used += runeWidth(rest[end].r)
			end++
		}
		if end == len(rest) {
			return append(parts, toLine(rest))
		}
		next := end
		if rest[end].r == ' ' {
			space = end
		}
		if space > 0 {
			end, next = space, space+1
		}
		parts = append(parts, toLine(rest[:end]))
		rest = rest[next:]
	}
}
