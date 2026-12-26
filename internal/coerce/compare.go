package coerce

import "strings"

func Compare(left, right string) int {
	if IsNumeric(left) && IsNumeric(right) {
		return compareNumbers(ParseFloat(left), ParseFloat(right))
	}

	return strings.Compare(left, right)
}

func compareNumbers(left, right float64) int {
	switch {
	case left < right:
		return -1
	case left > right:
		return 1
	}

	return 0
}
