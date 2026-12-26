package freebusy

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/lewenbraun/vobject/internal/parser/mimedir"
	"github.com/lewenbraun/vobject/internal/vobject"
)

var stampLine = regexp.MustCompile(`DTSTAMP:[^\n]*\n`)

func calendar(t *testing.T, text string) *vobject.Document {
	t.Helper()

	document, err := mimedir.New(strings.NewReader(text), 0).Parse()
	if err != nil {
		t.Fatal(err)
	}

	return document
}

func report(t *testing.T, objects string, zone *time.Location, availability string) string {
	t.Helper()

	start := time.Date(2011, time.January, 1, 11, 0, 0, 0, time.UTC)
	end := time.Date(2011, time.January, 3, 11, 0, 0, 0, time.UTC)
	generator := New(start, end, []*vobject.Document{calendar(t, objects)}, zone)
	if availability != "" {
		generator.SetAvailability(calendar(t, availability))
	}

	result, err := generator.Result()
	if err != nil {
		t.Fatal(err)
	}

	serialized := strings.ReplaceAll(result.Serialize(), "\r\n", "\n")

	return stampLine.ReplaceAllString(serialized, "")
}

func expectedReport(lines ...string) string {
	return "BEGIN:VCALENDAR\nVERSION:2.0\nPRODID:-//Sabre//Sabre VObject 5.0.0//EN\nCALSCALE:GREGORIAN\nBEGIN:VFREEBUSY\n" +
		"DTSTART:20110101T110000Z\nDTEND:20110103T110000Z\n" + strings.Join(lines, "\n") + "\nEND:VFREEBUSY\nEND:VCALENDAR\n"
}

func TestSimpleEventIsBusy(t *testing.T) {
	objects := "BEGIN:VCALENDAR\nBEGIN:VEVENT\nUID:foobar\nDTSTART:20110101T120000Z\nDTEND:20110101T130000Z\nEND:VEVENT\nEND:VCALENDAR\n"
	want := expectedReport("FREEBUSY:20110101T120000Z/20110101T130000Z")
	if got := report(t, objects, nil, ""); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestTentativeAndTransparentEvents(t *testing.T) {
	objects := "BEGIN:VCALENDAR\nBEGIN:VEVENT\nUID:a\nSTATUS:TENTATIVE\nDTSTART:20110101T120000Z\nDTEND:20110101T130000Z\nEND:VEVENT\n" +
		"BEGIN:VEVENT\nUID:b\nTRANSP:TRANSPARENT\nDTSTART:20110101T140000Z\nDTEND:20110101T150000Z\nEND:VEVENT\nEND:VCALENDAR\n"
	want := expectedReport("FREEBUSY;FBTYPE=BUSY-TENTATIVE:20110101T120000Z/20110101T130000Z")
	if got := report(t, objects, nil, ""); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestFloatingTimeUsesReferenceZone(t *testing.T) {
	objects := "BEGIN:VCALENDAR\nBEGIN:VEVENT\nUID:foobar\nDTSTART:20110101T120000\nDTEND:20110101T130000\nEND:VEVENT\nEND:VCALENDAR\n"
	toronto, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatal(err)
	}

	want := expectedReport("FREEBUSY:20110101T170000Z/20110101T180000Z")
	if got := report(t, objects, toronto, ""); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestAvailabilityMarksOutsideHoursUnavailable(t *testing.T) {
	objects := "BEGIN:VCALENDAR\nBEGIN:VEVENT\nUID:lalala\nDTSTART:20110101T120000Z\nDTEND:20110101T130000Z\nEND:VEVENT\nEND:VCALENDAR\n"
	availability := "BEGIN:VCALENDAR\nBEGIN:VAVAILABILITY\nDTSTART:20110101T000000Z\nDTEND:20120101T000000Z\n" +
		"BEGIN:AVAILABLE\nDTSTART:20110101T000000Z\nDTEND:20110101T010000Z\nEND:AVAILABLE\nEND:VAVAILABILITY\nEND:VCALENDAR\n"
	want := expectedReport(
		"FREEBUSY;FBTYPE=BUSY-UNAVAILABLE:20110101T110000Z/20110101T120000Z",
		"FREEBUSY:20110101T120000Z/20110101T130000Z",
		"FREEBUSY;FBTYPE=BUSY-UNAVAILABLE:20110101T130000Z/20110103T110000Z",
	)
	if got := report(t, objects, nil, availability); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
