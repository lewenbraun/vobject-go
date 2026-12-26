package itip

import (
	"regexp"
	"strings"
	"testing"

	"github.com/lewenbraun/vobject/internal/parser/mimedir"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	organizerUser = "mailto:strunk@example.org"
	attendeeUser  = "mailto:white@example.org"
)

var stampPattern = regexp.MustCompile(`DTSTAMP:[0-9]{8}T[0-9]{6}Z`)

func calendar(t *testing.T, text string) *vobject.Document {
	t.Helper()

	document, err := mimedir.New(strings.NewReader(text), 0).Parse()
	if err != nil {
		t.Fatal(err)
	}

	return document
}

func serialized(document *vobject.Document) string {
	return stampPattern.ReplaceAllString(strings.ReplaceAll(document.Serialize(), "\r\n", "\n"), "DTSTAMP:**ANY**")
}

func TestOrganizerInviteProducesRequest(t *testing.T) {
	invite := calendar(t, `BEGIN:VCALENDAR
VERSION:2.0
BEGIN:VEVENT
UID:foobar
DTSTART:20140811T220000Z
DTEND:20140811T230000Z
ORGANIZER;CN=Strunk:mailto:strunk@example.org
ATTENDEE;CN=White:mailto:white@example.org
END:VEVENT
END:VCALENDAR
`)
	messages, err := ParseEvent(invite, organizerUser, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(messages) != 1 {
		t.Fatalf("got %d messages, want 1", len(messages))
	}

	message := messages[0]
	if *message.Method != MethodRequest || message.Sender != organizerUser || message.Recipient != attendeeUser {
		t.Errorf("unexpected envelope: %+v", message)
	}

	if *message.SenderName != "Strunk" || *message.RecipientName != "White" || !message.SignificantChange {
		t.Errorf("unexpected names or change flag: %+v", message)
	}

	want := `BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Sabre//Sabre VObject 5.0.0//EN
CALSCALE:GREGORIAN
METHOD:REQUEST
BEGIN:VEVENT
UID:foobar
DTSTART:20140811T220000Z
DTEND:20140811T230000Z
ORGANIZER;CN=Strunk:mailto:strunk@example.org
ATTENDEE;CN=White;PARTSTAT=NEEDS-ACTION:mailto:white@example.org
DTSTAMP:**ANY**
END:VEVENT
END:VCALENDAR
`
	if got := serialized(message.Document); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestAttendeeAcceptProducesReply(t *testing.T) {
	old := calendar(t, `BEGIN:VCALENDAR
VERSION:2.0
BEGIN:VEVENT
UID:foobar
SEQUENCE:1
DTSTART:20140811T220000Z
ORGANIZER;CN=Strunk:mailto:strunk@example.org
ATTENDEE;CN=White:mailto:white@example.org
END:VEVENT
END:VCALENDAR
`)
	updated := calendar(t, `BEGIN:VCALENDAR
VERSION:2.0
BEGIN:VEVENT
UID:foobar
SEQUENCE:1
SUMMARY:Lunch
DTSTART:20140811T220000Z
ORGANIZER;CN=Strunk:mailto:strunk@example.org
ATTENDEE;CN=White;PARTSTAT=ACCEPTED:mailto:white@example.org
END:VEVENT
END:VCALENDAR
`)
	messages, err := ParseEvent(updated, attendeeUser, old)
	if err != nil {
		t.Fatal(err)
	}

	if len(messages) != 1 || *messages[0].Method != MethodReply || *messages[0].Sequence != 1 {
		t.Fatalf("unexpected messages: %+v", messages)
	}

	want := `BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Sabre//Sabre VObject 5.0.0//EN
CALSCALE:GREGORIAN
METHOD:REPLY
BEGIN:VEVENT
UID:foobar
DTSTAMP:**ANY**
SEQUENCE:1
DTSTART:20140811T220000Z
SUMMARY:Lunch
ORGANIZER;CN=Strunk:mailto:strunk@example.org
ATTENDEE;PARTSTAT=ACCEPTED;CN=White:mailto:white@example.org
END:VEVENT
END:VCALENDAR
`
	if got := serialized(messages[0].Document); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestOrganizerDeleteProducesCancel(t *testing.T) {
	old := calendar(t, `BEGIN:VCALENDAR
VERSION:2.0
BEGIN:VEVENT
UID:foobar
SEQUENCE:02
DTSTART:20140811T220000Z
ORGANIZER:mailto:strunk@example.org
ATTENDEE:mailto:white@example.org
END:VEVENT
END:VCALENDAR
`)
	messages, err := ParseEvent(nil, organizerUser, old)
	if err != nil {
		t.Fatal(err)
	}

	if len(messages) != 1 || *messages[0].Method != MethodCancel || *messages[0].Sequence != 3 {
		t.Fatalf("unexpected messages: %+v", messages)
	}

	if messages[0].SenderName != nil || messages[0].RecipientName != nil {
		t.Errorf("names should stay unknown: %+v", messages[0])
	}

	if got := serialized(messages[0].Document); !strings.Contains(got, "ATTENDEE;CN=:mailto:white@example.org") {
		t.Errorf("cancel message keeps an empty CN like the reference:\n%s", got)
	}
}

func TestParseEventRejectsMixedUIDs(t *testing.T) {
	mixed := calendar(t, `BEGIN:VCALENDAR
BEGIN:VEVENT
UID:a
DTSTART:20140811T220000Z
ORGANIZER:mailto:strunk@example.org
ATTENDEE:mailto:white@example.org
END:VEVENT
BEGIN:VEVENT
UID:b
DTSTART:20140811T220000Z
END:VEVENT
END:VCALENDAR
`)
	if _, err := ParseEvent(mixed, organizerUser, nil); err == nil || err.Error() != sameUIDRequired {
		t.Fatalf("got %v, want %q", err, sameUIDRequired)
	}
}
