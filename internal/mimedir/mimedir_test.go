package mimedir

import (
	"slices"
	"strings"
	"testing"
)

func TestUnescapeValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		input     string
		delimiter string
		expected  []string
	}{
		{name: "empty input is one empty part", input: "", delimiter: ";", expected: []string{""}},
		{name: "plain split", input: "a;;b", delimiter: ";", expected: []string{"a", "", "b"}},
		{name: "escaped delimiter kept", input: `a\;b;c`, delimiter: ";", expected: []string{"a;b", "c"}},
		{name: "escaped backslash", input: `a\\;b`, delimiter: ";", expected: []string{`a\`, "b"}},
		{name: "newlines", input: `Line1\nLine2\NLine3\\Not`, delimiter: ",", expected: []string{"Line1\nLine2\nLine3\\Not"}},
		{name: "unknown escape kept", input: `a\xb`, delimiter: ",", expected: []string{`a\xb`}},
		{name: "no delimiter", input: "a,b;c", delimiter: "", expected: []string{"a,b;c"}},
		{name: "trailing delimiter", input: "a,", delimiter: ",", expected: []string{"a", ""}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := UnescapeValue(tt.input, tt.delimiter); !slices.Equal(got, tt.expected) {
				t.Errorf("UnescapeValue(%q, %q) = %q, want %q", tt.input, tt.delimiter, got, tt.expected)
			}
		})
	}
}

func TestEscapeText(t *testing.T) {
	t.Parallel()

	if got := EscapeText("a;b,c\\d\r\ne"); got != `a\;b\,c\\d\ne` {
		t.Errorf("EscapeText = %q", got)
	}
}

func TestUnescapeParameter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "newline", input: "a^nb", expected: "a\nb"},
		{name: "caret", input: "a^^nb", expected: "a^nb"},
		{name: "quote", input: "^'11^'", expected: `"11"`},
		{name: "lone caret", input: "a^b", expected: "a^b"},
		{name: "trailing caret", input: "a^", expected: "a^"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := UnescapeParameter(tt.input); got != tt.expected {
				t.Errorf("UnescapeParameter(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestQuoteParameter(t *testing.T) {
	t.Parallel()

	if got := QuoteParameter("a^b\"c\nd"); got != `"a^^b^'c^nd"` {
		t.Errorf("QuoteParameter = %q", got)
	}

	if NeedsParameterQuoting("plain-value") || !NeedsParameterQuoting("with+plus") {
		t.Error("NeedsParameterQuoting mismatch")
	}
}

func TestFold(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "short line", input: "FN:John", expected: "FN:John\r\n"},
		{
			name:     "first line holds 75 bytes",
			input:    "PROP;P1=V1:" + strings.Repeat("x", 80),
			expected: "PROP;P1=V1:" + strings.Repeat("x", 64) + "\r\n " + strings.Repeat("x", 16) + "\r\n",
		},
		{
			name:     "next lines hold 74 bytes",
			input:    strings.Repeat("x", 75+74+1),
			expected: strings.Repeat("x", 75) + "\r\n " + strings.Repeat("x", 74) + "\r\n x\r\n",
		},
		{
			name:     "multibyte char not split",
			input:    strings.Repeat("x", 74) + "é",
			expected: strings.Repeat("x", 74) + "\r\n é\r\n",
		},
		{name: "empty", input: "", expected: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Fold(tt.input); got != tt.expected {
				t.Errorf("Fold(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestEncodeQuotedPrintableLine(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		prefix   string
		value    string
		expected string
	}{
		{
			name:     "newline encoded",
			prefix:   "PROP;P1=V1;ENCODING=QUOTED-PRINTABLE:",
			value:    "foo\r\nbar",
			expected: "PROP;P1=V1;ENCODING=QUOTED-PRINTABLE:foo=0D=0Abar\r\n",
		},
		{
			name:     "soft break at 75",
			prefix:   "PROP;P1=V1;ENCODING=QUOTED-PRINTABLE:",
			value:    "foo\r\nbarxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
			expected: "PROP;P1=V1;ENCODING=QUOTED-PRINTABLE:foo=0D=0Abarxxxxxxxxxxxxxxxxxxxxxxxxxx=\r\n xxx\r\n",
		},
		{name: "equals sign not escaped", prefix: "N:", value: "a=b\r\nc", expected: "N:a=b=0D=0Ac\r\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := EncodeQuotedPrintableLine(tt.prefix, tt.value); got != tt.expected {
				t.Errorf("EncodeQuotedPrintableLine = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestDecodeBase64Strict(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
		valid    bool
	}{
		{name: "missing padding accepted", input: "YQ", expected: "a", valid: true},
		{name: "short padding rejected", input: "YQ=", valid: false},
		{name: "full padding", input: "YQ==", expected: "a", valid: true},
		{name: "too much padding", input: "YQ===", valid: false},
		{name: "whitespace skipped", input: "Y Q=\n=", expected: "a", valid: true},
		{name: "data after padding", input: "YQ=a", valid: false},
		{name: "bad symbol", input: "!!", valid: false},
		{name: "empty", input: "", expected: "", valid: true},
		{name: "truncated group", input: "Y", valid: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := DecodeBase64Strict(tt.input)
			if ok != tt.valid || string(got) != tt.expected {
				t.Errorf("DecodeBase64Strict(%q) = %q, %v; want %q, %v", tt.input, got, ok, tt.expected, tt.valid)
			}
		})
	}
}

func TestDecodeQuotedPrintable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "hex pair", input: "Aach=65n", expected: "Aachen"},
		{name: "soft break crlf", input: "a=\r\nb", expected: "ab"},
		{name: "soft break with trailing blanks", input: "c= \r\nd", expected: "cd"},
		{name: "soft break lf", input: "d=\ne", expected: "de"},
		{name: "literal equals", input: "e=zz", expected: "e=zz"},
		{name: "equals at end dropped", input: "x= ", expected: "x"},
		{name: "hard newline", input: "a=0D=0Ab", expected: "a\r\nb"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := DecodeQuotedPrintable(tt.input); got != tt.expected {
				t.Errorf("DecodeQuotedPrintable(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestDecodeWindows1252(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "euro sign", input: "Euro \x80", expected: "Euro €"},
		{name: "undefined byte kept as control", input: "\x81", expected: "\u0081"},
		{name: "latin1 range", input: "\xFC", expected: "ü"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := DecodeWindows1252(tt.input); got != tt.expected {
				t.Errorf("DecodeWindows1252(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestDecodeISO88591(t *testing.T) {
	t.Parallel()

	if got := DecodeISO88591("umlaut \xFC"); got != "umlaut ü" {
		t.Errorf("DecodeISO88591 = %q", got)
	}
}
