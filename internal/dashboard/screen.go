// Package dashboard shows a project's errors and possible security problems, and
// the requests to its app, in one terminal screen.
//
// Screen holds the state and draws it as text, without knowing about a
// terminal, so tests can press keys and read the result. Run connects it to a
// real terminal.
package dashboard

import "slices"

// Action is what the program must do after a key.
type Action int

const (
	Nothing Action = iota
	Quit
	Reload
)

// Screen is the state of the dashboard.
type Screen struct {
	columns, rows int
	color         bool
	data          *Data // nil until the project was read once
	reading       bool
	requests      Tab
	tabs          [3]view
	active        int
}

// view is what the user looks at in one tab. Each tab keeps its own.
type view struct {
	selected int
	top      int  // the first visible line of the list
	open     bool // the selected item is open
	openTop  int  // its first visible line
}

// NewScreen returns a dashboard that waits for its data.
func NewScreen(columns, rows int, color bool) *Screen {
	return &Screen{columns: columns, rows: rows, color: color, reading: true, requests: noApp}
}

// Resize changes the size of the window.
func (s *Screen) Resize(columns, rows int) {
	s.columns, s.rows = columns, rows
	s.showSelected()
}

// Show replaces what is known about the project.
func (s *Screen) Show(data Data) {
	old := Data{}
	if s.data != nil {
		old = *s.data
	}
	s.data, s.reading = &data, false
	s.tabs[errorsPage].keep(old.Errors.items, data.Errors.items)
	s.tabs[securityPage].keep(old.Security.items, data.Security.items)
	s.showSelected()
}

// ShowRequests replaces the list of requests.
func (s *Screen) ShowRequests(tab Tab) {
	old := s.requests.items
	s.requests = tab
	// At the top of the list, the newest request stays selected.
	if v := &s.tabs[requestsPage]; v.selected > 0 || v.open {
		v.keep(old, tab.items)
	}
	s.showSelected()
}

// keep stays with the same item in a new list. If the open one doesn't exist
// anymore, the list comes back.
func (v *view) keep(old, items []item) {
	if v.selected < len(old) {
		id := old[v.selected].id
		if n := slices.IndexFunc(items, func(it item) bool { return it.id == id }); n >= 0 {
			v.selected = n
			return
		}
	}
	v.open = false
	v.selected = max(0, min(v.selected, len(items)-1))
}

const (
	errorsPage = iota
	securityPage
	requestsPage
)

// tab returns what a tab shows, or nil while the project is read for the first time.
func (s *Screen) tab(i int) *Tab {
	switch {
	case i == requestsPage:
		return &s.requests
	case s.data == nil:
		return nil
	case i == errorsPage:
		return &s.data.Errors
	}
	return &s.data.Security
}

// Press handles one key.
func (s *Screen) Press(key Key) Action {
	v := &s.tabs[s.active]
	switch key {
	case KeyQuit:
		return Quit
	case KeyReload:
		if s.reading {
			return Nothing
		}
		s.reading = true
		return Reload
	case KeyTab:
		s.active = (s.active + 1) % len(s.tabs)
	case KeyTabBack:
		s.active = (s.active + len(s.tabs) - 1) % len(s.tabs)
	case KeyFirstTab:
		s.active = errorsPage
	case KeySecondTab:
		s.active = securityPage
	case KeyThirdTab:
		s.active = requestsPage
	case KeyBack:
		v.open = false
	case KeyEnter:
		if tab := s.tab(s.active); tab != nil && !v.open && len(tab.items) > 0 {
			v.open, v.openTop = true, 0
		}
	default:
		s.move(key)
	}
	s.showSelected()
	return Nothing
}

// move selects another item, or scrolls if there is nothing to select.
func (s *Screen) move(key Key) {
	v, p, rows := &s.tabs[s.active], s.page(), s.bodyRows()
	if len(p.items) == 0 {
		top := &v.top
		if v.open {
			top = &v.openTop
		}
		*top = clamp(scroll(key, *top, rows), len(p.lines)-rows)
		return
	}

	last, first := len(p.items)-1, p.items[v.selected].first
	switch {
	case (key == KeyDown || key == KeyPageDown) && v.selected == last:
		v.top = clamp(scroll(key, v.top, rows), len(p.lines)-rows) // the notes below the list
	case (key == KeyUp || key == KeyPageUp) && first < v.top:
		v.top = max(first, scroll(key, v.top, rows)) // back from the notes
	default:
		perPage := max(1, rows/(p.items[0].last-p.items[0].first+1))
		v.selected = clamp(scroll(key, v.selected, perPage), last)
	}
	if key == KeyEnd {
		v.top = clamp(len(p.lines), len(p.lines)-rows)
	}
	if key == KeyHome {
		v.top = 0
	}
}

// scroll returns the new position in a list or a text. It can be out of range.
func scroll(key Key, position, page int) int {
	switch key {
	case KeyUp:
		return position - 1
	case KeyDown:
		return position + 1
	case KeyPageUp:
		return position - max(1, page-1)
	case KeyPageDown:
		return position + max(1, page-1)
	case KeyHome:
		return 0
	case KeyEnd:
		return 1 << 30
	}
	return position
}

func clamp(n, last int) int { return max(0, min(n, last)) }

// showSelected scrolls the list until the selected item is visible. Only the
// last one can be above the window, while the user reads the notes below it.
func (s *Screen) showSelected() {
	v := &s.tabs[s.active]
	p, rows := s.page(), s.bodyRows()
	if v.open {
		v.openTop = clamp(v.openTop, len(p.lines)-rows)
		return
	}
	v.top = clamp(v.top, len(p.lines)-rows)
	if v.selected < len(p.items) {
		it := p.items[v.selected]
		if it.first < v.top && v.selected < len(p.items)-1 {
			v.top = it.first
		}
		if it.last >= v.top+rows {
			v.top = min(it.first, it.last-rows+1)
		}
	}
}
