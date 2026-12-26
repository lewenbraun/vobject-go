package coerce

import (
	"math"
	"strconv"
	"strings"
)

const jsonPrecision = 17

func FormatFloatJSON(value float64) string {
	switch {
	case math.IsNaN(value) || math.IsInf(value, 0):
		return "0"
	case value == 0:
		return formatZero(value)
	}

	digits, pointPosition := shortestDigits(math.Abs(value))
	sign := ""
	if value < 0 {
		sign = "-"
	}

	if pointPosition < -3 || pointPosition > jsonPrecision {
		return sign + strings.ToLower(exponential(digits, pointPosition))
	}

	return sign + fixed(digits, pointPosition)
}

func shortestDigits(value float64) (string, int) {
	scientific := strconv.FormatFloat(value, 'e', -1, 64)
	mantissa, exponentText, _ := strings.Cut(scientific, "e")
	exponent, _ := strconv.Atoi(exponentText)
	digits := strings.TrimRight(strings.ReplaceAll(mantissa, ".", ""), "0")

	return digits, exponent + 1
}
