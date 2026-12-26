package datetime

import (
	"regexp"

	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	partYear            = "year"
	partMonth           = "month"
	partDate            = "date"
	partHour            = "hour"
	partMinute          = "minute"
	partSecond          = "second"
	partTimezone        = "timezone"
	invalidCardDateTime = "Invalid vCard date-time string: "
	invalidCardTime     = "Invalid vCard time string: "
	emptyMarker         = "-"
	doubleEmptyMarker   = "--"
)

type CardParts struct {
	Year     string
	Month    string
	Date     string
	Hour     string
	Minute   string
	Second   string
	Timezone string
}

var (
	cardDateTimeBasic = regexp.MustCompile(
		`^(?:(?:(?:(?P<year>[0-9]{4})(?:-)?|--)(?P<month>[0-9]{2})?|---)(?P<date>[0-9]{2})?)?` +
			`(?:T(?P<hour>[0-9]{2}|-)(?P<minute>[0-9]{2}|-)?(?P<second>[0-9]{2})?(?:\.[0-9]{3})?` +
			`(?P<timezone>Z|(?:\+|-)(?:[0-9]{4}))?)?$`)
	cardDateTimeExtended = regexp.MustCompile(
		`^(?:(?:(?P<year>[0-9]{4})-|--)(?P<month>[0-9]{2})-(?P<date>[0-9]{2}))?` +
			`(?:T(?:(?P<hour>[0-9]{2}):|-)(?:(?P<minute>[0-9]{2}):|-)?(?P<second>[0-9]{2})?(?:\.[0-9]{3})?` +
			`(?P<timezone>Z|(?:\+|-)(?:[0-9]{2}:[0-9]{2}))?)?$`)
	cardTimeBasic = regexp.MustCompile(
		`^(?P<hour>[0-9]{2}|-)(?P<minute>[0-9]{2}|-)?(?P<second>[0-9]{2})?(?:\.[0-9]{3})?` +
			`(?P<timezone>Z|(?:\+|-)(?:[0-9]{4}))?$`)
	cardTimeExtended = regexp.MustCompile(
		`^(?:(?P<hour>[0-9]{2}):|-)(?:(?P<minute>[0-9]{2}):|-)?(?P<second>[0-9]{2})?(?:\.[0-9]{3})?` +
			`(?P<timezone>Z|(?:\+|-)(?:[0-9]{2}:[0-9]{2}))?$`)
)

func ParseCardDateTime(text string) (CardParts, error) {
	match := firstMatch(text, cardDateTimeBasic, cardDateTimeExtended)
	if match == nil {
		return CardParts{}, vobject.NewInvalidDataError(invalidCardDateTime + text)
	}

	return partsFromGroups(match, cardDateTimeBasic, cardDateTimeExtended, text), nil
}

func ParseCardTime(text string) (CardParts, error) {
	match := firstMatch(text, cardTimeBasic, cardTimeExtended)
	if match == nil {
		return CardParts{}, vobject.NewInvalidDataError(invalidCardTime + text)
	}

	return partsFromGroups(match, cardTimeBasic, cardTimeExtended, text), nil
}

func firstMatch(text string, patterns ...*regexp.Regexp) []string {
	for _, pattern := range patterns {
		if match := pattern.FindStringSubmatch(text); match != nil {
			return match
		}
	}

	return nil
}

func partsFromGroups(match []string, basic, extended *regexp.Regexp, text string) CardParts {
	pattern := basic
	if !basic.MatchString(text) {
		pattern = extended
	}

	groups := map[string]string{}
	for index, name := range pattern.SubexpNames() {
		if name != "" && match[index] != emptyMarker && match[index] != doubleEmptyMarker {
			groups[name] = match[index]
		}
	}

	return partsFromMap(groups)
}

func partsFromMap(groups map[string]string) CardParts {
	return CardParts{
		Year:     groups[partYear],
		Month:    groups[partMonth],
		Date:     groups[partDate],
		Hour:     groups[partHour],
		Minute:   groups[partMinute],
		Second:   groups[partSecond],
		Timezone: groups[partTimezone],
	}
}

func (p CardParts) HasDate() bool {
	return p.Year != "" || p.Month != "" || p.Date != ""
}

func (p CardParts) HasTime() bool {
	return p.Hour != "" || p.Minute != "" || p.Second != ""
}
