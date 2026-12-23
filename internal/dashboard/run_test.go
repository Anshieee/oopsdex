package dashboard

import (
	"bytes"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func TestKeyReader(t *testing.T) {
	var k keyReader
	got := k.read([]byte("jk\x1b[A\x1bOB\x1b[5~\x1b[Z\r\t12rq\x03x\x1b[1;5C支"))
	want := []Key{KeyDown, KeyUp, KeyUp, KeyDown, KeyPageUp, KeyTabBack, KeyEnter, KeyTab, KeyFirstTab, KeySecondTab, KeyReload, KeyQuit, KeyQuit}
	if !slices.Equal(got, want) || k.waiting() {
		t.Errorf("got %v, want %v", got, want)
	}

	// An arrow that arrives in two parts isn't the Esc key.
	if got := k.read([]byte{esc}); len(got) != 0 || !k.waiting() {
		t.Errorf("Esc alone: got %v", got)
	}
	if got := k.read([]byte("[B")); !slices.Equal(got, []Key{KeyDown}) {
		t.Errorf("the rest of an arrow: got %v", got)
	}
	k.read([]byte{esc})
	if got := k.giveUp(); !slices.Equal(got, []Key{KeyBack}) || k.waiting() {
		t.Errorf("Esc and nothing more: got %v", got)
	}
	if got := k.read([]byte("\x1bq")); !slices.Equal(got, []Key{KeyBack, KeyQuit}) {
		t.Errorf("Esc, then q: got %v", got)
	}
	if got := append(k.read([]byte("\x1b[")), k.giveUp()...); len(got) != 0 {
		t.Errorf("half an arrow on a slow connection: got %v", got)
	}
	if got := k.read([]byte("A")); !slices.Equal(got, []Key{KeyUp}) {
		t.Errorf("the rest of it: got %v", got)
	}
	k.read([]byte("\x1b[" + strings.Repeat("1", 50)))
	if len(k.pending) > 0 {
		t.Error("a broken key must not be kept forever")
	}
}

// memory is a terminal that only exists in a test.
type memory struct {
	*terminal
	keys     *io.PipeWriter
	mu       sync.Mutex
	drawn    bytes.Buffer
	restored atomic.Int32
	columns  atomic.Int32
}

func (m *memory) Write(p []byte) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.drawn.Write(p)
}

func (m *memory) String() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.drawn.String()
}

func newMemory() *memory {
	m := &memory{}
	m.columns.Store(80)
	r, w := io.Pipe()
	m.keys = w
	m.terminal = &terminal{
		keys: r, screen: m,
		size:    func() (int, int) { return int(m.columns.Load()), 24 },
		restore: func() { m.restored.Add(1) },
	}
	return m
}

func (m *memory) waitFor(t *testing.T, text string) {
	t.Helper()
	for range 500 {
		if strings.Contains(m.String(), text) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("%q was never drawn", text)
}

// checkRestored makes sure that the last thing the terminal got is the order to
// go back to normal.
func (m *memory) checkRestored(t *testing.T) {
	t.Helper()
	if m.restored.Load() != 1 || !strings.HasSuffix(m.String(), leaveScreen) {
		t.Errorf("the terminal wasn't restored (%d times)", m.restored.Load())
	}
}

func empty() Data { return Data{Name: "shop"} }

func TestRunEnds(t *testing.T) {
	for name, tt := range map[string]struct {
		end  func(m *memory, signals chan os.Signal)
		want string // part of the error
	}{
		"q":            {func(m *memory, _ chan os.Signal) { io.WriteString(m.keys, "q") }, ""},
		"Ctrl+C":       {func(m *memory, _ chan os.Signal) { io.WriteString(m.keys, "\x03") }, ""},
		"interrupt":    {func(_ *memory, s chan os.Signal) { s <- os.Interrupt }, ""},
		"SIGTERM":      {func(_ *memory, s chan os.Signal) { s <- syscall.SIGTERM }, "stopped from outside"},
		"window gone":  {func(m *memory, _ chan os.Signal) { m.keys.Close() }, ""},
		"broken input": {func(m *memory, _ chan os.Signal) { m.keys.CloseWithError(errors.New("no keyboard")) }, "no keyboard"},
	} {
		t.Run(name, func(t *testing.T) {
			m, signals := newMemory(), make(chan os.Signal, 1)
			done := make(chan error)
			go func() { done <- m.run(empty, nil, signals, true) }()
			m.waitFor(t, "shop")
			tt.end(m, signals)
			err := <-done
			if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
				t.Errorf("got error %v, want %q", err, tt.want)
			}
			m.checkRestored(t)
		})
	}
}

func TestRunPanic(t *testing.T) {
	m := newMemory()
	defer func() {
		p := recover()
		if text, _ := p.(string); !strings.Contains(text, "broken handbook") || !strings.Contains(text, "run_test.go") {
			t.Errorf("the panic should say what happened and where, got %v", p)
		}
		m.checkRestored(t)
	}()
	m.run(func() Data { panic("broken handbook") }, nil, nil, true)
}

func TestRunReloadAndResize(t *testing.T) {
	m, reads := newMemory(), 0
	done := make(chan error)
	go func() {
		done <- m.run(func() Data {
			reads++ // never runs twice at the same time
			return Data{Name: strings.Repeat("again ", reads)}
		}, nil, nil, true)
	}()
	m.waitFor(t, "again")
	io.WriteString(m.keys, "r")
	m.waitFor(t, "again again")
	m.columns.Store(20)
	m.waitFor(t, "larger")
	io.WriteString(m.keys, "\x1b") // the Esc key alone must not block the next key
	io.WriteString(m.keys, "q")
	if err := <-done; err != nil {
		t.Error(err)
	}
	m.checkRestored(t)
}

func TestRunNeedsTerminal(t *testing.T) {
	file, err := os.Create(t.TempDir() + "/out")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	for _, out := range []io.Writer{&bytes.Buffer{}, file} {
		if err := Run(strings.NewReader("q"), out, ".", 0, nil, nil); !errors.Is(err, ErrNoTerminal) {
			t.Errorf("got %v", err)
		}
	}
}

func TestColors(t *testing.T) {
	rows := []line{{{"a", red}, {"b", tabOpen}, {"c", accent}, {"d", code}, {"e", yellow}, {"f", faint}, {"g", strong}}}
	if got := encode(rows, true); !strings.Contains(got, "\x1b[31ma") {
		t.Errorf("got %q", got)
	}
	// Bold, faint and reverse aren't colors, so NO_COLOR allows them.
	got := encode(rows, false)
	for _, number := range []string{"31", "33", "36"} {
		if strings.Contains(got, number+"m") {
			t.Errorf("a color was used: %q", got)
		}
	}
	t.Setenv("NO_COLOR", "1")
	if useColor() {
		t.Error("NO_COLOR is ignored")
	}
}
