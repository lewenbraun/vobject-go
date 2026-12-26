package datetime

import (
	"regexp"
	"strconv"
	"time"

	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	incorrectDateTime = "The supplied iCalendar datetime value is incorrect: "
	incorrectDate     = "The supplied iCalendar date value is incorrect: "
	maxMonth          = 12
	maxDay            = 31
	maxHour           = 24
	utcSuffix         = "Z"
	dateLength        = 8
)

var (
	dateTimePattern = regexp.MustCompile(`^([0-9]{4})([0-1][0-9])([0-3][0-9])T([0-2][0-9])([0-5][0-9])([0-5][0-9])(Z?)$`)
	datePattern     = regexp.MustCompile(`^([0-9]{4})([0-1][0-9])([0-3][0-9])$`)
)

func ParseDateTime(text string, location *time.Location) (time.Time, error) {
	match := dateTimePattern.FindStringSubmatch(text)
	if match == nil {
		return time.Time{}, vobject.NewInvalidDataError(incorrectDateTime + text)
	}

	if match[7] == utcSuffix || location == nil {
		location = time.UTC
	}

	fields := numbers(match[1:7])
	if !calendarFieldsAreSane(fields) {
		return time.Time{}, vobject.NewInvalidDataError(incorrectDateTime + text)
	}

	return time.Date(fields[0], time.Month(fields[1]), fields[2], fields[3], fields[4], fields[5], 0, location), nil
}

func ParseDate(text string, location *time.Location) (time.Time, error) {
	match := datePattern.FindStringSubmatch(text)
	if match == nil {
		return time.Time{}, vobject.NewInvalidDataError(incorrectDate + text)
	}

	if location == nil {
		location = time.UTC
	}

	fields := numbers(match[1:4])
	if !calendarFieldsAreSane(fields) {
		return time.Time{}, vobject.NewInvalidDataError(incorrectDate + text)
	}

	return time.Date(fields[0], time.Month(fields[1]), fields[2], 0, 0, 0, 0, location), nil
}

func numbers(digits []string) []int {
	values := make([]int, 0, len(digits))
	for _, digit := range digits {
		number, _ := strconv.Atoi(digit)
		values = append(values, number)
	}

	return values
}

func calendarFieldsAreSane(fields []int) bool {
	if fields[1] > maxMonth || fields[2] > maxDay {
		return false
	}

	return len(fields) < 4 || fields[3] <= maxHour
}

func Parse(text string, location *time.Location) (time.Time, *Interval, error) {
	if looksLikeDuration(text) {
		interval, err := ParseDuration(text)

		return time.Time{}, interval, err
	}

	if len(text) == dateLength {
		date, err := ParseDate(text, location)

		return date, nil, err
	}

	dateTime, err := ParseDateTime(text, location)

	return dateTime, nil, err
}

func looksLikeDuration(text string) bool {
	if text == "" {
		return false
	}

	return text[0] == 'P' || (text[0] == '-' && len(text) > 1 && text[1] == 'P')
}
