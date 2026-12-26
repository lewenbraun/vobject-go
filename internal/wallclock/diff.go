package wallclock

import "time"

const (
	secondsPerDay = 86400
	hoursPerDay   = 24
)

func Diff(start, end time.Time) (int, int) {
	local := end.In(start.Location())
	days := daysBetween(start, local)
	seconds := ClockSeconds(local) - ClockSeconds(start)
	if seconds < 0 {
		seconds += secondsPerDay
		days--
	}

	return days, seconds
}

func daysBetween(start, end time.Time) int {
	startDay := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
	endDay := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, time.UTC)

	return int(endDay.Sub(startDay).Hours() / hoursPerDay)
}
