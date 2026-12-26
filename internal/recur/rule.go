package recur

import (
	"regexp"
	"time"

	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/coerce"
	"github.com/lewenbraun/vobject/internal/datetime"
	"github.com/lewenbraun/vobject/internal/value/ical"
	"github.com/lewenbraun/vobject/internal/vobject"
)

type frequency string

const (
	frequencySecondly frequency = "secondly"
	frequencyMinutely frequency = "minutely"
	frequencyHourly   frequency = "hourly"
	frequencyDaily    frequency = "daily"
	frequencyWeekly   frequency = "weekly"
	frequencyMonthly  frequency = "monthly"
	frequencyYearly   frequency = "yearly"
)

const (
	unknownFrequency  = "Unknown value for FREQ="
	positiveRequired  = " in RRULE must be a positive integer!"
	invalidByDay      = "Invalid part in BYDAY clause: "
	byYearDayRange    = "BYYEARDAY in RRULE must have value(s) from 1 to 366, or -366 to -1!"
	byWeekNoRange     = "BYWEEKNO in RRULE must have value(s) from 1 to 53, or -53 to -1!"
	byMonthRange      = "BYMONTH in RRULE must have value(s) between 1 and 12!"
	notSupportedPart  = "Not supported: "
	defaultWeekStart  = "MO"
	partFrequency     = "FREQ"
	partCount         = "COUNT"
	partInterval      = "INTERVAL"
	maxMonthNumber    = 12
	maxWeekNumber     = 53
	maxYearDayNumber  = 366
	weekdayCodeLength = 2
)

var (
	knownFrequencies = map[frequency]bool{
		frequencySecondly: true, frequencyMinutely: true, frequencyHourly: true, frequencyDaily: true,
		frequencyWeekly: true, frequencyMonthly: true, frequencyYearly: true,
	}
	byDayPattern = regexp.MustCompile(`(?i)^(-|\+)?([1-5])?(MO|TU|WE|TH|FR|SA|SU)$`)
	weekdayCodes = map[string]time.Weekday{
		"SU": time.Sunday, "MO": time.Monday, "TU": time.Tuesday, "WE": time.Wednesday,
		"TH": time.Thursday, "FR": time.Friday, "SA": time.Saturday,
	}
)

type rule struct {
	frequency  frequency
	count      int
	hasCount   bool
	interval   int
	until      time.Time
	hasUntil   bool
	byHour     []string
	byDay      []string
	byMonthDay []string
	byYearDay  []string
	byWeekNo   []string
	byMonth    []string
	bySetPos   []string
	weekStart  string
}

func parseRule(parts ical.Rule, start time.Time) (*rule, error) {
	parsed := &rule{interval: 1, weekStart: defaultWeekStart}
	for _, part := range parts {
		if err := parsed.apply(part, start); err != nil {
			return nil, err
		}
	}

	return parsed, nil
}

func (r *rule) apply(part ical.RulePart, start time.Time) error {
	switch part.Name {
	case partFrequency:
		return r.applyFrequency(part.Values)
	case "UNTIL":
		return r.applyUntil(part.Values, start)
	case partInterval, partCount:
		return r.applyCounter(part.Name, part.Values)
	case "BYDAY":
		return r.applyByDay(part.Values)
	case "BYYEARDAY":
		r.byYearDay = part.Values

		return checkRange(part.Values, byYearDayRange, maxYearDayNumber, true)
	case "BYWEEKNO":
		r.byWeekNo = part.Values

		return checkRange(part.Values, byWeekNoRange, maxWeekNumber, true)
	case "BYMONTH":
		r.byMonth = part.Values

		return checkRange(part.Values, byMonthRange, maxMonthNumber, false)
	}

	return r.applyListPart(part)
}

func (r *rule) applyListPart(part ical.RulePart) error {
	switch part.Name {
	case "BYSECOND", "BYMINUTE":
		return nil
	case "BYHOUR":
		r.byHour = part.Values
	case "BYMONTHDAY":
		r.byMonthDay = part.Values
	case "BYSETPOS":
		r.bySetPos = part.Values
	case "WKST":
		r.weekStart = ascii.Upper(joined(part.Values))
	default:
		return vobject.NewInvalidDataError(notSupportedPart + part.Name)
	}

	return nil
}

func (r *rule) applyFrequency(values []string) error {
	candidate := frequency(ascii.Lower(joined(values)))
	if !knownFrequencies[candidate] {
		if len(values) > 1 {
			return vobject.NewInvalidDataError(unknownFrequency + "ARRAY")
		}

		return vobject.NewInvalidDataError(unknownFrequency + ascii.Upper(string(candidate)))
	}

	r.frequency = candidate

	return nil
}

func (r *rule) applyUntil(values []string, start time.Time) error {
	until, _, err := datetime.Parse(joined(values), start.Location())
	if err != nil {
		return err
	}

	if until.Before(start) {
		until = start
	}

	r.until, r.hasUntil = until, true

	return nil
}

func (r *rule) applyCounter(name string, values []string) error {
	number := int(coerce.ParseInt(joined(values)))
	if number < 1 {
		return vobject.NewInvalidDataError(name + positiveRequired)
	}

	if name == partCount {
		r.count, r.hasCount = number, true

		return nil
	}

	r.interval = number

	return nil
}

func (r *rule) applyByDay(values []string) error {
	for _, part := range values {
		if !byDayPattern.MatchString(part) {
			return vobject.NewInvalidDataError(invalidByDay + part)
		}
	}

	r.byDay = values

	return nil
}

func checkRange(values []string, message string, limit int64, forbidZero bool) error {
	for _, value := range values {
		number := coerce.ParseInt(value)
		outside := number < -limit || number > limit || (forbidZero && number == 0) || (!forbidZero && number < 1)
		if !coerce.IsNumeric(value) || outside {
			return vobject.NewInvalidDataError(message)
		}
	}

	return nil
}

func joined(values []string) string {
	if len(values) == 1 {
		return values[0]
	}

	text := ""
	for index, value := range values {
		if index > 0 {
			text += ","
		}

		text += value
	}

	return text
}

func (r *rule) isInfinite() bool {
	return !r.hasCount && !r.hasUntil
}

func weekdayOf(code string) time.Weekday {
	return weekdayCodes[code[len(code)-weekdayCodeLength:]]
}

func weekdayNumbers(codes []string) []int {
	numbers := make([]int, 0, len(codes))
	for _, code := range codes {
		numbers = append(numbers, int(weekdayOf(code)))
	}

	return numbers
}
