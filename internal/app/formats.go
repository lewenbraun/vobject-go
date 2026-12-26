package app

const (
	formatJCard       = "jcard"
	formatJCal        = "jcal"
	formatVCard21     = "vcard21"
	formatVCard30     = "vcard30"
	formatVCard40     = "vcard40"
	formatICalendar20 = "icalendar20"
	formatICalendar   = "icalendar"
	formatVCard       = "vcard"
)

var knownOutputFormats = map[string]bool{
	formatJCard:       true,
	formatJCal:        true,
	formatVCard21:     true,
	formatVCard30:     true,
	formatVCard40:     true,
	formatICalendar20: true,
	formatJSON:        true,
	formatMimeDir:     true,
	formatICalendar:   true,
	formatVCard:       true,
}

var knownInputFormats = map[string]string{
	formatJCard:       formatJSON,
	formatJCal:        formatJSON,
	formatJSON:        formatJSON,
	formatMimeDir:     formatMimeDir,
	formatICalendar:   formatMimeDir,
	formatVCard:       formatMimeDir,
	formatVCard21:     formatMimeDir,
	formatVCard30:     formatMimeDir,
	formatVCard40:     formatMimeDir,
	formatICalendar20: formatMimeDir,
}
