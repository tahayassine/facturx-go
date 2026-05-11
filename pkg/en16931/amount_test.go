package en16931

import "testing"

func TestParseCents(t *testing.T) {
	tests := []struct {
		input string
		want  int64
	}{
		{"", 0},
		{"0", 0},
		{"1", 100},
		{"100", 10000},
		{"100.00", 10000},
		{"19.99", 1999},
		{"1999.99", 199999},
		{"0.50", 50},
		{"0.5", 50},
		{"0.05", 5},
		{"-50.25", -5025},
		{"+12.34", 1234},
		{"  42.00  ", 4200},
		{"abc", 0},
		{"19.999", 2000},
		{"19.994", 1999},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := ParseCents(tt.input)
			if got != tt.want {
				t.Errorf("ParseCents(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestFormatCents(t *testing.T) {
	tests := []struct {
		input int64
		want  string
	}{
		{0, "0.00"},
		{100, "1.00"},
		{199999, "1999.99"},
		{50, "0.50"},
		{5, "0.05"},
		{-5025, "-50.25"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := FormatCents(tt.input)
			if got != tt.want {
				t.Errorf("FormatCents(%d) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseRate(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"", 0},
		{"20", 2000},
		{"20.00", 2000},
		{"5.50", 550},
		{"0", 0},
		{"-7.70", -770},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := ParseRate(tt.input)
			if got != tt.want {
				t.Errorf("ParseRate(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestFormatRate(t *testing.T) {
	tests := []struct {
		input int
		want  string
	}{
		{2000, "20"},
		{550, "5.50"},
		{0, "0"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := FormatRate(tt.input)
			if got != tt.want {
				t.Errorf("FormatRate(%d) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseCentsRoundTrip(t *testing.T) {
	values := []int64{0, 1, 50, 99, 100, 199999, -5025, 12345678}
	for _, v := range values {
		s := FormatCents(v)
		got := ParseCents(s)
		if got != v {
			t.Errorf("round-trip failed: FormatCents(%d) = %q, ParseCents(%q) = %d", v, s, s, got)
		}
	}
}
