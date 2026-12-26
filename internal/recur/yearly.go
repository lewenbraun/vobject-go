package recur

import (
	"strconv"
	"time"

	"github.com/lewenbraun/vobject/internal/coerce"
	"github.com/lewenbraun/vobject/internal/wallclock"
)

const (
	leapDay          = 29
	monthsPerYear    = 12
	lastMonthDay     = 31
	defaultWeekDay   = 1
	daysInWeekAsList = 7
)

func (it *RuleIterator) nextYearly() {
	if len(it.rule.byMonth) == 0 {
		it.nextYearlyWithoutMonths()

		return
	}

	if len(it.rule.byDay) > 0 || len(it.rule.byMonthDay) > 0 {
		it.nextYearlyExpanded()

		return
	}

	year, month := it.current.Year(), int(it.current.Month())
	year, month = it.advanceToListedMonth(year, month)
	it.current = wallclock.SetDate(it.current, year, month, it.current.Day())
	it.current = it.applyStartTime(it.current)
}

func (it *RuleIterator) nextYearlyWithoutMonths() {
	switch {
	case it.current.Month() == time.February && it.current.Day() == leapDay:
		it.nextLeapDay()
	case it.rule.byWeekNo != nil:
		it.nextByWeekNumber()
	case it.rule.byYearDay != nil:
		it.nextByYearDay()
	default:
		it.advanceAtStartTime(it.yearsShift(it.rule.interval))
	}
}

func (it *RuleIterator) nextLeapDay() {
	for counter := 1; ; counter++ {
		candidate := wallclock.AddYears(it.current, it.rule.interval*counter)
		if candidate.Month() == time.February {
			it.current = candidate

			return
		}
	}
}

func (it *RuleIterator) dayOffsets(fallback []int) []int {
	if len(it.rule.byDay) == 0 {
		return fallback
	}

	return weekdayNumbers(it.rule.byDay)
}

func (it *RuleIterator) nextByWeekNumber() {
	offsets := it.dayOffsets([]int{defaultWeekDay})
	for year := it.current.Year(); ; year += it.rule.interval {
		candidates := []time.Time{}
		for _, weekText := range it.rule.byWeekNo {
			for _, offset := range offsets {
				candidate := wallclock.SetISODate(it.current, year, int(coerce.ParseInt(weekText)), offset)
				if candidate.After(it.current) {
					candidates = append(candidates, candidate)
				}
			}
		}

		if len(candidates) > 0 {
			it.current = earliest(candidates)

			return
		}
	}
}

func (it *RuleIterator) nextByYearDay() {
	offsets := it.dayOffsets([]int{1, 2, 3, 4, 5, 6, daysInWeekAsList})
	for year := it.current.Year(); ; year += it.rule.interval {
		candidates := []time.Time{}
		for _, dayText := range it.rule.byYearDay {
			candidate := it.yearDayCandidate(year, int(coerce.ParseInt(dayText)))
			if candidate.After(it.current) && containsInt(offsets, wallclock.ISOWeekday(candidate)) {
				candidates = append(candidates, candidate)
			}
		}

		if len(candidates) > 0 {
			it.current = earliest(candidates)

			return
		}
	}
}

func (it *RuleIterator) yearDayCandidate(year, yearDay int) time.Time {
	if yearDay > 0 {
		return wallclock.AddDays(wallclock.SetDate(it.current, year, 1, 1), yearDay-1)
	}

	shift := yearDay + 1
	if shift < 0 {
		shift = -shift
	}

	return wallclock.AddDays(wallclock.SetDate(it.current, year, monthsPerYear, lastMonthDay), -shift)
}

func earliest(candidates []time.Time) time.Time {
	best := candidates[0]
	for _, candidate := range candidates[1:] {
		if candidate.Before(best) {
			best = candidate
		}
	}

	return best
}

func (it *RuleIterator) nextYearlyExpanded() {
	year, month, dayOfMonth := it.current.Year(), int(it.current.Month()), it.current.Day()
	advanced := false
	for {
		if selected, ok := it.selectExpandedOccurrence(month, dayOfMonth, advanced); ok {
			it.current = wallclock.SetDate(it.current, year, month, selected)
			it.current = it.applyStartTime(it.current)

			return
		}

		dayOfMonth, advanced = 1, true
		year, month = it.advanceToListedMonth(year, month)
		it.current = wallclock.SetDate(it.current, year, month, dayOfMonth)
		if it.exceedsUpperLimit() {
			return
		}
	}
}

func (it *RuleIterator) selectExpandedOccurrence(month, dayOfMonth int, advanced bool) (int, bool) {
	listed := containsText(it.rule.byMonth, strconv.Itoa(month))
	for _, occurrence := range it.monthlyOccurrences() {
		if (occurrence > dayOfMonth || advanced) && listed {
			return occurrence, true
		}
	}

	return 0, false
}

func (it *RuleIterator) advanceToListedMonth(year, month int) (int, int) {
	for {
		month++
		if month > monthsPerYear {
			year += it.rule.interval
			month = 1
		}

		if containsText(it.rule.byMonth, strconv.Itoa(month)) {
			return year, month
		}
	}
}
