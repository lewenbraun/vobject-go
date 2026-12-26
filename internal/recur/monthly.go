package recur

import (
	"slices"
	"time"

	"github.com/lewenbraun/vobject/internal/coerce"
	"github.com/lewenbraun/vobject/internal/wallclock"
)

const (
	rolloverSafeDayLimit = 29
	daysPerWeek          = 7
)

func (it *RuleIterator) nextMonthly() {
	dayOfMonth := it.current.Day()
	if len(it.rule.byMonthDay) == 0 && len(it.rule.byDay) == 0 {
		it.advanceMonthsKeepingDay(dayOfMonth)

		return
	}

	selected, found := it.selectMonthlyOccurrence(dayOfMonth)
	if !found {
		return
	}

	it.current = wallclock.SetDate(it.current, it.current.Year(), int(it.current.Month()), selected)
	it.current = it.applyStartTime(it.current)
}

func (it *RuleIterator) advanceMonthsKeepingDay(dayOfMonth int) {
	if dayOfMonth < rolloverSafeDayLimit {
		it.advanceAtStartTime(it.monthsShift(it.rule.interval))

		return
	}

	for increase := 1; ; increase++ {
		fields := wallclock.FieldsOf(it.current)
		fields.Month += it.rule.interval * increase
		fields.Hour, fields.Minute, fields.Second = it.start.Clock()
		candidate := wallclock.Rebuild(it.current, fields)
		if candidate.Day() == dayOfMonth {
			it.current = candidate

			return
		}
	}
}

func (it *RuleIterator) selectMonthlyOccurrence(dayOfMonth int) (int, bool) {
	for {
		for _, occurrence := range it.monthlyOccurrences() {
			if occurrence > dayOfMonth {
				return occurrence, true
			}
		}

		it.moveToNextMonthStart()
		dayOfMonth = 0
		if it.rule.hasUntil && it.current.Unix() >= it.rule.until.Unix() {
			return 0, false
		}

		if it.exceedsUpperLimit() {
			return 0, false
		}
	}
}

func (it *RuleIterator) moveToNextMonthStart() {
	fields := wallclock.FieldsOf(it.current)
	fields.Day = 1
	it.current = wallclock.Make(fields, it.current.Location(), false)
	it.current = wallclock.AddMonths(it.current, it.rule.interval)
}

func (it *RuleIterator) applyStartTime(moment time.Time) time.Time {
	hour, minute, second := it.start.Clock()

	return wallclock.SetTime(moment, hour, minute, second)
}

func (it *RuleIterator) monthlyOccurrences() []int {
	byDayResults := it.byDayOccurrences()
	byMonthDayResults := it.byMonthDayOccurrences()

	var result []int
	switch {
	case len(it.rule.byMonthDay) > 0 && len(it.rule.byDay) > 0:
		result = intersect(byMonthDayResults, byDayResults)
	case len(it.rule.byMonthDay) > 0:
		result = byMonthDayResults
	default:
		result = byDayResults
	}

	result = uniqueSorted(result)
	if len(it.rule.bySetPos) == 0 {
		return result
	}

	return it.filterBySetPos(result)
}

func (it *RuleIterator) byDayOccurrences() []int {
	results := []int{}
	for _, dayCode := range it.rule.byDay {
		hits := it.weekdayHitsInMonth(weekdayOf(dayCode))
		if len(dayCode) <= weekdayCodeLength {
			results = append(results, hits...)

			continue
		}

		if hit, ok := pickOrdinal(hits, int(coerce.ParseInt(dayCode[:len(dayCode)-weekdayCodeLength]))); ok {
			results = append(results, hit)
		}
	}

	return results
}

func (it *RuleIterator) weekdayHitsInMonth(weekday time.Weekday) []int {
	firstOfMonth := time.Date(it.current.Year(), it.current.Month(), 1, 0, 0, 0, 0, time.UTC)
	check := firstOfMonth
	if check.Weekday() != weekday {
		check = wallclock.WeekdayOnOrAfter(check, weekday)
	}

	hits := []int{}
	for check.Month() == it.current.Month() {
		hits = append(hits, check.Day())
		check = wallclock.NextWeekday(check, weekday)
	}

	return hits
}

func pickOrdinal(hits []int, offset int) (int, bool) {
	index := offset - 1
	if offset <= 0 {
		index = len(hits) + offset
	}

	if index < 0 || index >= len(hits) {
		return 0, false
	}

	return hits[index], true
}

func (it *RuleIterator) byMonthDayOccurrences() []int {
	results := []int{}
	daysInMonth := wallclock.DaysInMonth(it.current)
	for _, text := range it.rule.byMonthDay {
		monthDay := int(coerce.ParseInt(text))
		switch {
		case monthDay > daysInMonth || monthDay < -daysInMonth:
			continue
		case monthDay > 0:
			results = append(results, monthDay)
		default:
			results = append(results, daysInMonth+1+monthDay)
		}
	}

	return results
}

func intersect(first, second []int) []int {
	kept := []int{}
	for _, candidate := range first {
		if containsInt(second, candidate) {
			kept = append(kept, candidate)
		}
	}

	return kept
}

func uniqueSorted(values []int) []int {
	sorted := slices.Clone(values)
	slices.Sort(sorted)

	return slices.Compact(sorted)
}

func (it *RuleIterator) filterBySetPos(result []int) []int {
	filtered := []int{}
	for _, text := range it.rule.bySetPos {
		position := int(coerce.ParseInt(text))
		if position < 0 {
			position = len(result) + position + 1
		}

		if position-1 >= 0 && position-1 < len(result) {
			filtered = append(filtered, result[position-1])
		}
	}

	slices.Sort(filtered)

	return filtered
}
