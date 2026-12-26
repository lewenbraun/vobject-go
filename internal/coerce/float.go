package coerce

import (
	"math"
	"strconv"
	"strings"
)

const (
	floatPrecision   = 14
	exponentMarker   = "E"
	infinityText     = "INF"
	notANumberText   = "NAN"
	negativeZeroText = "-0"
)

func ParseFloat(text string) float64 {
	numeric := leadingNumeric(text)
	if numeric == "" {
		return 0
	}

	parsed, err := strconv.ParseFloat(numeric, 64)
	if err != nil {
		return parseOverflow(numeric, parsed)
	}

	return parsed
}

func parseOverflow(numeric string, parsed float64) float64 {
	if strings.HasPrefix(numeric, "-") {
		return math.Inf(-1)
	}

	if math.IsInf(parsed, 0) {
		return parsed
	}

	return 0
}

func FormatFloat(value float64) string {
	switch {
	case math.IsNaN(value):
		return notANumberText
	case math.IsInf(value, 1):
		return infinityText
	case math.IsInf(value, -1):
		return "-" + infinityText
	case value == 0:
		return formatZero(value)
	}

	return formatFinite(value)
}

func formatZero(value float64) string {
	if math.Signbit(value) {
		return negativeZeroText
	}

	return "0"
}

func formatFinite(value float64) string {
	digits, pointPosition := significantDigits(math.Abs(value))
	sign := ""
	if value < 0 {
		sign = "-"
	}

	if pointPosition < -3 || pointPosition > floatPrecision {
		return sign + exponential(digits, pointPosition)
	}

	return sign + fixed(digits, pointPosition)
}

func significantDigits(value float64) (string, int) {
	scientific := strconv.FormatFloat(value, 'e', floatPrecision-1, 64)
	mantissa, exponentText, _ := strings.Cut(scientific, "e")
	exponent, _ := strconv.Atoi(exponentText)
	digits := strings.TrimRight(strings.ReplaceAll(mantissa, ".", ""), "0")

	return digits, exponent + 1
}

func exponential(digits string, pointPosition int) string {
	fraction := digits[1:]
	if fraction == "" {
		fraction = "0"
	}

	exponent := pointPosition - 1
	exponentSign := "+"
	if exponent < 0 {
		exponentSign = "-"
		exponent = -exponent
	}

	return digits[:1] + "." + fraction + exponentMarker + exponentSign + strconv.Itoa(exponent)
}

func fixed(digits string, pointPosition int) string {
	if pointPosition <= 0 {
		return "0." + strings.Repeat("0", -pointPosition) + digits
	}

	if pointPosition >= len(digits) {
		return digits + strings.Repeat("0", pointPosition-len(digits))
	}

	return digits[:pointPosition] + "." + digits[pointPosition:]
}
