package coerce

import "strings"

func IsNumeric(text string) bool {
	trimmed := strings.TrimRight(strings.TrimLeft(text, numericWhitespace), numericWhitespace)
	if trimmed == "" {
		return false
	}

	return leadingNumeric(trimmed) == trimmed
}
