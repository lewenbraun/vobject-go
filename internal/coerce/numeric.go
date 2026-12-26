package coerce

import (
	"math"
	"strconv"
	"strings"
)

const numericWhitespace = " \t\n\r\v\f"

func ParseInt(text string) int64 {
	numeric := leadingNumeric(text)
	if numeric == "" {
		return 0
	}

	if isIntegerLiteral(numeric) {
		return saturatedInteger(numeric)
	}

	return truncateToInt(ParseFloat(numeric))
}

func isIntegerLiteral(numeric string) bool {
	return !strings.ContainsAny(numeric, ".eE")
}

func saturatedInteger(numeric string) int64 {
	parsed, err := strconv.ParseInt(numeric, 10, 64)
	if err == nil {
		return parsed
	}

	if strings.HasPrefix(numeric, "-") {
		return math.MinInt64
	}

	return math.MaxInt64
}

func truncateToInt(value float64) int64 {
	switch {
	case math.IsNaN(value):
		return 0
	case value >= math.MaxInt64:
		return math.MaxInt64
	case value <= math.MinInt64:
		return math.MinInt64
	}

	return int64(value)
}

func leadingNumeric(text string) string {
	trimmed := strings.TrimLeft(text, numericWhitespace)
	scanner := numericScanner{text: trimmed}
	scanner.sign()
	hasInteger := scanner.digits()
	hasFraction := scanner.fraction()
	if !hasInteger && !hasFraction {
		return ""
	}

	scanner.exponent()

	return trimmed[:scanner.position]
}

type numericScanner struct {
	text     string
	position int
}

func (s *numericScanner) sign() {
	if s.position < len(s.text) && (s.text[s.position] == '+' || s.text[s.position] == '-') {
		s.position++
	}
}

func (s *numericScanner) digits() bool {
	start := s.position
	for s.position < len(s.text) && isDigit(s.text[s.position]) {
		s.position++
	}

	return s.position > start
}

func (s *numericScanner) fraction() bool {
	if s.position >= len(s.text) || s.text[s.position] != '.' {
		return false
	}

	dotPosition := s.position
	s.position++
	if s.digits() {
		return true
	}

	hasIntegerBefore := dotPosition > 0 && isDigit(s.text[dotPosition-1])
	if !hasIntegerBefore {
		s.position = dotPosition
	}

	return false
}

func (s *numericScanner) exponent() {
	if s.position >= len(s.text) || (s.text[s.position] != 'e' && s.text[s.position] != 'E') {
		return
	}

	exponentStart := s.position
	s.position++
	s.sign()
	if !s.digits() {
		s.position = exponentStart
	}
}

func isDigit(current byte) bool {
	return current >= '0' && current <= '9'
}
