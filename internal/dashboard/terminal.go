package dashboard

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// ErrNoTerminal is returned when there is no window to draw in, for example in
// a pipe or in CI.
var ErrNoTerminal = errors.New("the dashboard needs a terminal window, and this isn't one. " +
	`For files, pipes and CI, use "oopsdex explain <file>" and "oopsdex check [folder]"`)

// terminal is the part of a real terminal that the dashboard needs. Tests use
// one that only exists in memory.
type terminal struct {
	keys    io.Reader
	screen  io.Writer
	size    func() (columns, rows int)
	restore func() // puts the settings back as they were
}

const (
	// The alternate screen keeps what was in the window before. Lines must not
	// continue on the next row: then a character that is wider than expected
	// is cut off at the edge, and the rows below stay where they are.
	enterScreen = "\x1b[?1049h\x1b[?25l\x1b[?7l\x1b[2J"
	leaveScreen = "\x1b[0m\x1b[?7h\x1b[?25h\x1b[?1049l"
)

// openTerminal switches a terminal to the dashboard: keys arrive one by one and
// aren't printed.
func openTerminal(in io.Reader, out io.Writer) (*terminal, error) {
	keys, okIn := in.(*os.File)
	screen, okOut := out.(*os.File)
	if !okIn || !okOut || !term.IsTerminal(int(keys.Fd())) || !term.IsTerminal(int(screen.Fd())) ||
		os.Getenv("TERM") == "dumb" {
		return nil, ErrNoTerminal
	}
	restoreOutput, err := prepareOutput(screen)
	if err != nil {
		return nil, err
	}
	old, err := term.MakeRaw(int(keys.Fd()))
	if err != nil {
		restoreOutput()
		return nil, fmt.Errorf("can't read single keys from this terminal: %w", err)
	}
	return &terminal{
		keys:   keys,
		screen: screen,
		size: func() (int, int) {
			columns, rows, err := term.GetSize(int(screen.Fd()))
			if err != nil || columns <= 0 || rows <= 0 {
				return 80, 24
			}
			return columns, rows
		},
		restore: func() {
			term.Restore(int(keys.Fd()), old)
			restoreOutput()
		},
	}, nil
}

// useColor follows https://no-color.org.
func useColor() bool { return os.Getenv("NO_COLOR") == "" }

// codes are the terminal codes of each style. Only the 16 basic colors are
// used, so the user's own theme decides how they look.
func (st style) codes(color bool) string {
	switch st {
	case strong:
		return "1"
	case faint:
		return "2"
	case tabOpen:
		if color {
			return "1;7;36"
		}
		return "1;7"
	case accent:
		if color {
			return "1;36"
		}
		return "1"
	}
	if color {
		switch st {
		case code:
			return "36"
		case red:
			return "31"
		case yellow:
			return "33"
		case green:
			return "32"
		}
	}
	return ""
}

// encode turns the rows into what the terminal needs to draw them. This is the
// only place that writes terminal codes. The text is cleaned here once more, so
// nothing from a log or a file name can get through.
func encode(rows []line, color bool) string {
	var b strings.Builder
	for i, l := range rows {
		fmt.Fprintf(&b, "\x1b[%d;1H\x1b[0m\x1b[K", i+1)
		for _, s := range l {
			if codes := s.style.codes(color); codes != "" {
				fmt.Fprintf(&b, "\x1b[%sm%s\x1b[0m", codes, clean(s.text))
			} else {
				b.WriteString(clean(s.text))
			}
		}
	}
	return b.String()
}
