package facturx

import (
	"bytes"
	"testing"
)

// TestEncodePDFString_ASCIIIsUnchanged verifies plain ASCII passes through.
func TestEncodePDFString_ASCIIIsUnchanged(t *testing.T) {
	got := encodePDFString("Hello World 123")
	want := []byte("Hello World 123")
	if !bytes.Equal(got, want) {
		t.Errorf("ASCII corrupted: got %q, want %q", got, want)
	}
}

// TestEncodePDFString_FrenchAccents verifies French accents map to CP-1252.
// This is the regression test for the "ˆmetteur" issue: É must become 0xC9,
// not 0xC3 0x89 (UTF-8) which gets mis-rendered by PDF readers.
func TestEncodePDFString_FrenchAccents(t *testing.T) {
	cases := []struct {
		in   string
		want []byte
	}{
		{"Émetteur", []byte{0xC9, 'm', 'e', 't', 't', 'e', 'u', 'r'}},
		{"Échéance", []byte{0xC9, 'c', 'h', 0xE9, 'a', 'n', 'c', 'e'}},
		{"à payer", []byte{0xE0, ' ', 'p', 'a', 'y', 'e', 'r'}},
		{"€ symbol", []byte{0x80, ' ', 's', 'y', 'm', 'b', 'o', 'l'}},
		{"Çà va", []byte{0xC7, 0xE0, ' ', 'v', 'a'}},
		{"œuvre", []byte{0x9C, 'u', 'v', 'r', 'e'}},
		{"français", []byte{'f', 'r', 'a', 'n', 0xE7, 'a', 'i', 's'}},
	}
	for _, tc := range cases {
		got := encodePDFString(tc.in)
		if !bytes.Equal(got, tc.want) {
			t.Errorf("encodePDFString(%q):\n  got  %v\n  want %v", tc.in, got, tc.want)
		}
	}
}

// TestEncodePDFString_EscapesPDFSpecials verifies '(', ')', '\\' get escaped.
func TestEncodePDFString_EscapesPDFSpecials(t *testing.T) {
	cases := []struct {
		in   string
		want []byte
	}{
		{"(test)", []byte("\\(test\\)")},
		{"path\\file", []byte("path\\\\file")},
		{"a (b) c", []byte("a \\(b\\) c")},
	}
	for _, tc := range cases {
		got := encodePDFString(tc.in)
		if !bytes.Equal(got, tc.want) {
			t.Errorf("encodePDFString(%q):\n  got  %q\n  want %q", tc.in, got, tc.want)
		}
	}
}

// TestEncodePDFString_AccentEscapeCombo verifies escaping works alongside accents.
func TestEncodePDFString_AccentEscapeCombo(t *testing.T) {
	got := encodePDFString("Étape (1) — démarrer")
	// É=0xC9, space, (, escape, 1, ), escape, space, —=0x97, space, d, é=0xE9, m, a, r, r, e, r
	want := []byte{0xC9, 't', 'a', 'p', 'e', ' ', '\\', '(', '1', '\\', ')', ' ', 0x97, ' ', 'd', 0xE9, 'm', 'a', 'r', 'r', 'e', 'r'}
	if !bytes.Equal(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}

// TestEncodePDFString_UnmappableFallsBackToQuestionMark verifies non-CP1252
// runes (e.g. Cyrillic, CJK, emoji) become '?' rather than crashing.
func TestEncodePDFString_UnmappableFallsBackToQuestionMark(t *testing.T) {
	got := encodePDFString("Hello 日本 world")
	// "Hello " + ?? (deux runes japonaises) + " world"
	if !bytes.Contains(got, []byte("Hello ")) {
		t.Errorf("ASCII prefix lost: %q", got)
	}
	if !bytes.Contains(got, []byte(" world")) {
		t.Errorf("ASCII suffix lost: %q", got)
	}
	if !bytes.Contains(got, []byte("?")) {
		t.Errorf("unmappable runes should become '?': %q", got)
	}
}
