package datetime

import (
	"testing"
	"time"
)

func TestParseDateTime(t *testing.T) {
	t.Parallel()

	berlin, _ := time.LoadLocation("Europe/Berlin")
	tests := []struct {
		name     string
		input    string
		location *time.Location
		expected string
		fails    bool
	}{
		{name: "utc marker wins", input: "20260110T100000Z", location: berlin, expected: "2026-01-10T10:00:00Z"},
		{name: "location applied", input: "20260110T100000", location: berlin, expected: "2026-01-10T10:00:00+01:00"},
		{name: "nil location is utc", input: "20260110T100000", expected: "2026-01-10T10:00:00Z"},
		{name: "february overflow rolls", input: "20260230T100000", expected: "2026-03-02T10:00:00Z"},
		{name: "month zero rolls back", input: "20260010T100000", expected: "2025-12-10T10:00:00Z"},
		{name: "hour 24 rolls", input: "20260131T240000", expected: "2026-02-01T00:00:00Z"},
		{name: "month 13 fails", input: "20261301T100000", fails: true},
		{name: "day 32 fails", input: "20260132T100000", fails: true},
		{name: "hour 25 fails", input: "20260101T250000", fails: true},
		{name: "extended format fails", input: "2026-01-01T10:00:00", fails: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ParseDateTime(tt.input, tt.location)
			if (err != nil) != tt.fails {
				t.Fatalf("error = %v, fails = %v", err, tt.fails)
			}

			if !tt.fails && got.Format(time.RFC3339) != tt.expected {
				t.Errorf("ParseDateTime(%q) = %s, want %s", tt.input, got.Format(time.RFC3339), tt.expected)
			}
		})
	}
}

func TestParseDateErrorMessage(t *testing.T) {
	t.Parallel()

	_, err := ParseDate("2026-01-01", nil)
	if err == nil || err.Error() != "The supplied iCalendar date value is incorrect: 2026-01-01" {
		t.Errorf("error = %v", err)
	}
}

func TestParseDuration(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected Interval
		fails    bool
	}{
		{name: "weeks and days", input: "P1W2D", expected: Interval{Days: 9}},
		{name: "time only", input: "PT1H30M15S", expected: Interval{Hours: 1, Minutes: 30, Seconds: 15}},
		{name: "negative", input: "-PT15M", expected: Interval{Minutes: 15, Invert: true}},
		{name: "plus sign", input: "+P1D", expected: Interval{Days: 1}},
		{name: "empty", input: "P", expected: Interval{}},
		{name: "garbage", input: "1D", fails: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ParseDuration(tt.input)
			if (err != nil) != tt.fails {
				t.Fatalf("error = %v, fails = %v", err, tt.fails)
			}

			if !tt.fails && *got != tt.expected {
				t.Errorf("ParseDuration(%q) = %+v, want %+v", tt.input, *got, tt.expected)
			}
		})
	}
}

func TestIntervalAddToKeepsWallClockForDays(t *testing.T) {
	t.Parallel()

	berlin, _ := time.LoadLocation("Europe/Berlin")
	start := time.Date(2026, time.March, 28, 10, 0, 0, 0, berlin)
	day := Interval{Days: 1}
	if got := day.AddTo(start).Format(time.RFC3339); got != "2026-03-29T10:00:00+02:00" {
		t.Errorf("one day = %s", got)
	}

	day24 := Interval{Hours: 24}
	if got := day24.AddTo(start).Format(time.RFC3339); got != "2026-03-29T11:00:00+02:00" {
		t.Errorf("24 hours = %s", got)
	}
}

func TestParseDurationAsString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "mixed", input: "P1W2DT3H", expected: "+1 weeks 2 days 3 hours"},
		{name: "negative", input: "-PT5M", expected: "-5 minutes"},
		{name: "zero", input: "PT0S", expected: "+0 seconds"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ParseDurationAsString(tt.input)
			if err != nil || got != tt.expected {
				t.Errorf("ParseDurationAsString(%q) = %q, %v; want %q", tt.input, got, err, tt.expected)
			}
		})
	}
}

func TestParseCardDateTime(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected CardParts
		fails    bool
	}{
		{name: "full", input: "19850407T120000Z", expected: CardParts{Year: "1985", Month: "04", Date: "07", Hour: "12", Minute: "00", Second: "00", Timezone: "Z"}},
		{name: "month day only", input: "--0407", expected: CardParts{Month: "04", Date: "07"}},
		{name: "day only", input: "---07", expected: CardParts{Date: "07"}},
		{name: "extended date", input: "1985-04-07", expected: CardParts{Year: "1985", Month: "04", Date: "07"}},
		{name: "time with offset", input: "T1030+0100", expected: CardParts{Hour: "10", Minute: "30", Timezone: "+0100"}},
		{name: "missing hour", input: "T-30", expected: CardParts{Minute: "30"}},
		{name: "garbage", input: "abc", fails: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ParseCardDateTime(tt.input)
			if (err != nil) != tt.fails {
				t.Fatalf("error = %v, fails = %v", err, tt.fails)
			}

			if !tt.fails && got != tt.expected {
				t.Errorf("ParseCardDateTime(%q) = %+v, want %+v", tt.input, got, tt.expected)
			}
		})
	}
}

func TestParseCardDateAndOrTime(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected CardParts
		fails    bool
	}{
		{name: "date", input: "19850407", expected: CardParts{Year: "1985", Month: "04", Date: "07"}},
		{name: "year month", input: "1985-04", expected: CardParts{Year: "1985", Month: "04"}},
		{name: "date time", input: "--0407T1030Z", expected: CardParts{Month: "04", Date: "07", Hour: "10", Minute: "30", Timezone: "Z"}},
		{name: "time", input: "-3015", expected: CardParts{Minute: "30", Second: "15"}},
		{name: "garbage", input: "T", fails: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ParseCardDateAndOrTime(tt.input)
			if (err != nil) != tt.fails {
				t.Fatalf("error = %v, fails = %v", err, tt.fails)
			}

			if !tt.fails && got != tt.expected {
				t.Errorf("ParseCardDateAndOrTime(%q) = %+v, want %+v", tt.input, got, tt.expected)
			}
		})
	}
}
