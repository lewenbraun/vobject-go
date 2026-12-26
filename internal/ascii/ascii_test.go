package ascii

import "testing"

func TestUpper(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "plain ascii", input: "vCard", expected: "VCARD"},
		{name: "already upper", input: "ABC-1", expected: "ABC-1"},
		{name: "non ascii untouched", input: "éa", expected: "éA"},
		{name: "empty", input: "", expected: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Upper(tt.input); got != tt.expected {
				t.Errorf("Upper(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestLower(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "plain ascii", input: "VCard", expected: "vcard"},
		{name: "non ascii untouched", input: "ÉA", expected: "Éa"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Lower(tt.input); got != tt.expected {
				t.Errorf("Lower(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}
