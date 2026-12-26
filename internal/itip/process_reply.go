package itip

import (
	"strings"
	"time"

	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/recur"
	"github.com/lewenbraun/vobject/internal/value/ical"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	defaultRequestStatus = "2.0"
	requestStatusSep     = ";"
	searchIterations     = 1000
)

type instanceKey struct {
	master bool
	stamp  int64
}

type replyStatus struct {
	key      instanceKey
	partstat string
}

type replyPlan struct {
	statuses      []replyStatus
	requestStatus string
}

func (p *replyPlan) set(key instanceKey, partstat string) {
	for index := range p.statuses {
		if p.statuses[index].key == key {
			p.statuses[index].partstat = partstat

			return
		}
	}

	p.statuses = append(p.statuses, replyStatus{key: key, partstat: partstat})
}

func (p *replyPlan) take(key instanceKey) (string, bool) {
	for index, status := range p.statuses {
		if status.key == key {
			p.statuses = append(p.statuses[:index], p.statuses[index+1:]...)

			return status.partstat, true
		}
	}

	return "", false
}

func processReply(message *Message, existing *vobject.Document) (*vobject.Document, error) {
	if existing == nil {
		return nil, nil
	}

	plan, err := planReply(message)
	if err != nil {
		return nil, err
	}

	hasMaster, err := applyReplyToExisting(existing, message, plan)
	if err != nil || !hasMaster {
		return nil, err
	}

	for _, status := range plan.statuses {
		if err := addReplyInstance(existing, message, status); err != nil {
			return nil, err
		}
	}

	return existing, nil
}

func planReply(message *Message) (*replyPlan, error) {
	plan := &replyPlan{requestStatus: defaultRequestStatus}
	for _, event := range vevents(&message.Document.Component) {
		key, err := keyOf(event)
		if err != nil {
			return nil, err
		}

		partstat, err := replyPartstat(event)
		if err != nil {
			return nil, err
		}

		plan.set(key, partstat)
		if status := event.FirstProperty(names.RequestStatus); status != nil {
			plan.requestStatus, _, _ = strings.Cut(rawValue(status), requestStatusSep)
		}
	}

	return plan, nil
}

func replyPartstat(event *vobject.Component) (string, error) {
	attendee := event.FirstProperty(names.Attendee)
	if attendee == nil || attendee.Parameter(names.ParamPartStat) == nil {
		return "", newError(partstatRequired)
	}

	return attendee.Parameter(names.ParamPartStat).Value(), nil
}

func keyOf(event *vobject.Component) (instanceKey, error) {
	property := event.FirstProperty(names.RecurrenceID)
	if property == nil {
		return instanceKey{master: true}, nil
	}

	moment, err := ical.FirstDateTime(property, time.UTC)
	if err != nil {
		return instanceKey{}, err
	}

	return instanceKey{stamp: moment.Unix()}, nil
}

func applyReplyToExisting(existing *vobject.Document, message *Message, plan *replyPlan) (bool, error) {
	hasMaster := false
	for _, event := range vevents(&existing.Component) {
		key, err := keyOf(event)
		if err != nil {
			return false, err
		}

		if key.master {
			hasMaster = true
		}

		if partstat, found := plan.take(key); found {
			if !updateAttendee(event, message.Sender, partstat, &plan.requestStatus) {
				addReplyAttendee(event, message, partstat)
			}
		}
	}

	return hasMaster, nil
}

func updateAttendee(event *vobject.Component, sender, partstat string, scheduleStatus *string) bool {
	for _, node := range event.Select(names.Attendee) {
		attendee, ok := node.(*vobject.Property)
		if !ok || rawValue(attendee) != sender {
			continue
		}

		attendee.SetParameter(names.ParamPartStat, []string{partstat})
		if scheduleStatus != nil {
			attendee.SetParameter(names.ParamScheduleStatus, []string{*scheduleStatus})
			attendee.RemoveParameter(names.ParamRSVP)
		}

		return true
	}

	return false
}

func addReplyAttendee(event *vobject.Component, message *Message, partstat string) {
	attendee := event.AddProperty(names.Attendee, message.Sender)
	attendee.AddParameter(names.ParamPartStat, []string{partstat})
	if truthy(message.SenderName) {
		attendee.SetParameter(names.ParamCN, []string{*message.SenderName})
	}
}

func addReplyInstance(existing *vobject.Document, message *Message, status replyStatus) error {
	iterator, err := recur.NewEventIterator(componentsWithUID(existing, message.UID), nil)
	if err != nil {
		return err
	}

	instance, found, err := findInstance(iterator, status.key)
	if err != nil || !found {
		return err
	}

	for _, name := range []string{names.RRule, names.ExDate, names.RDate} {
		instance.RemoveNamed(name)
	}

	if !updateAttendee(instance, message.Sender, status.partstat, nil) {
		addReplyAttendee(instance, message, status.partstat)
	}

	existing.Add(instance)

	return nil
}

func findInstance(iterator *recur.EventIterator, key instanceKey) (*vobject.Component, bool, error) {
	for remaining := searchIterations; remaining > 0; remaining-- {
		instance, err := iterator.EventObject()
		if err != nil {
			return nil, false, err
		}

		if err := iterator.Next(); err != nil {
			return nil, false, err
		}

		found, err := matchesKey(instance, key)
		if err != nil {
			return nil, false, err
		}

		valid, err := iterator.Valid()
		if err != nil {
			return nil, false, err
		}

		if found || !valid {
			return instance, found, nil
		}
	}

	return nil, false, nil
}

func matchesKey(instance *vobject.Component, key instanceKey) (bool, error) {
	property := instance.FirstProperty(names.RecurrenceID)
	if property == nil {
		return false, nil
	}

	moment, err := ical.FirstDateTime(property, time.UTC)
	if err != nil {
		return false, err
	}

	return moment.Unix() == key.stamp, nil
}
