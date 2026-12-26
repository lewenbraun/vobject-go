package coerce

import "testing"

func TestParseFloat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected float64
	}{
		{name: "plain", input: "37.386013", expected: 37.386013},
		{name: "exponent", input: "1e3", expected: 1000},
		{name: "leading dot", input: ".5", expected: 0.5},
		{name: "trailing dot", input: "12.", expected: 12},
		{name: "comma stops", input: "1,5", expected: 1},
		{name: "leading spaces", input: "  2.5", expected: 2.5},
		{name: "garbage", input: "abc", expected: 0},
		{name: "hex is zero", input: "0x1A", expected: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := ParseFloat(tt.input); got != tt.expected {
				t.Errorf("ParseFloat(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}

func TestFormatFloat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    float64
		expected string
	}{
		{name: "integer valued", input: 1, expected: "1"},
		{name: "plain decimal", input: 37.386013, expected: "37.386013"},
		{name: "trailing zeros dropped", input: -122.08200, expected: "-122.082"},
		{name: "small exponent", input: 1.5e-7, expected: "1.5E-7"},
		{name: "fixed lower bound", input: 0.0001, expected: "0.0001"},
		{name: "exponent below lower bound", input: 0.00001, expected: "1.0E-5"},
		{name: "fixed upper bound", input: 99999999999999, expected: "99999999999999"},
		{name: "exponent above upper bound", input: 1e14, expected: "1.0E+14"},
		{name: "rounded to 14 digits", input: 123456789012345678, expected: "1.2345678901235E+17"},
		{name: "float noise hidden", input: 0.1 + 0.2, expected: "0.3"},
		{name: "half even", input: 12345678901234.5, expected: "12345678901234"},
		{name: "negative zero", input: negativeZero(), expected: "-0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := FormatFloat(tt.input); got != tt.expected {
				t.Errorf("FormatFloat(%v) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func negativeZero() float64 {
	zero := 0.0

	return -zero
}

func TestParseInt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected int64
	}{
		{name: "plain", input: "12", expected: 12},
		{name: "trailing garbage", input: "12abc", expected: 12},
		{name: "leading space", input: " 12", expected: 12},
		{name: "fraction truncated", input: "1.9", expected: 1},
		{name: "exponent", input: "1e3", expected: 1000},
		{name: "negative fraction", input: "-3.7", expected: -3},
		{name: "hex is zero", input: "0x1A", expected: 0},
		{name: "overflow saturates", input: "9999999999999999999", expected: 9223372036854775807},
		{name: "float overflow saturates", input: "1e30", expected: 9223372036854775807},
		{name: "negative overflow", input: "-1e30", expected: -9223372036854775808},
		{name: "plus sign", input: "+5", expected: 5},
		{name: "blank", input: " ", expected: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := ParseInt(tt.input); got != tt.expected {
				t.Errorf("ParseInt(%q) = %d, want %d", tt.input, got, tt.expected)
			}
		})
	}
}
