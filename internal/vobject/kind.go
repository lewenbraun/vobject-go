package vobject

import "github.com/lewenbraun/vobject/internal/coerce"

type Kind string

const (
	KindUnknown     Kind = "unknown"
	KindVCalendar10 Kind = "vcalendar 1.0"
	KindICalendar20 Kind = "icalendar 2.0"
	KindVCard21     Kind = "vcard 2.1"
	KindVCard30     Kind = "vcard 3.0"
	KindVCard40     Kind = "vcard 4.0"
)

type Family string

const (
	FamilyCalendar Family = "VCALENDAR"
	FamilyCard     Family = "VCARD"
)

func cardKindForVersion(version string) Kind {
	if !coerce.IsNumeric(version) {
		return KindUnknown
	}

	switch coerce.ParseFloat(version) {
	case 2.1:
		return KindVCard21
	case 3.0:
		return KindVCard30
	case 4.0:
		return KindVCard40
	}

	return KindUnknown
}
