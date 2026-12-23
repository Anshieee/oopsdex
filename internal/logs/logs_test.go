package logs

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
	"unicode/utf16"
)

func readLines(t *testing.T, data []byte) (lines []string, numbers []int) {
	t.Helper()
	err := EachLine(bytes.NewReader(data), func(n int, line []byte) {
		lines = append(lines, string(line))
		numbers = append(numbers, n)
	})
	if err != nil {
		t.Fatal(err)
	}
	return lines, numbers
}

func toUTF16(s string, order binary.AppendByteOrder) []byte {
	b := order.AppendUint16(nil, 0xFEFF)
	for _, u := range utf16.Encode([]rune(s)) {
		b = order.AppendUint16(b, u)
	}
	return b
}

func compress(t *testing.T, data []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	if _, err := w.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestEachLine(t *testing.T) {
	text := "first\r\n\r\nسێیەم 🚧 third"
	want := []string{"first", "", "سێیەم 🚧 third"}
	for name, data := range map[string][]byte{
		"utf-8":          []byte(text),
		"utf-8 with bom": append([]byte{0xEF, 0xBB, 0xBF}, text...),
		"utf-16 le":      toUTF16(text, binary.LittleEndian),
		"utf-16 be":      toUTF16(text, binary.BigEndian),
	} {
		lines, numbers := readLines(t, data)
		if !reflect.DeepEqual(lines, want) || !reflect.DeepEqual(numbers, []int{1, 2, 3}) {
			t.Errorf("%s: got %q %v", name, lines, numbers)
		}
		lines, numbers = readLines(t, compress(t, data))
		if !reflect.DeepEqual(lines, want) || !reflect.DeepEqual(numbers, []int{1, 2, 3}) {
			t.Errorf("%s, compressed: got %q %v", name, lines, numbers)
		}
	}
	if lines, _ := readLines(t, nil); len(lines) != 0 {
		t.Errorf("empty input: got %q", lines)
	}
}

func TestEachLineCutOffUTF16(t *testing.T) {
	data := toUTF16("abc", binary.LittleEndian)
	if lines, _ := readLines(t, data[:len(data)-1]); !reflect.DeepEqual(lines, []string{"ab"}) {
		t.Errorf("got %q", lines)
	}
}

func TestEachLineDamagedGzip(t *testing.T) {
	text := compress(t, []byte("first\nsecond\n"))
	wide := compress(t, toUTF16("first\nsecond\n", binary.LittleEndian))
	wrongSum := bytes.Clone(text)
	wrongSum[len(wrongSum)-8]++
	for name, data := range map[string][]byte{
		"only the start":  text[:2],
		"cut off":         text[:len(text)-10],
		"cut off, utf-16": wide[:len(wide)-10],
		"wrong checksum":  wrongSum,
		"not really gzip": append([]byte{0x1F, 0x8B}, "some text"...),
	} {
		if err := EachLine(bytes.NewReader(data), func(int, []byte) {}); err != ErrDamaged {
			t.Errorf("%s: got the error %v", name, err)
		}
	}
}

// A compressed log is unpacked while it is read, never as a whole.
func TestEachLineGzipInPieces(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2)) // so that it stays large
	var text bytes.Buffer
	for text.Len() < 40*MaxPiece {
		fmt.Fprintf(&text, "%016x\n", random.Uint64())
	}
	data := bytes.NewReader(compress(t, text.Bytes()))
	size, lines := data.Len(), 0
	err := EachLine(data, func(int, []byte) {
		if lines++; lines == 1 && size-data.Len() > size/4 {
			t.Errorf("read %d of %d bytes before the first line", size-data.Len(), size)
		}
	})
	if err != nil || lines != text.Len()/17 {
		t.Errorf("got %d lines, error %v", lines, err)
	}
}

func TestEachLineVeryLongLine(t *testing.T) {
	long := strings.Repeat("x", 3*MaxPiece+10)
	lines, numbers := readLines(t, []byte(long+"\nnext"))
	if strings.Join(lines[:len(lines)-1], "") != long {
		t.Error("text of the long line got lost")
	}
	if n := len(numbers); numbers[0] != 1 || numbers[n-2] != 1 || numbers[n-1] != 2 {
		t.Errorf("wrong line numbers: %v", numbers)
	}
}

func TestEachLineReadError(t *testing.T) {
	if err := EachLine(iotest.ErrReader(iotest.ErrTimeout), func(int, []byte) {}); err == nil {
		t.Error("a failing read should be reported")
	}
}

func TestClean(t *testing.T) {
	for in, want := range map[string]string{
		"plain\ttext":                        "plain\ttext",
		"\x1b[31mnpm\x1b[0m \x1b[1;31merror": "npm error",
		"a\x00b\x07c":                        "abc",
		"title\x1b]0;evil\x07":               "title]0;evil",
		"cut off \x1b[31":                    "cut off ",
		"C1 \u009b31m":                       "C1 31m",
		"bad utf-8 \xff ok":                  "bad utf-8 \xff ok",
	} {
		if got := string(clean([]byte(in))); got != want {
			t.Errorf("clean(%q) = %q, want %q", in, got, want)
		}
	}
}
