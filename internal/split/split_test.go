package split

import (
	"strings"
	"testing"

	"github.com/lewenbraun/vobject/internal/names"
)

const sampleCalendar = `BEGIN:VCALENDAR
BEGIN:VTIMEZONE
TZID:Europe/Berlin
END:VTIMEZONE
BEGIN:VTIMEZONE
TZID:Europe/Berlin
X-NOTE:second
END:VTIMEZONE
BEGIN:VEVENT
UID:a
END:VEVENT
BEGIN:VEVENT
UID:b
END:VEVENT
BEGIN:VEVENT
UID:a
RECURRENCE-ID:20200101
END:VEVENT
BEGIN:VEVENT
SUMMARY:no uid
END:VEVENT
END:VCALENDAR
`

func TestCalendarsGroupByUIDAndDedupeTimezones(t *testing.T) {
	documents, err := Calendars(strings.NewReader(sampleCalendar), 0)
	if err != nil {
		t.Fatal(err)
	}

	if len(documents) != 3 {
		t.Fatalf("got %d documents, want 3", len(documents))
	}

	first := strings.ReplaceAll(documents[0].Serialize(), "\r\n", "\n")
	want := `BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Sabre//Sabre VObject 5.0.0//EN
CALSCALE:GREGORIAN
BEGIN:VTIMEZONE
TZID:Europe/Berlin
X-NOTE:second
END:VTIMEZONE
BEGIN:VEVENT
UID:a
END:VEVENT
BEGIN:VEVENT
UID:a
RECURRENCE-ID:20200101
END:VEVENT
END:VCALENDAR
`
	if first != want {
		t.Errorf("got\n%s\nwant\n%s", first, want)
	}

	generated := documents[2].Components()[0].FirstProperty(names.UID).String()
	if !strings.HasSuffix(generated, importedUIDSuffix) || len(generated) != 40+len(importedUIDSuffix) {
		t.Errorf("generated uid %q does not look like a sha1 import id", generated)
	}
}

func TestCardsRejectCalendars(t *testing.T) {
	_, err := Cards(strings.NewReader("BEGIN:VCALENDAR\nEND:VCALENDAR\n"), 0)
	if err == nil || err.Error() != notCardMessage {
		t.Fatalf("got %v, want %q", err, notCardMessage)
	}
}

func TestCardsStopAtTruncatedInput(t *testing.T) {
	cards, err := Cards(strings.NewReader("BEGIN:VCARD\nVERSION:4.0\nEND:VCARD\nBEGIN:VCARD\nBEGIN:X\nFN:a\n"), 0)
	if err != nil {
		t.Fatal(err)
	}

	if len(cards) != 1 {
		t.Fatalf("got %d cards, want 1", len(cards))
	}
}
