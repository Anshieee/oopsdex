package dashboard

import (
	"bytes"
	"unicode/utf8"
)

// Key is one key that the user pressed.
type Key int

const (
	KeyNone Key = iota // a key that the dashboard doesn't use
	KeyUp
	KeyDown
	KeyPageUp
	KeyPageDown
	KeyHome
	KeyEnd
	KeyEnter
	KeyBack
	KeyTab
	KeyTabBack
	KeyFirstTab
	KeySecondTab
	KeyThirdTab
	KeyReload
	KeyQuit
)

const esc = 0x1b

var plainKeys = map[rune]Key{
	'k': KeyUp, 'K': KeyUp, 'j': KeyDown, 'J': KeyDown, ' ': KeyPageDown, 'g': KeyHome, 'G': KeyEnd,
	'\r': KeyEnter, '\n': KeyEnter, '\t': KeyTab, '1': KeyFirstTab, '2': KeySecondTab, '3': KeyThirdTab,
	'r': KeyReload, 'R': KeyReload, 'q': KeyQuit, 'Q': KeyQuit,
	0x03: KeyQuit, // Ctrl+C, which is an ordinary key while the dashboard is open
}

// escapeKeys are the keys that a terminal sends as Esc, "[" or "O", and this.
var escapeKeys = map[string]Key{
	"A": KeyUp, "B": KeyDown, "5~": KeyPageUp, "6~": KeyPageDown, "Z": KeyTabBack,
	"H": KeyHome, "1~": KeyHome, "7~": KeyHome, "F": KeyEnd, "4~": KeyEnd, "8~": KeyEnd,
}

// keyReader turns the bytes that a terminal sends into keys.
type keyReader struct {
	pending []byte // the start of a key that isn't complete yet
}

// read returns the keys that are complete.
func (k *keyReader) read(input []byte) []Key {
	k.pending = append(k.pending, input...)
	var keys []Key
	for len(k.pending) > 0 {
		key, size := nextKey(k.pending)
		if size == 0 {
			break
		}
		k.pending = k.pending[size:]
		if key != KeyNone {
			keys = append(keys, key)
		}
	}
	return keys
}

// waiting reports whether only Esc arrived. It is a key itself, but also the
// start of every arrow, so only time can tell.
func (k *keyReader) waiting() bool { return len(k.pending) == 1 && k.pending[0] == esc }

// giveUp is called when nothing followed an Esc.
func (k *keyReader) giveUp() []Key {
	if !k.waiting() {
		return nil
	}
	k.pending = nil
	return []Key{KeyBack}
}

// nextKey reads one key. The size is 0 if more bytes are needed.
func nextKey(b []byte) (key Key, size int) {
	if b[0] != esc {
		if !utf8.FullRune(b) {
			return KeyNone, 0
		}
		r, size := utf8.DecodeRune(b)
		return plainKeys[r], size
	}
	if len(b) == 1 {
		return KeyNone, 0
	}
	if b[1] != '[' && b[1] != 'O' {
		return KeyBack, 1
	}
	// Everything up to the first of these characters belongs to the key.
	end := bytes.IndexFunc(b[2:], func(r rune) bool { return r >= '@' && r <= '~' })
	if end < 0 {
		if len(b) > 32 {
			return KeyNone, len(b) // no key is that long
		}
		return KeyNone, 0
	}
	return escapeKeys[string(b[2:2+end+1])], 2 + end + 1
}
