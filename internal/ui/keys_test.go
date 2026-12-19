package ui

import (
	"reflect"
	"testing"
)

func assertKeys(t *testing.T, got, want []Key) {
	t.Helper()
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("keys = %v, want %v", got, want)
	}
}

func TestParserCharacterKeys(t *testing.T) {
	cases := []struct {
		input string
		want  []Key
	}{
		{"w", []Key{KeyUp}},
		{"W", []Key{KeyUp}},
		{"s", []Key{KeyDown}},
		{"S", []Key{KeyDown}},
		{"a", []Key{KeyLeft}},
		{"A", []Key{KeyLeft}},
		{"d", []Key{KeyRight}},
		{"D", []Key{KeyRight}},
		{"p", []Key{KeyPause}},
		{"P", []Key{KeyPause}},
		{" ", []Key{KeyPause}},
		{"\t", []Key{KeySpeed}},
		{"r", []Key{KeyRestart}},
		{"R", []Key{KeyRestart}},
		{"q", []Key{KeyQuit}},
		{"Q", []Key{KeyQuit}},
		{"\x03", []Key{KeyQuit}},
		{"wasdp", []Key{KeyUp, KeyLeft, KeyDown, KeyRight, KeyPause}},
		{"w\tq", []Key{KeyUp, KeySpeed, KeyQuit}},
		{"xyz123\n\r\x7f", nil},
		{"é", nil},
	}

	for _, tc := range cases {
		p := &Parser{}
		assertKeys(t, p.Feed([]byte(tc.input)), tc.want)
	}
}

func TestParserArrowSequences(t *testing.T) {
	cases := []struct {
		input string
		want  []Key
	}{
		{"\x1b[A", []Key{KeyUp}},
		{"\x1b[B", []Key{KeyDown}},
		{"\x1b[C", []Key{KeyRight}},
		{"\x1b[D", []Key{KeyLeft}},
		{"\x1bOA", []Key{KeyUp}},
		{"\x1bOB", []Key{KeyDown}},
		{"\x1bOC", []Key{KeyRight}},
		{"\x1bOD", []Key{KeyLeft}},
		{"\x1b[1;5A", nil}, // modified arrow: consumed but not mapped
		{"\x1b[Z", nil},    // unknown final byte
		{"\x1bOP", nil},    // function key
	}

	for _, tc := range cases {
		p := &Parser{}
		assertKeys(t, p.Feed([]byte(tc.input)), tc.want)
	}
}

func TestParserHandlesSequencesSplitAcrossReads(t *testing.T) {
	p := &Parser{}
	assertKeys(t, p.Feed([]byte("\x1b")), nil)
	assertKeys(t, p.Feed([]byte("[")), nil)
	assertKeys(t, p.Feed([]byte("A")), []Key{KeyUp})

	assertKeys(t, p.Feed([]byte("\x1bO")), nil)
	assertKeys(t, p.Feed([]byte("B")), []Key{KeyDown})

	// A modified arrow split over three reads is consumed without producing
	// stray digit keys.
	assertKeys(t, p.Feed([]byte("\x1b[1;")), nil)
	assertKeys(t, p.Feed([]byte("5")), nil)
	assertKeys(t, p.Feed([]byte("C")), nil)
}

func TestParserMixedInputAndBareEscape(t *testing.T) {
	p := &Parser{}
	assertKeys(t, p.Feed([]byte("w\x1b[Cq")), []Key{KeyUp, KeyRight, KeyQuit})

	q := &Parser{}
	assertKeys(t, q.Feed([]byte("\x1b")), nil)
	assertKeys(t, q.Feed([]byte("a")), []Key{KeyLeft})
}

func TestParserDropsMalformedSequenceAndRecovers(t *testing.T) {
	p := &Parser{}
	long := make([]byte, 0, 80)
	long = append(long, 0x1b, '[')
	for i := 0; i < 70; i++ {
		long = append(long, '1')
	}
	assertKeys(t, p.Feed(long), nil)
	assertKeys(t, p.Feed([]byte("w")), []Key{KeyUp})
}
