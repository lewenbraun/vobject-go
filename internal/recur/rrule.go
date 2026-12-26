package recur

import (
	"strconv"
	"time"

	"github.com/lewenbraun/vobject/internal/value/ical"
	"github.com/lewenbraun/vobject/internal/wallclock"
)

const (
	dateUpperLimit = 253402300799
	hoursPerDay    = 24
	lastHourOfDay  = "23"
)

type RuleIterator struct {
	rule      *rule
	start     time.Time
	current   time.Time
	exhausted bool
	counter   int
	hourJump  int
}

func NewRuleIterator(parts ical.Rule, start time.Time) (*RuleIterator, error) {
	parsed, err := parseRule(parts, start)
	if err != nil {
		return nil, err
	}

	return &RuleIterator{rule: parsed, start: start, current: start}, nil
}

func (it *RuleIterator) Valid() bool {
	if it.exhausted {
		return false
	}

	if it.rule.hasCount {
		return it.counter < it.rule.count
	}

	return !it.rule.hasUntil || !it.current.After(it.rule.until)
}

func (it *RuleIterator) Current() time.Time {
	return it.current
}

func (it *RuleIterator) Rewind() {
	it.current, it.exhausted, it.counter = it.start, false, 0
}

func (it *RuleIterator) Next() {
	switch it.rule.frequency {
	case frequencyHourly:
		it.nextHourly()
	case frequencyDaily:
		it.nextDaily()
	case frequencyWeekly:
		it.nextWeekly()
	case frequencyMonthly:
		it.nextMonthly()
	case frequencyYearly:
		it.nextYearly()
	case frequencySecondly, frequencyMinutely:
	}

	it.counter++
}

func (it *RuleIterator) IsInfinite() bool {
	return it.rule.isInfinite()
}

func (it *RuleIterator) FastForward(moment time.Time) {
	for it.Valid() && it.current.Before(moment) {
		it.Next()
	}
}

func (it *RuleIterator) exceedsUpperLimit() bool {
	if it.current.Unix() > dateUpperLimit {
		it.exhausted = true

		return true
	}

	return false
}

func (it *RuleIterator) advanceAtStartTime(shift func(wallclock.Fields) wallclock.Fields) {
	fields := shift(wallclock.FieldsOf(it.current))
	fields.Hour, fields.Minute, fields.Second = it.start.Clock()
	it.current = wallclock.Rebuild(it.current, fields)
}

func (it *RuleIterator) daysShift(days int) func(wallclock.Fields) wallclock.Fields {
	return func(fields wallclock.Fields) wallclock.Fields {
		fields.Day += days

		return fields
	}
}

func (it *RuleIterator) monthsShift(months int) func(wallclock.Fields) wallclock.Fields {
	return func(fields wallclock.Fields) wallclock.Fields {
		fields.Month += months

		return fields
	}
}

func (it *RuleIterator) yearsShift(years int) func(wallclock.Fields) wallclock.Fields {
	return func(fields wallclock.Fields) wallclock.Fields {
		fields.Year += years

		return fields
	}
}

func (it *RuleIterator) nextHourly() {
	previous := it.current
	it.current = wallclock.AddHours(it.current, it.rule.interval)
	it.adjustForTimeJumps(previous)
}

func (it *RuleIterator) adjustForTimeJumps(previous time.Time) {
	if it.hourJump != 0 {
		it.current = wallclock.AddElapsed(it.current, -time.Duration(it.hourJump)*time.Hour)
		it.hourJump = 0

		return
	}

	if it.rule.interval > 1 {
		expectedHour := (previous.Hour() + it.rule.interval) % hoursPerDay
		it.hourJump = it.current.Hour() - expectedHour
	}
}

func (it *RuleIterator) nextDaily() {
	if len(it.rule.byHour) == 0 && len(it.rule.byDay) == 0 {
		it.advanceAtStartTime(it.daysShift(it.rule.interval))

		return
	}

	days := weekdayNumbers(it.rule.byDay)
	for {
		it.stepDaily()
		if it.exceedsUpperLimit() {
			return
		}

		if it.matchesDaily(days) {
			return
		}
	}
}

func (it *RuleIterator) stepDaily() {
	if len(it.rule.byHour) == 0 {
		it.current = wallclock.AddDays(it.current, it.rule.interval)

		return
	}

	if hourText(it.current) == lastHourOfDay {
		it.current = wallclock.AddDays(it.current, it.rule.interval-1)
	}

	it.current = wallclock.AddHours(it.current, 1)
}

func (it *RuleIterator) matchesDaily(days []int) bool {
	dayOK := len(it.rule.byDay) == 0 || containsInt(days, int(it.current.Weekday()))
	hourOK := len(it.rule.byHour) == 0 || containsText(it.rule.byHour, hourText(it.current))
	monthOK := len(it.rule.byMonth) == 0 || containsText(it.rule.byMonth, strconv.Itoa(int(it.current.Month())))

	return dayOK && hourOK && monthOK
}

func (it *RuleIterator) nextWeekly() {
	if len(it.rule.byHour) == 0 && len(it.rule.byDay) == 0 {
		it.advanceAtStartTime(it.daysShift(it.rule.interval * daysPerWeek))

		return
	}

	days := weekdayNumbers(it.rule.byDay)
	firstDay := -1
	if weekday, exists := weekdayCodes[it.rule.weekStart]; exists {
		firstDay = int(weekday)
	}
	for {
		it.stepWeekly()
		it.rollOverWeek(firstDay)
		if it.matchesWeekly(days) {
			return
		}
	}
}

func (it *RuleIterator) stepWeekly() {
	if len(it.rule.byHour) > 0 {
		it.current = wallclock.AddHours(it.current, 1)

		return
	}

	it.advanceAtStartTime(it.daysShift(1))
}

func (it *RuleIterator) rollOverWeek(firstDay int) {
	atWeekStart := int(it.current.Weekday()) == firstDay && (len(it.rule.byHour) == 0 || it.current.Hour() == 0)
	if !atWeekStart {
		return
	}

	it.current = wallclock.AddWeeks(it.current, it.rule.interval-1)
	if int(it.current.Weekday()) != firstDay {
		it.current = wallclock.LastWeekday(it.current, time.Weekday(firstDay))
	}
}

func (it *RuleIterator) matchesWeekly(days []int) bool {
	dayOK := len(it.rule.byDay) == 0 || containsInt(days, int(it.current.Weekday()))
	hourOK := len(it.rule.byHour) == 0 || containsText(it.rule.byHour, hourText(it.current))

	return dayOK && hourOK
}

func hourText(moment time.Time) string {
	return strconv.Itoa(moment.Hour())
}

func containsInt(values []int, wanted int) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}

	return false
}

func containsText(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}

	return false
}
