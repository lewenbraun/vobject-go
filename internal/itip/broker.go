package itip

import (
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/vobject"
)

func ParseEvent(calendar *vobject.Document, user string, oldCalendar *vobject.Document) ([]*Message, error) {
	oldInfo := emptyEventInfo()
	if oldCalendar != nil {
		if !oldCalendar.Has(names.VEvent) {
			return nil, nil
		}

		parsed, err := parseEventInfo(oldCalendar)
		if err != nil {
			return nil, err
		}

		oldInfo = parsed
	}

	info, base, err := currentEventInfo(calendar, user, oldCalendar, oldInfo)
	if err != nil || info == nil {
		return nil, err
	}

	if info.organizerIs(user) {
		return parseEventForOrganizer(base, info, oldInfo)
	}

	return parseEventForUserAttendee(base, info, oldInfo, user, oldCalendar != nil)
}

func currentEventInfo(calendar *vobject.Document, user string, oldCalendar *vobject.Document, oldInfo *eventInfo) (*eventInfo, *vobject.Document, error) {
	if calendar == nil {
		if oldCalendar == nil {
			return nil, nil, nil
		}

		return deletedEventInfo(oldInfo, user), oldCalendar, nil
	}

	if !calendar.Has(names.VEvent) {
		return nil, nil, nil
	}

	info, err := parseEventInfo(calendar)
	if err != nil {
		return nil, nil, err
	}

	if len(info.attendees) == 0 && len(oldInfo.attendees) == 0 {
		return nil, nil, nil
	}

	if !truthy(info.organizer) && !truthy(oldInfo.organizer) {
		return nil, nil, nil
	}

	if !truthy(info.organizer) && truthy(oldInfo.organizer) {
		info.organizer = oldInfo.organizer
		info.organizerName = oldInfo.organizerName
	}

	return info, calendar, nil
}

func deletedEventInfo(oldInfo *eventInfo, user string) *eventInfo {
	info := oldInfo.clone()
	if info.organizerIs(user) {
		info.attendees = []*attendeeInfo{}
		info.sequence = incrementedSequence(info.sequence)

		return info
	}

	for _, attendee := range info.attendees {
		if attendee.href == user {
			attendee.instances = []instanceStatus{{id: masterInstance, partstat: partstatDeclined}}
		}
	}

	return info
}

func parseEventForUserAttendee(base *vobject.Document, info, oldInfo *eventInfo, user string, hasOld bool) ([]*Message, error) {
	attendee := info.attendee(user)
	if attendee == nil {
		return nil, nil
	}

	if hasOld || hasReplied(attendee) {
		return parseEventForAttendee(base, info, oldInfo, user)
	}

	return nil, nil
}

func hasReplied(attendee *attendeeInfo) bool {
	for _, instance := range attendee.instances {
		if instance.partstat != partstatNeedsAction {
			return true
		}
	}

	return false
}
