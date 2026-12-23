// Package logs reads log files of any size and encoding, line by line.
package logs

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"unicode/utf16"
	"unicode/utf8"
)

// MaxPiece is the most text handled at once. A longer line (some logs put
// megabytes on one line) is read in pieces, so memory use stays small.
const MaxPiece = 64 * 1024

// ErrDamaged means that a compressed log can't be read to its end.
var ErrDamaged = errors.New("this compressed log (.gz) is damaged or incomplete")

// EachLine calls fn for every line of a log, without loading the whole log
// into memory. Pieces of one very long line share a line number. The slice is
// only valid during the call.
func EachLine(r io.Reader, fn func(number int, line []byte)) error {
	br := bufio.NewReaderSize(r, MaxPiece)
	if start, _ := br.Peek(2); bytes.Equal(start, []byte{0x1F, 0x8B}) { // what every .gz file starts with
		br = bufio.NewReaderSize(&gzipReader{src: br}, MaxPiece)
	}
	bom, _ := br.Peek(3)
	switch {
	case bytes.HasPrefix(bom, []byte{0xEF, 0xBB, 0xBF}):
		br.Discard(3)
	case bytes.HasPrefix(bom, []byte{0xFF, 0xFE}): // what ">" writes in Windows PowerShell
		br.Discard(2)
		br = bufio.NewReaderSize(&utf16Reader{src: br}, MaxPiece)
	case bytes.HasPrefix(bom, []byte{0xFE, 0xFF}):
		br.Discard(2)
		br = bufio.NewReaderSize(&utf16Reader{src: br, bigEndian: true}, MaxPiece)
	}

	number := 1
	for {
		line, err := br.ReadSlice('\n')
		if len(line) > 0 {
			fn(number, clean(bytes.TrimRight(line, "\r\n")))
		}
		switch {
		case err == nil:
			number++
		case errors.Is(err, bufio.ErrBufferFull):
			// The rest of this line comes next, with the same number.
		case errors.Is(err, io.EOF):
			return nil
		default:
			return err
		}
	}
}

// gzipReader unpacks a compressed log while reading.
type gzipReader struct {
	src *bufio.Reader
	gz  *gzip.Reader // nil until the first read
}

func (g *gzipReader) Read(p []byte) (n int, err error) {
	if g.gz == nil {
		if g.gz, err = gzip.NewReader(g.src); err != nil {
			return 0, ErrDamaged
		}
	}
	n, err = g.gz.Read(p)
	if err != nil && err != io.EOF {
		err = ErrDamaged
	}
	return n, err
}

// utf16Reader converts UTF-16 text to UTF-8 while reading.
type utf16Reader struct {
	src       *bufio.Reader
	bigEndian bool
	pending   []byte
}

func (u *utf16Reader) Read(p []byte) (int, error) {
	for len(u.pending) < len(p) {
		unit, err := u.unit()
		if err != nil {
			if len(u.pending) > 0 {
				break
			}
			return 0, err
		}
		r := rune(unit)
		if utf16.IsSurrogate(r) {
			second, err := u.unit()
			if err != nil {
				second = 0
			}
			r = utf16.DecodeRune(r, rune(second))
		}
		u.pending = utf8.AppendRune(u.pending, r)
	}
	n := copy(p, u.pending)
	u.pending = append(u.pending[:0], u.pending[n:]...)
	return n, nil
}

func (u *utf16Reader) unit() (uint16, error) {
	var b [2]byte
	if _, err := io.ReadFull(u.src, b[:]); err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) {
			err = io.EOF // half a character at the end of a cut-off file
		}
		return 0, err
	}
	if u.bigEndian {
		b[0], b[1] = b[1], b[0]
	}
	return uint16(b[0]) | uint16(b[1])<<8, nil
}

// clean removes terminal color codes, which would otherwise sit in the middle
// of an error message, and other control characters, so that printing a line
// from a log can't control the user's terminal.
func clean(line []byte) []byte {
	dirty := bytes.IndexFunc(line, isControl)
	if dirty < 0 {
		return line
	}
	out := make([]byte, 0, len(line))
	for i := 0; i < len(line); {
		if line[i] == 0x1b && i+1 < len(line) && line[i+1] == '[' {
			i += 2
			for i < len(line) && (line[i] < '@' || line[i] > '~') {
				i++
			}
			i++ // the letter that ends the code
			continue
		}
		r, size := utf8.DecodeRune(line[i:])
		if !isControl(r) {
			out = append(out, line[i:i+size]...)
		}
		i += size
	}
	return out
}

func isControl(r rune) bool {
	return r < 0x20 && r != '\t' || r >= 0x7f && r < 0xa0
}

// MaxExcerpt is how many characters of a line are shown to the user.
const MaxExcerpt = 160

// Excerpt shortens a line so that it can be shown.
func Excerpt(line []byte) string {
	count := 0
	for i := range string(line) {
		if count == MaxExcerpt {
			return string(line[:i]) + "…"
		}
		count++
	}
	return string(line)
}
