package wallclock

import (
	"testing"
	"time"
)

const layout = "2006-01-02 15:04:05 MST"

func berlin(t *testing.T) *time.Location {
	t.Helper()

	location, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}

	return location
}

func at(t *testing.T, text string, preferDST bool) time.Time {
	t.Helper()

	parsed, err := time.Parse("2006-01-02 15:04:05", text)
	if err != nil {
		t.Fatal(err)
	}

	return Make(FieldsOf(parsed), berlin(t), preferDST)
}

func TestMakeResolvesGapsForward(t *testing.T) {
	t.Parallel()

	if got := at(t, "2026-03-29 02:30:00", false).Format(layout); got != "2026-03-29 03:30:00 CEST" {
		t.Errorf("gap = %s", got)
	}
}

func TestMakeResolvesGapsAcrossZones(t *testing.T) {
	t.Parallel()

	tests := []struct {
		zone, input, expected string
	}{
		{"America/New_York", "2014-03-09 02:30:00", "2014-03-09 03:30:00 -04:00"},
		{"Australia/Lord_Howe", "2026-10-04 02:15:00", "2026-10-04 02:45:00 +11:00"},
		{"Pacific/Apia", "2011-12-30 12:00:00", "2011-12-31 12:00:00 +14:00"},
	}
	for _, tt := range tests {
		t.Run(tt.zone, func(t *testing.T) {
			t.Parallel()

			location, err := time.LoadLocation(tt.zone)
			if err != nil {
				t.Fatal(err)
			}

			parsed, err := time.Parse("2006-01-02 15:04:05", tt.input)
			if err != nil {
				t.Fatal(err)
			}

			if got := Make(FieldsOf(parsed), location, false).Format("2006-01-02 15:04:05 -07:00"); got != tt.expected {
				t.Errorf("gap = %s, want %s", got, tt.expected)
			}
		})
	}
}

func TestMakeResolvesOverlapByPreference(t *testing.T) {
	t.Parallel()

	if got := at(t, "2026-10-25 02:30:00", false).Format(layout); got != "2026-10-25 02:30:00 CET" {
		t.Errorf("standard preference = %s", got)
	}

	if got := at(t, "2026-10-25 02:30:00", true).Format(layout); got != "2026-10-25 02:30:00 CEST" {
		t.Errorf("summer preference = %s", got)
	}
}

func TestArithmeticFollowsTheReference(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		start    string
		startDST bool
		apply    func(time.Time) time.Time
		expected string
	}{
		{name: "day keeps wall clock across dst", start: "2026-03-28 23:30:00", apply: func(m time.Time) time.Time { return AddDays(m, 1) }, expected: "2026-03-29 23:30:00 CEST"},
		{name: "day into overlap keeps summer flag", start: "2026-10-24 02:30:00", startDST: true, apply: func(m time.Time) time.Time { return AddDays(m, 1) }, expected: "2026-10-25 02:30:00 CEST"},
		{name: "day back into overlap keeps winter flag", start: "2026-10-26 02:30:00", apply: func(m time.Time) time.Time { return AddDays(m, -1) }, expected: "2026-10-25 02:30:00 CET"},
		{name: "month overflow", start: "2026-01-31 10:00:00", apply: func(m time.Time) time.Time { return AddMonths(m, 1) }, expected: "2026-03-03 10:00:00 CET"},
		{name: "leap year overflow", start: "2024-02-29 10:00:00", apply: func(m time.Time) time.Time { return AddYears(m, 1) }, expected: "2025-03-01 10:00:00 CET"},
		{name: "hours are wall clock", start: "2026-03-29 03:30:00", startDST: true, apply: func(m time.Time) time.Time { return AddHours(m, -1) }, expected: "2026-03-29 03:30:00 CEST"},
		{name: "seconds are wall clock", start: "2026-03-29 01:30:00", apply: func(m time.Time) time.Time { return AddSeconds(m, 7200) }, expected: "2026-03-29 03:30:00 CEST"},
		{name: "elapsed interval", start: "2026-03-29 01:30:00", apply: func(m time.Time) time.Time { return AddElapsed(m, 2*time.Hour) }, expected: "2026-03-29 04:30:00 CEST"},
		{name: "set time into gap", start: "2026-03-29 03:30:00", startDST: true, apply: func(m time.Time) time.Time { return SetTime(m, 2, 30, 0) }, expected: "2026-03-29 03:30:00 CEST"},
		{name: "weekday on or after", start: "2026-01-07 10:00:00", apply: func(m time.Time) time.Time { return WeekdayOnOrAfter(m, time.Wednesday) }, expected: "2026-01-07 00:00:00 CET"},
		{name: "next weekday", start: "2026-01-07 10:00:00", apply: func(m time.Time) time.Time { return NextWeekday(m, time.Wednesday) }, expected: "2026-01-14 00:00:00 CET"},
		{name: "last weekday", start: "2026-01-07 10:00:00", apply: func(m time.Time) time.Time { return LastWeekday(m, time.Wednesday) }, expected: "2025-12-31 00:00:00 CET"},
		{name: "iso week negative", start: "2026-01-07 10:00:00", apply: func(m time.Time) time.Time { return SetISODate(m, 2026, -1, 1) }, expected: "2025-12-15 10:00:00 CET"},
		{name: "iso weekday zero", start: "2026-01-07 10:00:00", apply: func(m time.Time) time.Time { return SetISODate(m, 2026, 1, 0) }, expected: "2025-12-28 10:00:00 CET"},
		{name: "iso week overflow", start: "2026-01-07 10:00:00", apply: func(m time.Time) time.Time { return SetISODate(m, 2026, 53, 7) }, expected: "2027-01-03 10:00:00 CET"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.apply(at(t, tt.start, tt.startDST)).Format(layout); got != tt.expected {
				t.Errorf("got %s, want %s", got, tt.expected)
			}
		})
	}
}

func TestDaysInMonth(t *testing.T) {
	t.Parallel()

	if got := DaysInMonth(time.Date(2024, time.February, 10, 0, 0, 0, 0, time.UTC)); got != 29 {
		t.Errorf("DaysInMonth = %d", got)
	}
}
