package jcal

import (
	"strings"
	"testing"

	"github.com/lewenbraun/vobject/internal/parser/mimedir"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const sampleCalendar = `BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Sabre//Sabre VObject 5.0.0//EN
BEGIN:VEVENT
UID:abc
DTSTART;TZID=Europe/Berlin:20260101T100000
DTEND;VALUE=DATE:20260102
GEO:1.5;2
RRULE:FREQ=DAILY;COUNT=3;UNTIL=20260110T000000Z;BYDAY=MO,TU
REQUEST-STATUS:2.0;Success
FREEBUSY:20260101T000000Z/PT1H
SEQUENCE:3
DEFAULT-ALARM:TRUE
CATEGORIES:a,b
ATTENDEE;CN=One;ROLE=CHAIR:mailto:one@example.org
END:VEVENT
END:VCALENDAR
`

const sampleCard = `BEGIN:VCARD
VERSION:4.0
N:Doe;Jon;;;
FN:Jon Doe
ITEM1.TEL;TYPE=home,voice;PREF=1:123
BDAY:--1231
TZ;VALUE=UTC-OFFSET:+0100
EMAIL;X-INTERN:foo@example.org
END:VCARD
`

func parse(t *testing.T, text string) *vobject.Document {
	t.Helper()

	document, err := mimedir.New(strings.NewReader(text), 0).Parse()
	if err != nil {
		t.Fatal(err)
	}

	return document
}

func jsonOf(t *testing.T, document *vobject.Document) string {
	t.Helper()

	tree, err := Tree(document)
	if err != nil {
		t.Fatal(err)
	}

	return encode(t, tree, false)
}

func TestTreeMatchesJCalReference(t *testing.T) {
	want := `["vcalendar",[["version",{},"text","2.0"],["prodid",{},"text","-\/\/Sabre\/\/Sabre VObject 5.0.0\/\/EN"]],` +
		`[["vevent",[["uid",{},"text","abc"],["dtstart",{"tzid":"Europe\/Berlin"},"date-time","2026-01-01T10:00:00"],` +
		`["dtend",{},"date","2026-01-02"],["geo",{},"float",[1.5,2]],` +
		`["rrule",{},"recur",{"freq":"DAILY","count":3,"until":"2026-01-10T00:00:00Z","byday":["MO","TU"]}],` +
		`["request-status",{},"text",["2.0","Success"]],["freebusy",{},"period",["2026-01-01T00:00:00Z","PT1H"]],` +
		`["sequence",{},"integer",3],["default-alarm",{},"boolean",true],["categories",{},"text","a","b"],` +
		`["attendee",{"cn":"One","role":"CHAIR"},"cal-address","mailto:one@example.org"]],[]]]]`
	if got := jsonOf(t, parse(t, sampleCalendar)); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestTreeMatchesJCardReference(t *testing.T) {
	want := `["vcard",[["version",{},"text","4.0"],["n",{},"text",["Doe","Jon","","",""]],["fn",{},"text","Jon Doe"],` +
		`["tel",{"type":["home","voice"],"pref":"1","group":"ITEM1"},"text","123"],["bday",{},"date-and-or-time","--12-31"],` +
		`["tz",{},"utc-offset","+01:00"],["email",{"x-intern":null},"text","foo@example.org"]]]`
	if got := jsonOf(t, parse(t, sampleCard)); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestDocumentRoundTripsThroughJSON(t *testing.T) {
	for _, text := range []string{sampleCalendar, sampleCard} {
		original := parse(t, text)
		tree, err := ParseTreeText(jsonOf(t, original))
		if err != nil {
			t.Fatal(err)
		}

		restored, err := Document(tree)
		if err != nil {
			t.Fatal(err)
		}

		want := strings.ReplaceAll(original.Serialize(), "--1231", "--12-31")
		if got := restored.Serialize(); got != want {
			t.Errorf("round trip changed the document:\n%s\nwant\n%s", got, want)
		}
	}
}

func TestDocumentRejectsUnknownRoot(t *testing.T) {
	tree, err := ParseTreeText(`["vjournal",[],[]]`)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := Document(tree); err == nil || err.Error() != unsupportedRootMsg {
		t.Fatalf("got %v, want %q", err, unsupportedRootMsg)
	}
}
