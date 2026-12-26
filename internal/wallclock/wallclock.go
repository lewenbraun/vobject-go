package wallclock

import "time"

const (
	daysPerWeek       = 7
	secondsPerHour    = 3600
	halfHour          = 30 * time.Minute
	isoWeekAnchorDay  = 4
	isoWeekdayOffset  = 1
	calendarWeekStart = time.Monday
)

var overlapProbes = []time.Duration{-time.Hour, time.Hour, -halfHour, halfHour}

type Fields struct {
	Year, Month, Day, Hour, Minute, Second int
}

func FieldsOf(moment time.Time) Fields {
	year, month, day := moment.Date()
	hour, minute, second := moment.Clock()

	return Fields{Year: year, Month: int(month), Day: day, Hour: hour, Minute: minute, Second: second}
}

func Make(fields Fields, location *time.Location, preferDST bool) time.Time {
	candidate := time.Date(fields.Year, time.Month(fields.Month), fields.Day, fields.Hour, fields.Minute, fields.Second, 0, location)
	if FieldsOf(candidate) != normalized(fields) {
		return resolveGapForward(candidate, fields)
	}

	if candidate.IsDST() == preferDST {
		return candidate
	}

	for _, probe := range overlapProbes {
		alternative := candidate.Add(probe)
		if FieldsOf(alternative) == FieldsOf(candidate) && alternative.IsDST() == preferDST {
			return alternative
		}
	}

	return candidate
}

func resolveGapForward(candidate time.Time, fields Fields) time.Time {
	wanted := time.Date(fields.Year, time.Month(fields.Month), fields.Day, fields.Hour, fields.Minute, fields.Second, 0, time.UTC)
	actual := FieldsOf(candidate)
	wallTime := time.Date(actual.Year, time.Month(actual.Month), actual.Day, actual.Hour, actual.Minute, actual.Second, 0, time.UTC)
	if wallTime.Before(wanted) {
		return candidate.Add(wanted.Sub(wallTime))
	}

	return candidate
}

func normalized(fields Fields) Fields {
	return FieldsOf(time.Date(fields.Year, time.Month(fields.Month), fields.Day, fields.Hour, fields.Minute, fields.Second, 0, time.UTC).In(time.UTC))
}

func Rebuild(moment time.Time, fields Fields) time.Time {
	return Make(fields, moment.Location(), moment.IsDST())
}

func AddDays(moment time.Time, days int) time.Time {
	fields := FieldsOf(moment)
	fields.Day += days

	return Rebuild(moment, fields)
}

func AddWeeks(moment time.Time, weeks int) time.Time {
	return AddDays(moment, weeks*daysPerWeek)
}

func AddMonths(moment time.Time, months int) time.Time {
	fields := FieldsOf(moment)
	fields.Month += months

	return Rebuild(moment, fields)
}

func AddYears(moment time.Time, years int) time.Time {
	fields := FieldsOf(moment)
	fields.Year += years

	return Rebuild(moment, fields)
}

func AddHours(moment time.Time, hours int) time.Time {
	fields := FieldsOf(moment)
	fields.Hour += hours

	return Rebuild(moment, fields)
}

func AddSeconds(moment time.Time, seconds int) time.Time {
	fields := FieldsOf(moment)
	fields.Second += seconds

	return Rebuild(moment, fields)
}

func AddElapsed(moment time.Time, elapsed time.Duration) time.Time {
	return moment.Add(elapsed)
}

func SetTime(moment time.Time, hour, minute, second int) time.Time {
	fields := FieldsOf(moment)
	fields.Hour, fields.Minute, fields.Second = hour, minute, second

	return Rebuild(moment, fields)
}

func SetDate(moment time.Time, year, month, day int) time.Time {
	fields := FieldsOf(moment)
	fields.Year, fields.Month, fields.Day = year, month, day

	return Rebuild(moment, fields)
}

func SetISODate(moment time.Time, year, week, weekday int) time.Time {
	anchor := time.Date(year, time.January, isoWeekAnchorDay, 0, 0, 0, 0, time.UTC)
	daysSinceMonday := (int(anchor.Weekday()) + daysPerWeek - int(calendarWeekStart)) % daysPerWeek
	firstMonday := anchor.AddDate(0, 0, -daysSinceMonday)
	target := firstMonday.AddDate(0, 0, (week-1)*daysPerWeek+(weekday-isoWeekdayOffset))
	fields := FieldsOf(moment)
	fields.Year, fields.Month, fields.Day = target.Year(), int(target.Month()), target.Day()

	return Rebuild(moment, fields)
}

func WeekdayOnOrAfter(moment time.Time, weekday time.Weekday) time.Time {
	return midnightShiftedBy(moment, (int(weekday)-int(moment.Weekday())+daysPerWeek)%daysPerWeek)
}

func NextWeekday(moment time.Time, weekday time.Weekday) time.Time {
	shift := (int(weekday) - int(moment.Weekday()) + daysPerWeek) % daysPerWeek
	if shift == 0 {
		shift = daysPerWeek
	}

	return midnightShiftedBy(moment, shift)
}

func LastWeekday(moment time.Time, weekday time.Weekday) time.Time {
	shift := (int(moment.Weekday()) - int(weekday) + daysPerWeek) % daysPerWeek
	if shift == 0 {
		shift = daysPerWeek
	}

	return midnightShiftedBy(moment, -shift)
}

func midnightShiftedBy(moment time.Time, days int) time.Time {
	fields := FieldsOf(moment)
	fields.Day += days
	fields.Hour, fields.Minute, fields.Second = 0, 0, 0

	return Rebuild(moment, fields)
}

func DaysInMonth(moment time.Time) int {
	firstOfNext := time.Date(moment.Year(), moment.Month()+1, 1, 0, 0, 0, 0, time.UTC)

	return firstOfNext.AddDate(0, 0, -1).Day()
}

func ISOWeekday(moment time.Time) int {
	if moment.Weekday() == time.Sunday {
		return daysPerWeek
	}

	return int(moment.Weekday())
}

func ClockSeconds(moment time.Time) int {
	hour, minute, second := moment.Clock()

	return hour*secondsPerHour + minute*int(time.Minute/time.Second) + second
}
