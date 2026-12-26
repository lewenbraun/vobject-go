package schema

import (
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/value"
	"github.com/lewenbraun/vobject/internal/value/ical"
	"github.com/lewenbraun/vobject/internal/vobject"
)

var Calendar = &Registry{
	family: vobject.FamilyCalendar,
	components: map[string]bool{
		names.VCalendar: true, names.VAlarm: true, names.VEvent: true, names.VFreeBusy: true, names.VAvailability: true,
		names.Available: true, names.VJournal: true, names.VTimeZone: true, names.VTodo: true,
	},
	valueCodecs: map[string]vobject.Codec{
		"BINARY":      value.Binary{},
		"BOOLEAN":     value.BooleanCodec{},
		"CAL-ADDRESS": ical.CalAddress{},
		"DATE":        ical.NewDate(),
		"DATE-TIME":   ical.NewDateTime(),
		"DURATION":    ical.NewDuration(),
		"FLOAT":       value.Float{},
		"INTEGER":     value.IntegerCodec{},
		"PERIOD":      ical.NewPeriod(),
		"RECUR":       ical.Recur{},
		"TEXT":        value.Text{},
		"TIME":        value.Time{},
		"UNKNOWN":     value.Unknown{},
		"URI":         value.URI{},
		"UTC-OFFSET":  value.UTCOffset{},
	},
	propertyCodecs: calendarPropertyCodecs(),
	fallback:       value.Unknown{},
}

func calendarPropertyCodecs() map[string]vobject.Codec {
	codecs := map[string]vobject.Codec{}
	assign(codecs, value.FlatText{},
		names.CalScale, names.Method, names.ProdID, names.Version, names.Class, names.Comment, names.Description,
		names.Location, names.Status, names.Summary, names.Transp, names.TZID, names.TZName, names.Contact,
		names.RelatedTo, names.UID, names.Action)
	assign(codecs, value.Text{},
		names.Categories, names.Resources, names.RequestStatus, names.AlarmAgent, names.Proximity, names.BusyType)
	assign(codecs, value.URI{}, names.Attach, names.TZURL, names.URL)
	assign(codecs, value.Float{}, names.Geo)
	assign(codecs, value.IntegerCodec{}, names.PercentComplete, names.Priority, names.Repeat, names.Sequence)
	assign(codecs, ical.NewDateTime(),
		names.Completed, names.DTEnd, names.Due, names.DTStart, names.RecurrenceID, names.ExDate, names.RDate,
		names.Created, names.DTStamp, names.LastModified, names.Acknowledged)
	assign(codecs, ical.NewDuration(), names.Duration, names.Trigger)
	assign(codecs, ical.NewPeriod(), names.FreeBusy)
	assign(codecs, value.UTCOffset{}, names.TZOffsetFrom, names.TZOffsetTo)
	assign(codecs, ical.CalAddress{}, names.Attendee, names.Organizer)
	assign(codecs, ical.Recur{}, names.RRule, names.ExRule)
	assign(codecs, value.BooleanCodec{}, names.DefaultAlarm)

	return codecs
}

func assign(codecs map[string]vobject.Codec, codec vobject.Codec, names ...string) {
	for _, name := range names {
		codecs[name] = codec
	}
}
