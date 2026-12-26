package itip

import (
	"slices"

	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/vobject"
)

type attendeeChange struct {
	href         string
	oldInstances []instanceStatus
	newInstances []instanceStatus
	name         *string
	forceSend    *string
}

func parseEventForOrganizer(base *vobject.Document, info, oldInfo *eventInfo) ([]*Message, error) {
	messages := []*Message{}
	for _, change := range attendeeChanges(info, oldInfo) {
		if info.organizer != nil && change.href == *info.organizer {
			continue
		}

		messages = append(messages, organizerMessage(base, info, oldInfo, change))
	}

	return messages, nil
}

func attendeeChanges(info, oldInfo *eventInfo) []*attendeeChange {
	changes := []*attendeeChange{}
	for _, attendee := range oldInfo.attendees {
		changes = append(changes, &attendeeChange{href: attendee.href, oldInstances: attendee.instances, name: attendee.name})
	}

	for _, attendee := range info.attendees {
		if existing := findChange(changes, attendee.href); existing != nil {
			existing.name, existing.newInstances, existing.forceSend = attendee.name, attendee.instances, attendee.forceSend

			continue
		}

		changes = append(changes, &attendeeChange{href: attendee.href, newInstances: attendee.instances, name: attendee.name, forceSend: attendee.forceSend})
	}

	return changes
}

func findChange(changes []*attendeeChange, href string) *attendeeChange {
	for _, change := range changes {
		if change.href == href {
			return change
		}
	}

	return nil
}

func organizerMessage(base *vobject.Document, info, oldInfo *eventInfo, change *attendeeChange) *Message {
	message := &Message{
		UID:               info.uid,
		Component:         names.VEvent,
		Sequence:          sequenceNumber(info.sequence),
		Sender:            info.organizerText(),
		SenderName:        info.organizerName,
		Recipient:         change.href,
		RecipientName:     change.name,
		SignificantChange: true,
	}
	document := newCalendarWithTimezones(base)
	if len(change.newInstances) == 0 || info.statusIs(statusCancelled) {
		message.Method = stringPointer(MethodCancel)
		addCancelEvent(document, base, info, message, change)
	} else {
		message.Method = stringPointer(MethodRequest)
		message.SignificantChange = isSignificantChange(change, info, oldInfo)
		addRequestEvents(document, info, change)
	}

	document.ReplaceProperty(names.Method, *message.Method)
	message.Document = document

	return message
}

func addCancelEvent(document, base *vobject.Document, info *eventInfo, message *Message, change *attendeeChange) {
	event := newEvent(document, info.uid, message.Sequence)
	first := firstVEvent(&base.Component)
	if summary := first.FirstProperty(names.Summary); summary != nil {
		event.AddProperty(names.Summary, rawValue(summary))
	}

	event.Add(first.FirstProperty(names.DTStart).Clone())
	copyEnd(event, first)
	organizer := event.AddProperty(names.Organizer, info.organizerText())
	if info.organizerName != nil {
		organizer.SetParameter(names.ParamCN, []string{*info.organizerName})
	}

	event.AddProperty(names.Attendee, change.href).AddParameter(names.ParamCN, optionalValues(change.name))
	document.Add(event)
}

func isSignificantChange(change *attendeeChange, info, oldInfo *eventInfo) bool {
	if change.forceSend != nil && *change.forceSend == MethodRequest {
		return true
	}

	if len(change.oldInstances) != len(change.newInstances) || info.significantChangeHash != oldInfo.significantChangeHash {
		return true
	}

	return slices.ContainsFunc(change.oldInstances, func(old instanceStatus) bool {
		return !hasInstance(change.newInstances, old.id)
	})
}

func hasInstance(instances []instanceStatus, id string) bool {
	return slices.ContainsFunc(instances, func(candidate instanceStatus) bool { return candidate.id == id })
}

func addRequestEvents(document *vobject.Document, info *eventInfo, change *attendeeChange) {
	for _, instance := range change.newInstances {
		current := info.instance(instance.id).Clone()
		if instance.id == masterInstance {
			addExceptions(current, info, change)
			scrubScheduling(current)
		}

		current.ReplaceProperty(names.DTStamp, currentTimestamp())
		document.Add(current)
	}
}

func addExceptions(current *vobject.Component, info *eventInfo, change *attendeeChange) {
	exceptions := []string{}
	for _, instance := range info.instances {
		if !hasInstance(change.newInstances, instance.id) {
			exceptions = append(exceptions, instance.id)
		}
	}

	if len(exceptions) == 0 {
		return
	}

	if exdate := current.FirstProperty(names.ExDate); exdate != nil {
		exdate.AssignParts(append(exdate.Parts(), exceptions...))

		return
	}

	exdate := current.Root().CreateProperty(names.ExDate, "")
	exdate.AssignParts(exceptions)
	current.Add(exdate)
	if tzid := current.FirstProperty(names.DTStart).Parameter(names.ParamTZID); tzid != nil {
		exdate.SetParameter(names.ParamTZID, slices.Clone(tzid.Parts()))
	}
}

func scrubScheduling(current *vobject.Component) {
	if organizer := current.FirstProperty(names.Organizer); organizer != nil {
		organizer.RemoveParameter(names.ParamScheduleForceSend)
		organizer.RemoveParameter(names.ParamScheduleStatus)
	}

	for _, node := range current.Select(names.Attendee) {
		attendee, ok := node.(*vobject.Property)
		if !ok {
			continue
		}

		attendee.RemoveParameter(names.ParamScheduleForceSend)
		attendee.RemoveParameter(names.ParamScheduleStatus)
		if !attendee.HasParameter(names.ParamPartStat) {
			attendee.AddParameter(names.ParamPartStat, []string{partstatNeedsAction})
		}
	}
}
