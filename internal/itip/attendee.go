package itip

import (
	"slices"

	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/vobject"
)

type replyInstance struct {
	id        string
	oldStatus *string
	newStatus *string
}

func (r *replyInstance) unchanged() bool {
	if r.oldStatus == nil || r.newStatus == nil {
		return r.oldStatus == nil && r.newStatus == nil
	}

	return *r.oldStatus == *r.newStatus
}

func parseEventForAttendee(base *vobject.Document, info, oldInfo *eventInfo, href string) ([]*Message, error) {
	if info.organizerScheduleAgent == scheduleAgentClient || info.statusIs(statusCancelled) {
		return nil, nil
	}

	message := &Message{
		UID:               info.uid,
		Method:            stringPointer(MethodReply),
		Component:         names.VEvent,
		Sequence:          sequenceNumber(info.sequence),
		Sender:            href,
		SenderName:        info.attendee(href).name,
		Recipient:         info.organizerText(),
		RecipientName:     info.organizerName,
		SignificantChange: true,
	}
	document := newCalendarWithTimezones(base)
	document.ReplaceProperty(names.Method, MethodReply)
	hasReply, err := addReplies(document, base, info, message, replyInstances(info, oldInfo, href))
	if err != nil || !hasReply {
		return nil, err
	}

	message.Document = document

	return []*Message{message}, nil
}

func replyInstances(info, oldInfo *eventInfo, href string) []*replyInstance {
	instances := []*replyInstance{}
	if old := oldInfo.attendee(href); old != nil {
		for _, instance := range old.instances {
			instances = append(instances, &replyInstance{id: instance.id, oldStatus: stringPointer(instance.partstat)})
		}
	}

	for _, instance := range info.attendee(href).instances {
		if existing := findReply(instances, instance.id); existing != nil {
			existing.newStatus = stringPointer(instance.partstat)

			continue
		}

		instances = append(instances, &replyInstance{id: instance.id, newStatus: stringPointer(instance.partstat)})
	}

	return declineNewExceptions(instances, info, oldInfo)
}

func declineNewExceptions(instances []*replyInstance, info, oldInfo *eventInfo) []*replyInstance {
	master := findReply(instances, masterInstance)
	if master == nil || (master.newStatus != nil && *master.newStatus == partstatDeclined) {
		return instances
	}

	for _, exDate := range info.exdate {
		if slices.Contains(oldInfo.exdate, exDate) {
			continue
		}

		if existing := findReply(instances, exDate); existing != nil {
			existing.newStatus = stringPointer(partstatDeclined)

			continue
		}

		instances = append(instances, &replyInstance{id: exDate, newStatus: stringPointer(partstatDeclined)})
	}

	return instances
}

func findReply(instances []*replyInstance, id string) *replyInstance {
	for _, instance := range instances {
		if instance.id == id {
			return instance
		}
	}

	return nil
}

func addReplies(document, base *vobject.Document, info *eventInfo, message *Message, instances []*replyInstance) (bool, error) {
	forceReply := info.organizerForceSend != nil && *info.organizerForceSend == MethodReply
	summary := ""
	if property := firstVEvent(&base.Component).FirstProperty(names.Summary); property != nil {
		summary = rawValue(property)
	}

	hasReply := false
	for _, instance := range instances {
		if instance.unchanged() && !forceReply {
			continue
		}

		if err := addReplyEvent(document, info, message, instance, summary); err != nil {
			return false, err
		}

		hasReply = true
	}

	return hasReply, nil
}

func addReplyEvent(document *vobject.Document, info *eventInfo, message *Message, instance *replyInstance, summary string) error {
	event := newEvent(document, info.uid, message.Sequence)
	if err := addReplyTiming(event, info, instance, summary); err != nil {
		return err
	}

	if instance.id != masterInstance {
		if err := addParsedDate(event, names.RecurrenceID, instance.id, info.timezone); err != nil {
			return err
		}
	}

	addAddress(event, names.Organizer, message.Recipient, message.RecipientName)
	attendee := event.AddProperty(names.Attendee, message.Sender)
	attendee.AddParameter(names.ParamPartStat, optionalValues(instance.newStatus))
	if truthy(message.SenderName) {
		attendee.SetParameter(names.ParamCN, []string{*message.SenderName})
	}

	document.Add(event)

	return nil
}

func addReplyTiming(event *vobject.Component, info *eventInfo, instance *replyInstance, summary string) error {
	existing := info.instance(instance.id)
	if existing == nil {
		if err := addParsedDate(event, names.DTStart, instance.id, info.timezone); err != nil {
			return err
		}

		addSummary(event, summary)

		return nil
	}

	event.Add(existing.FirstProperty(names.DTStart).Clone())
	copyEnd(event, existing)
	if own := existing.FirstProperty(names.Summary); own != nil {
		event.AddProperty(names.Summary, rawValue(own))

		return nil
	}

	addSummary(event, summary)

	return nil
}

func addSummary(event *vobject.Component, summary string) {
	if truthy(&summary) {
		event.AddProperty(names.Summary, summary)
	}
}
