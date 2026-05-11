package en16931

import (
	"fmt"
	"strconv"
	"strings"
)

// FormatCents converts an amount in cents to a decimal string with exactly
// two fractional digits (e.g. 199999 → "1999.99", -525 → "-5.25").
func FormatCents(cents int64) string {
	whole := cents / 100
	frac := cents % 100
	if frac < 0 {
		frac = -frac
	}
	return strconv.FormatInt(whole, 10) + "." + fmt.Sprintf("%02d", frac)
}

// ParseCents converts a decimal string to an amount in cents without
// intermediate float64 arithmetic, avoiding IEEE 754 precision loss.
// It handles up to two fractional digits; a third digit triggers rounding.
// Returns 0 for empty or unparseable input.
func ParseCents(s string) int64 {
	return parseDecimalFixed(s, 2)
}

// FormatRate converts a rate in basis points to a decimal string.
// Trailing ".00" is omitted for whole percentages (e.g. 2000 → "20",
// 550 → "5.50").
func FormatRate(bp int) string {
	whole := bp / 100
	frac := bp % 100
	if frac == 0 {
		return strconv.Itoa(whole)
	}
	return strconv.Itoa(whole) + "." + fmt.Sprintf("%02d", frac)
}

// ParseRate converts a decimal percentage string to basis points without
// intermediate float64 arithmetic. Returns 0 for empty or unparseable input.
func ParseRate(s string) int {
	return int(parseDecimalFixed(s, 2))
}

// parseDecimalFixed parses a decimal string and multiplies by 10^scale
// using pure integer arithmetic. scale must be >= 0.
func parseDecimalFixed(s string, scale int) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}

	neg := false
	switch s[0] {
	case '-':
		neg = true
		s = s[1:]
	case '+':
		s = s[1:]
	}

	multiplier := int64(1)
	for i := 0; i < scale; i++ {
		multiplier *= 10
	}

	parts := strings.SplitN(s, ".", 2)
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0
	}

	var frac int64
	if len(parts) == 2 && parts[1] != "" {
		fracStr := parts[1]
		if len(fracStr) <= scale {
			f, err := strconv.ParseInt(fracStr, 10, 64)
			if err != nil {
				return 0
			}
			frac = f
			for i := len(fracStr); i < scale; i++ {
				frac *= 10
			}
		} else {
			f, err := strconv.ParseInt(fracStr[:scale], 10, 64)
			if err != nil {
				return 0
			}
			frac = f
			if fracStr[scale] >= '5' {
				frac++
			}
		}
	}

	result := whole*multiplier + frac
	if neg {
		result = -result
	}
	return result
}
