package validate

import (
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/vobject"
)

func rulesFor(target *vobject.Component) []rule {
	switch target.Name() {
	case names.VCalendar:
		return calendarRules
	case names.VCard:
		return cardRules
	case names.VEvent:
		return eventRules(target)
	case names.VTodo:
		return todoRules
	case names.VJournal:
		return journalRules
	case names.VAlarm:
		return alarmRules
	case names.VFreeBusy:
		return freeBusyRules
	case names.VAvailability:
		return availabilityRules
	case names.Available:
		return availableRules
	case names.VTimeZone:
		return timezoneRules
	}

	return []rule{}
}

var calendarRules = []rule{
	{names.ProdID, exactlyOnce},
	{names.Version, exactlyOnce},
	{names.CalScale, atMostOnce},
	{names.Method, atMostOnce},
}

func eventRules(target *vobject.Component) []rule {
	startCount := exactlyOnce
	if parent := target.Parent(); parent != nil && parent.Has(names.Method) {
		startCount = atMostOnce
	}

	rules := []rule{{names.UID, exactlyOnce}, {names.DTStamp, exactlyOnce}, {names.DTStart, startCount}}

	return append(rules, eventTailRules...)
}

var eventTailRules = []rule{
	{names.Class, atMostOnce},
	{names.Created, atMostOnce},
	{names.Description, atMostOnce},
	{names.Geo, atMostOnce},
	{names.LastModified, atMostOnce},
	{names.Location, atMostOnce},
	{names.Organizer, atMostOnce},
	{names.Priority, atMostOnce},
	{names.Sequence, atMostOnce},
	{names.Status, atMostOnce},
	{names.Summary, atMostOnce},
	{names.Transp, atMostOnce},
	{names.URL, atMostOnce},
	{names.RecurrenceID, atMostOnce},
	{names.RRule, atMostOnce},
	{names.DTEnd, atMostOnce},
	{names.Duration, atMostOnce},
	{names.Attach, anyNumber},
	{names.Attendee, anyNumber},
	{names.Categories, anyNumber},
	{names.Comment, anyNumber},
	{names.Contact, anyNumber},
	{names.ExDate, anyNumber},
	{names.RequestStatus, anyNumber},
	{names.RelatedTo, anyNumber},
	{names.Resources, anyNumber},
	{names.RDate, anyNumber},
}

var todoRules = []rule{
	{names.UID, exactlyOnce},
	{names.DTStamp, exactlyOnce},
	{names.Class, atMostOnce},
	{names.Completed, atMostOnce},
	{names.Created, atMostOnce},
	{names.Description, atMostOnce},
	{names.DTStart, atMostOnce},
	{names.Geo, atMostOnce},
	{names.LastModified, atMostOnce},
	{names.Location, atMostOnce},
	{names.Organizer, atMostOnce},
	{names.PercentComplete, atMostOnce},
	{names.Priority, atMostOnce},
	{names.RecurrenceID, atMostOnce},
	{names.Sequence, atMostOnce},
	{names.Status, atMostOnce},
	{names.Summary, atMostOnce},
	{names.URL, atMostOnce},
	{names.RRule, atMostOnce},
	{names.Due, atMostOnce},
	{names.Duration, atMostOnce},
	{names.Attach, anyNumber},
	{names.Attendee, anyNumber},
	{names.Categories, anyNumber},
	{names.Comment, anyNumber},
	{names.Contact, anyNumber},
	{names.ExDate, anyNumber},
	{names.RequestStatus, anyNumber},
	{names.RelatedTo, anyNumber},
	{names.Resources, anyNumber},
	{names.RDate, anyNumber},
}

var journalRules = []rule{
	{names.UID, exactlyOnce},
	{names.DTStamp, exactlyOnce},
	{names.Class, atMostOnce},
	{names.Created, atMostOnce},
	{names.DTStart, atMostOnce},
	{names.LastModified, atMostOnce},
	{names.Organizer, atMostOnce},
	{names.RecurrenceID, atMostOnce},
	{names.Sequence, atMostOnce},
	{names.Status, atMostOnce},
	{names.Summary, atMostOnce},
	{names.URL, atMostOnce},
	{names.RRule, atMostOnce},
	{names.Attach, anyNumber},
	{names.Attendee, anyNumber},
	{names.Categories, anyNumber},
	{names.Comment, anyNumber},
	{names.Contact, anyNumber},
	{names.Description, anyNumber},
	{names.ExDate, anyNumber},
	{names.RelatedTo, anyNumber},
	{names.RDate, anyNumber},
}

var alarmRules = []rule{
	{names.Action, exactlyOnce},
	{names.Trigger, exactlyOnce},
	{names.Duration, atMostOnce},
	{names.Repeat, atMostOnce},
	{names.Attach, atMostOnce},
}

var freeBusyRules = []rule{
	{names.UID, exactlyOnce},
	{names.DTStamp, exactlyOnce},
	{names.Contact, atMostOnce},
	{names.DTStart, atMostOnce},
	{names.DTEnd, atMostOnce},
	{names.Organizer, atMostOnce},
	{names.URL, atMostOnce},
	{names.Attendee, anyNumber},
	{names.Comment, anyNumber},
	{names.FreeBusy, anyNumber},
	{names.RequestStatus, anyNumber},
}

var availabilityRules = []rule{
	{names.UID, exactlyOnce},
	{names.DTStamp, exactlyOnce},
	{names.BusyType, atMostOnce},
	{names.Class, atMostOnce},
	{names.Created, atMostOnce},
	{names.Description, atMostOnce},
	{names.DTStart, atMostOnce},
	{names.LastModified, atMostOnce},
	{names.Organizer, atMostOnce},
	{names.Priority, atMostOnce},
	{names.Sequence, atMostOnce},
	{names.Summary, atMostOnce},
	{names.URL, atMostOnce},
	{names.DTEnd, atMostOnce},
	{names.Duration, atMostOnce},
	{names.Categories, anyNumber},
	{names.Comment, anyNumber},
	{names.Contact, anyNumber},
}

var availableRules = []rule{
	{names.UID, exactlyOnce},
	{names.DTStart, exactlyOnce},
	{names.DTStamp, exactlyOnce},
	{names.DTEnd, atMostOnce},
	{names.Duration, atMostOnce},
	{names.Created, atMostOnce},
	{names.Description, atMostOnce},
	{names.LastModified, atMostOnce},
	{names.RecurrenceID, atMostOnce},
	{names.RRule, atMostOnce},
	{names.Summary, atMostOnce},
	{names.Categories, anyNumber},
	{names.Comment, anyNumber},
	{names.Contact, anyNumber},
	{names.ExDate, anyNumber},
	{names.RDate, anyNumber},
	{names.Available, anyNumber},
}

var timezoneRules = []rule{
	{names.TZID, exactlyOnce},
	{names.LastModified, atMostOnce},
	{names.TZURL, atMostOnce},
	{names.Standard, anyNumber},
	{names.Daylight, anyNumber},
}

var cardRules = []rule{
	{names.Address, anyNumber},
	{names.Anniversary, atMostOnce},
	{names.Birthday, atMostOnce},
	{names.CalAddressURI, anyNumber},
	{names.CalendarURI, anyNumber},
	{names.Categories, anyNumber},
	{names.ClientPIDMap, anyNumber},
	{names.Email, anyNumber},
	{names.FreeBusyURL, anyNumber},
	{names.Impp, anyNumber},
	{names.Gender, atMostOnce},
	{names.Geo, anyNumber},
	{names.Key, anyNumber},
	{names.Kind, atMostOnce},
	{names.Language, anyNumber},
	{names.Logo, anyNumber},
	{names.Member, anyNumber},
	{names.Name, atMostOnce},
	{names.Nickname, anyNumber},
	{names.Note, anyNumber},
	{names.Organization, anyNumber},
	{names.Photo, anyNumber},
	{names.ProdID, atMostOnce},
	{names.Related, anyNumber},
	{names.Revision, atMostOnce},
	{names.Role, anyNumber},
	{names.Sound, anyNumber},
	{names.Source, anyNumber},
	{names.Telephone, anyNumber},
	{names.Title, anyNumber},
	{names.Timezone, anyNumber},
	{names.URL, anyNumber},
	{names.Version, exactlyOnce},
	{names.XML, anyNumber},
	{names.UID, atMostOnce},
}
