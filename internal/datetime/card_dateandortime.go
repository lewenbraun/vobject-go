package datetime

import (
	"regexp"

	"github.com/lewenbraun/vobject/internal/vobject"
)

var (
	cardValueDate = regexp.MustCompile(
		`^(?:(?P<year0>\d{4})(?P<month0>\d\d)(?P<date0>\d\d)|(?P<year1>\d{4})-(?P<month1>\d\d)|--(?P<month2>\d\d)(?P<date1>\d\d)?|---(?P<date2>\d\d))$`)
	cardValueTime = regexp.MustCompile(
		`^(?:((?P<hour0>\d\d)((?P<minute0>\d\d)(?P<second0>\d\d)?)?|-(?P<minute1>\d\d)(?P<second1>\d\d)?|--(?P<second2>\d\d))` +
			`(?P<timezone>(Z|[+\-]\d\d(\d\d)?))?)$`)
	cardValueDateTime = regexp.MustCompile(
		`^(?:((?P<year0>\d{4})(?P<month0>\d\d)(?P<date0>\d\d)|--(?P<month1>\d\d)(?P<date1>\d\d)|---(?P<date2>\d\d))` +
			`T(?P<hour>\d\d)((?P<minute>\d\d)(?P<second>\d\d)?)?(?P<timezone>(Z|[+\-]\d\d(\d\d?)))?)$`)
)

var cardPartAliases = map[string]string{
	"year0": partYear, "year1": partYear,
	"month0": partMonth, "month1": partMonth, "month2": partMonth,
	"date0": partDate, "date1": partDate, "date2": partDate,
	"hour0": partHour, partHour: partHour,
	"minute0": partMinute, "minute1": partMinute, partMinute: partMinute,
	"second0": partSecond, "second1": partSecond, "second2": partSecond, partSecond: partSecond,
	partTimezone: partTimezone,
}

func ParseCardDateAndOrTime(text string) (CardParts, error) {
	for _, pattern := range []*regexp.Regexp{cardValueDate, cardValueDateTime, cardValueTime} {
		if match := pattern.FindStringSubmatch(text); match != nil {
			return mergedParts(pattern, match), nil
		}
	}

	return CardParts{}, vobject.NewInvalidDataError(invalidCardDateTime + text)
}

func mergedParts(pattern *regexp.Regexp, match []string) CardParts {
	groups := map[string]string{}
	for index, name := range pattern.SubexpNames() {
		if canonical, known := cardPartAliases[name]; known && match[index] != "" {
			groups[canonical] = match[index]
		}
	}

	return partsFromMap(groups)
}
