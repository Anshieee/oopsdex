package logs

import (
	"bytes"
	"encoding/binary"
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
