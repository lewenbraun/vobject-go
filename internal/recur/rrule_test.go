package recur

import (
	"slices"
	"testing"
	"time"

	"github.com/lewenbraun/vobject/internal/value/ical"
)

const testLayout = "2006-01-02 15:04:05"

func iterate(t *testing.T, ruleText, start, zone string, limit int) []string {
	t.Helper()

	location, err := time.LoadLocation(zone)
	if err != nil {
		t.Fatal(err)
	}

	startMoment, err := time.ParseInLocation(testLayout, start, location)
	if err != nil {
		t.Fatal(err)
	}

	parts, err := ical.ParseRule(ruleText)
	if err != nil {
		t.Fatal(err)
	}

	it, err := NewRuleIterator(parts, startMoment)
	if err != nil {
		t.Fatal(err)
	}

	collected := []string{}
	for it.Valid() && len(collected) < limit {
		collected = append(collected, it.Current().Format(testLayout))
		it.Next()
	}

	return collected
}

func TestRuleIteratorMatchesUpstreamExpectations(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		rule     string
		start    string
		zone     string
		expected []string
	}{
		{
			name: "hourly", rule: "FREQ=HOURLY;INTERVAL=3;COUNT=12", start: "2011-10-07 12:00:00", zone: "UTC",
			expected: []string{
				"2011-10-07 12:00:00", "2011-10-07 15:00:00", "2011-10-07 18:00:00", "2011-10-07 21:00:00",
				"2011-10-08 00:00:00", "2011-10-08 03:00:00", "2011-10-08 06:00:00", "2011-10-08 09:00:00",
				"2011-10-08 12:00:00", "2011-10-08 15:00:00", "2011-10-08 18:00:00", "2011-10-08 21:00:00",
			},
		},
		{
			name: "two hourly across dst gap", rule: "FREQ=HOURLY;INTERVAL=2;COUNT=5", start: "2023-03-26 00:15:00", zone: "Europe/Zurich",
			expected: []string{"2023-03-26 00:15:00", "2023-03-26 03:15:00", "2023-03-26 04:15:00", "2023-03-26 06:15:00", "2023-03-26 08:15:00"},
		},
		{
			name: "daily by hour", rule: "FREQ=DAILY;INTERVAL=2;BYHOUR=10,11,12,13,14,15", start: "2012-10-11 12:00:00", zone: "UTC",
			expected: []string{
				"2012-10-11 12:00:00", "2012-10-11 13:00:00", "2012-10-11 14:00:00", "2012-10-11 15:00:00",
				"2012-10-13 10:00:00", "2012-10-13 11:00:00", "2012-10-13 12:00:00", "2012-10-13 13:00:00",
				"2012-10-13 14:00:00", "2012-10-13 15:00:00", "2012-10-15 10:00:00", "2012-10-15 11:00:00",
			},
		},
		{
			name: "weekly by day by hour", rule: "FREQ=WEEKLY;INTERVAL=2;BYDAY=TU,WE,FR;WKST=MO;BYHOUR=8,9,10", start: "2011-10-07 08:00:00", zone: "UTC",
			expected: []string{
				"2011-10-07 08:00:00", "2011-10-07 09:00:00", "2011-10-07 10:00:00",
				"2011-10-18 08:00:00", "2011-10-18 09:00:00", "2011-10-18 10:00:00",
				"2011-10-19 08:00:00", "2011-10-19 09:00:00", "2011-10-19 10:00:00",
				"2011-10-21 08:00:00", "2011-10-21 09:00:00", "2011-10-21 10:00:00",
				"2011-11-01 08:00:00", "2011-11-01 09:00:00", "2011-11-01 10:00:00",
			},
		},
		{
			name: "monthly by day by setpos", rule: "FREQ=MONTHLY;COUNT=10;BYDAY=MO,TU,WE,TH,FR;BYSETPOS=1,-1", start: "2011-01-03 00:00:00", zone: "UTC",
			expected: []string{
				"2011-01-03 00:00:00", "2011-01-31 00:00:00", "2011-02-01 00:00:00", "2011-02-28 00:00:00",
				"2011-03-01 00:00:00", "2011-03-31 00:00:00", "2011-04-01 00:00:00", "2011-04-29 00:00:00",
				"2011-05-02 00:00:00", "2011-05-31 00:00:00",
			},
		},
		{
			name: "yearly by month by day", rule: "FREQ=YEARLY;COUNT=8;INTERVAL=5;BYMONTH=4,10;BYDAY=1MO,-1SU", start: "2011-04-04 00:00:00", zone: "UTC",
			expected: []string{
				"2011-04-04 00:00:00", "2011-04-24 00:00:00", "2011-10-03 00:00:00", "2011-10-30 00:00:00",
				"2016-04-04 00:00:00", "2016-04-24 00:00:00", "2016-10-03 00:00:00", "2016-10-30 00:00:00",
			},
		},
		{
			name: "monthly end of month rollover", rule: "FREQ=MONTHLY;INTERVAL=2;COUNT=4", start: "2011-01-31 00:00:00", zone: "UTC",
			expected: []string{"2011-01-31 00:00:00", "2011-03-31 00:00:00", "2011-05-31 00:00:00", "2011-07-31 00:00:00"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := iterate(t, tt.rule, tt.start, tt.zone, len(tt.expected)); !slices.Equal(got, tt.expected) {
				t.Errorf("got\n%v\nwant\n%v", got, tt.expected)
			}
		})
	}
}

func TestRuleParsingErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		rule     string
		expected string
	}{
		{name: "unknown frequency", rule: "FREQ=SMONTHLY", expected: "Unknown value for FREQ=SMONTHLY"},
		{name: "zero interval", rule: "FREQ=DAILY;INTERVAL=0", expected: "INTERVAL in RRULE must be a positive integer!"},
		{name: "bad byday", rule: "FREQ=WEEKLY;BYDAY=XX", expected: "Invalid part in BYDAY clause: XX"},
		{name: "bad bymonth", rule: "FREQ=YEARLY;BYMONTH=13", expected: "BYMONTH in RRULE must have value(s) between 1 and 12!"},
		{name: "unsupported part", rule: "FREQ=DAILY;RSCALE=GREGORIAN", expected: "Not supported: RSCALE"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			parts, err := ical.ParseRule(tt.rule)
			if err != nil {
				t.Fatal(err)
			}

			_, err = NewRuleIterator(parts, time.Date(2011, time.January, 1, 0, 0, 0, 0, time.UTC))
			if err == nil || err.Error() != tt.expected {
				t.Errorf("error = %v, want %q", err, tt.expected)
			}
		})
	}
}
