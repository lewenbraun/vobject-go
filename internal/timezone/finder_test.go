package timezone_test

import (
	"strings"
	"testing"

	"github.com/lewenbraun/vobject/internal/parser/mimedir"
	"github.com/lewenbraun/vobject/internal/timezone"
	"github.com/lewenbraun/vobject/internal/vobject"
)

func TestFindWithoutCalendar(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		tzid     string
		expected string
	}{
		{name: "canonical identifier", tzid: "Europe/Moscow", expected: "Europe/Moscow"},
		{name: "compatibility identifier", tzid: "US/Eastern", expected: "US/Eastern"},
		{name: "windows name", tzid: "Eastern Standard Time", expected: "America/New_York"},
		{name: "lotus name", tzid: "Hawaiian", expected: "Pacific/Honolulu"},
		{name: "microsoft prefixed", tzid: "(UTC+01:00) W. Europe Standard Time", expected: "Europe/Berlin"},
		{name: "gmt offset", tzid: "GMT+0530", expected: "+05:30"},
		{name: "empty falls back to utc", tzid: "", expected: "UTC"},
		{name: "unknown falls back to utc", tzid: "Mars/Olympus", expected: "UTC"},
		{name: "parenthesis not an identifier", tzid: "(GMT+01.00) Nowhere", expected: "UTC"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := timezone.Find(tt.tzid, nil).String(); got != tt.expected {
				t.Errorf("Find(%q) = %s, want %s", tt.tzid, got, tt.expected)
			}
		})
	}
}

func parseCalendar(t *testing.T, text string) *vobject.Document {
	t.Helper()

	document, err := mimedir.New(strings.NewReader(text), 0).Parse()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	return document
}

func TestFindFromCalendarDefinitions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		tzid     string
		calendar string
		expected string
	}{
		{
			name:     "microsoft id",
			tzid:     "foo",
			calendar: "BEGIN:VCALENDAR\nBEGIN:VTIMEZONE\nTZID:foo\nX-MICROSOFT-CDO-TZID:2\nEND:VTIMEZONE\nEND:VCALENDAR",
			expected: "Europe/Lisbon",
		},
		{
			name:     "microsoft id two with sarajevo",
			tzid:     "(GMT+01.00) Sarajevo/Warsaw/Zagreb",
			calendar: "BEGIN:VCALENDAR\nBEGIN:VTIMEZONE\nTZID:(GMT+01.00) Sarajevo/Warsaw/Zagreb\nX-MICROSOFT-CDO-TZID:2\nEND:VTIMEZONE\nEND:VCALENDAR",
			expected: "Europe/Sarajevo",
		},
		{
			name:     "unknown microsoft id",
			tzid:     "foo",
			calendar: "BEGIN:VCALENDAR\nBEGIN:VTIMEZONE\nTZID:foo\nX-MICROSOFT-CDO-TZID:2000\nEND:VTIMEZONE\nEND:VCALENDAR",
			expected: "UTC",
		},
		{
			name:     "lic location",
			tzid:     "Custom",
			calendar: "BEGIN:VCALENDAR\nBEGIN:VTIMEZONE\nTZID:Custom\nX-LIC-LOCATION:SystemV/EST5EDT\nEND:VTIMEZONE\nEND:VCALENDAR",
			expected: "America/New_York",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			document := parseCalendar(t, tt.calendar)
			if got := timezone.Find(tt.tzid, &document.Component).String(); got != tt.expected {
				t.Errorf("Find(%q) = %s, want %s", tt.tzid, got, tt.expected)
			}
		})
	}
}
