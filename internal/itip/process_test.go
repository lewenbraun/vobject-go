package itip

import (
	"strings"
	"testing"
)

func TestProcessReplyUpdatesAttendee(t *testing.T) {
	reply := calendar(t, `BEGIN:VCALENDAR
VERSION:2.0
METHOD:REPLY
BEGIN:VEVENT
SEQUENCE:2
UID:foobar
ATTENDEE;PARTSTAT=ACCEPTED:mailto:foo@example.org
ORGANIZER:mailto:bar@example.org
END:VEVENT
END:VCALENDAR
`)
	existing := calendar(t, `BEGIN:VCALENDAR
VERSION:2.0
BEGIN:VEVENT
SEQUENCE:2
UID:foobar
DTSTART:20140811T220000Z
ATTENDEE;RSVP=TRUE:mailto:foo@example.org
ORGANIZER:mailto:bar@example.org
END:VEVENT
END:VCALENDAR
`)
	message, err := MessageFromCalendar(reply)
	if err != nil {
		t.Fatal(err)
	}

	result, err := ProcessMessage(message, existing)
	if err != nil {
		t.Fatal(err)
	}

	got := serialized(result)
	if !strings.Contains(got, "ATTENDEE;PARTSTAT=ACCEPTED;SCHEDULE-STATUS=2.0:mailto:foo@example.org") {
		t.Errorf("attendee status not updated:\n%s", got)
	}
}

func TestProcessCancelMarksExistingEvents(t *testing.T) {
	cancel := calendar(t, `BEGIN:VCALENDAR
VERSION:2.0
METHOD:CANCEL
BEGIN:VEVENT
SEQUENCE:3
UID:foobar
END:VEVENT
END:VCALENDAR
`)
	existing := calendar(t, `BEGIN:VCALENDAR
VERSION:2.0
BEGIN:VEVENT
SEQUENCE:1
UID:foobar
STATUS:CONFIRMED
END:VEVENT
END:VCALENDAR
`)
	message, err := MessageFromCalendar(cancel)
	if err != nil {
		t.Fatal(err)
	}

	result, err := ProcessMessage(message, existing)
	if err != nil {
		t.Fatal(err)
	}

	want := "BEGIN:VCALENDAR\nVERSION:2.0\nBEGIN:VEVENT\nUID:foobar\nSTATUS:CANCELLED\nSEQUENCE:3\nEND:VEVENT\nEND:VCALENDAR\n"
	if got := serialized(result); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestProcessIgnoresUnknownMethods(t *testing.T) {
	publish := calendar(t, "BEGIN:VCALENDAR\nMETHOD:PUBLISH\nBEGIN:VEVENT\nUID:x\nEND:VEVENT\nEND:VCALENDAR\n")
	message, err := MessageFromCalendar(publish)
	if err != nil {
		t.Fatal(err)
	}

	if result, err := ProcessMessage(message, nil); err != nil || result != nil {
		t.Fatalf("got %v, %v; want nothing", result, err)
	}
}
