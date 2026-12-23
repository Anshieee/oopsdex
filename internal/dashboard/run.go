package dashboard

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/requests"
)

const (
	// A terminal sends an arrow as Esc and two more characters. If nothing
	// follows in this time, the user pressed the Esc key.
	escWait = 100 * time.Millisecond

	// Windows has no signal for a new window size, so every system asks again
	// this often, and also for new requests. It takes a few microseconds.
	sizeCheck = 150 * time.Millisecond
)

// Run shows the dashboard until the user quits. It always puts the terminal
// back as it was. With the port of an app, it also shows the requests to it; 0 means
// that there is none.
func Run(in io.Reader, out io.Writer, root string, appPort int, entries []handbook.Entry, checks []handbook.Check) error {
	// First, so a signal can't stop the program between changing the terminal
	// and being able to change it back.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	defer signal.Stop(signals)

	t, err := openTerminal(in, out)
	if err != nil {
		return err
	}
	var app *requests.Recorder
	if appPort != 0 {
		if app, err = requests.Start(appPort); err != nil {
			t.restore()
			return err
		}
		defer app.Close()
	}
	return t.run(func() Data { return Read(root, entries, checks) }, app, signals, useColor())
}

// result is what a reading of the project ends with.
type result struct {
	data  Data
	crash string
}

// readInBackground keeps the keys working while a large project is read. A
// panic there would end the program without restoring the terminal, so it is
// caught and passed on.
func readInBackground(read func() Data) <-chan result {
	done := make(chan result, 1)
	go func() {
		defer func() {
			if p := recover(); p != nil {
				done <- result{crash: fmt.Sprintf("%v\n\n%s", p, debug.Stack())}
			}
		}()
		done <- result{data: read()}
	}()
	return done
}

func (t *terminal) run(read func() Data, app *requests.Recorder, signals <-chan os.Signal, color bool) error {
	// Runs after an error and a panic too. A panic is printed after that, when
	// the normal screen is back.
	defer func() {
		io.WriteString(t.screen, leaveScreen)
		t.restore()
	}()
	if _, err := io.WriteString(t.screen, enterScreen); err != nil {
		return err
	}

	input, inputErr, stop := make(chan []byte), make(chan error, 1), make(chan struct{})
	defer close(stop)
	go func() {
		for {
			buf := make([]byte, 256)
			n, err := t.keys.Read(buf)
			if n > 0 {
				select {
				case input <- buf[:n]:
				case <-stop:
					return
				}
			}
			if err != nil {
				inputErr <- err
				return
			}
		}
	}()

	columns, rows := t.size()
	screen := NewScreen(columns, rows, color)
	version := 0
	if app != nil {
		screen.ShowRequests(requestsTab(app))
		screen.Press(KeyThirdTab)
	}
	project := readInBackground(read)
	sizes := time.NewTicker(sizeCheck)
	defer sizes.Stop()
	escTimer := time.NewTimer(escWait)
	defer escTimer.Stop()

	var keys keyReader
	drawn := ""
	for {
		if now := encode(screen.Draw(), color); now != drawn {
			if _, err := io.WriteString(t.screen, now); err != nil {
				return fmt.Errorf("can't draw the dashboard: %w", err)
			}
			drawn = now
		}

		var pressed []Key
		select {
		case b := <-input:
			pressed = keys.read(b)
			if keys.waiting() {
				escTimer.Reset(escWait)
			}
		case <-escTimer.C:
			pressed = keys.giveUp()
		case err := <-inputErr:
			if errors.Is(err, io.EOF) {
				return nil // the window was closed
			}
			return fmt.Errorf("can't read the keyboard: %w", err)
		case <-sizes.C:
			if c, r := t.size(); c != columns || r != rows {
				columns, rows = c, r
				screen.Resize(columns, rows)
				// The terminal moved the old rows around, so start from scratch.
				if _, err := io.WriteString(t.screen, "\x1b[0m\x1b[2J"); err != nil {
					return fmt.Errorf("can't draw the dashboard: %w", err)
				}
				drawn = ""
			}
			if app != nil && app.Version() != version {
				version = app.Version()
				screen.ShowRequests(requestsTab(app))
			}
		case r := <-project:
			if r.crash != "" {
				panic(r.crash)
			}
			screen.Show(r.data)
		case sig := <-signals:
			if sig == os.Interrupt {
				return nil
			}
			return fmt.Errorf("the dashboard was stopped from outside (%v)", sig)
		}

		for _, key := range pressed {
			switch screen.Press(key) {
			case Quit:
				return nil
			case Reload:
				project = readInBackground(read)
			}
		}
	}
}
