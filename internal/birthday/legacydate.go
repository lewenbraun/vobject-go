package birthday

import (
	"fmt"
	"strings"
	"time"

	"github.com/lewenbraun/vobject/internal/clock"
	"github.com/lewenbraun/vobject/internal/coerce"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	unexpectedCharacter = "Failed to parse time string (%s) at position %d (%c): Unexpected character"
	dateLayout          = "20060102"
	dash                = '-'
	fraction            = '.'
	fieldLength         = 2
	yearLength          = 4
	timeLength          = 6
	compactDateLength   = 8
	monthStart          = 5
	dayStart            = 8
	maxMonth            = 12
	maxDay              = 31
	maxHour             = 24
	maxMinute           = 59
	maxSecond           = 60
	maxDayOfYear        = 366
)

func legacyDate(text string) (time.Time, error) {
	if len(text) > yearLength && text[yearLength] == dash {
		return dashedDate(text)
	}

	return compactDate(text)
}

func unexpected(text string, position int) error {
	return vobject.NewFailure(fmt.Sprintf(unexpectedCharacter, text, position, text[position]))
}

func dashedDate(text string) (time.Time, error) {
	year := number(text[:yearLength])
	month, hasMonth := field(text, monthStart)
	switch {
	case !hasMonth:
		return time.Time{}, unexpected(text, yearLength)
	case month > maxMonth:
		return time.Time{}, unexpected(text, monthStart+1)
	case len(text) == monthStart+fieldLength:
		return calendarDay(year, month, 1), nil
	}

	day, hasDay := field(text, dayStart)
	if text[dayStart-1] != dash || !hasDay {
		return time.Time{}, unexpected(text, dayStart-1)
	}

	if day > maxDay {
		return time.Time{}, unexpected(text, dayStart+1)
	}

	return calendarDay(year, month, day), nil
}

func compactDate(text string) (time.Time, error) {
	digits := leadingDigits(text)
	switch len(digits) {
	case yearLength:
		return yearOnly(digits), nil
	case timeLength:
		if isClockTime(digits) {
			return clockTime(digits), nil
		}

		return time.Time{}, unexpected(text, yearLength)
	case compactDateLength:
		return compactFull(text, digits)
	}

	return time.Time{}, unexpected(text, 0)
}

func compactFull(text, digits string) (time.Time, error) {
	year, month, day := number(digits[:yearLength]), number(digits[yearLength:monthStart+1]), number(digits[monthStart+1:])
	if month <= maxMonth && day <= maxDay {
		return withoutFraction(text, compactDateLength, calendarDay(year, month, day))
	}

	if dayOfYear := number(digits[yearLength : compactDateLength-1]); dayOfYear >= 1 && dayOfYear <= maxDayOfYear {
		return time.Time{}, unexpected(text, compactDateLength-1)
	}

	if isClockTime(digits[:timeLength]) {
		return time.Time{}, unexpected(text, timeLength)
	}

	return time.Time{}, unexpected(text, yearLength)
}

func withoutFraction(text string, offset int, moment time.Time) (time.Time, error) {
	if dot := strings.IndexByte(text[offset:], fraction); dot >= 0 {
		return time.Time{}, unexpected(text, offset+dot+1)
	}

	return moment, nil
}

func yearOnly(digits string) time.Time {
	hour, minute := number(digits[:fieldLength]), number(digits[fieldLength:])
	if hour <= maxHour && minute <= maxMinute {
		return todayAt(hour, minute, 0)
	}

	now := clock.NowUTC()

	return calendarDay(number(digits), int(now.Month()), now.Day())
}

func isClockTime(digits string) bool {
	hour, minute, second := number(digits[:fieldLength]), number(digits[fieldLength:yearLength]), number(digits[yearLength:])

	return hour <= maxHour && minute <= maxMinute && second <= maxSecond
}

func clockTime(digits string) time.Time {
	return todayAt(number(digits[:fieldLength]), number(digits[fieldLength:yearLength]), number(digits[yearLength:]))
}

func todayAt(hour, minute, second int) time.Time {
	now := clock.NowUTC()

	return time.Date(now.Year(), now.Month(), now.Day(), hour, minute, second, 0, time.UTC)
}

func calendarDay(year, month, day int) time.Time {
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
}

func field(text string, start int) (int, bool) {
	if len(text) < start+fieldLength || !allDigits(text[start:start+fieldLength]) {
		return 0, false
	}

	return number(text[start : start+fieldLength]), true
}

func leadingDigits(text string) string {
	end := 0
	for end < len(text) && isDigit(text[end]) {
		end++
	}

	return text[:end]
}

func allDigits(text string) bool {
	return leadingDigits(text) == text
}

func isDigit(character byte) bool {
	return character >= '0' && character <= '9'
}

func number(digits string) int {
	return int(coerce.ParseInt(digits))
}
