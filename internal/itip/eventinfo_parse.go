package itip

import (
	"slices"
	"strings"
	"time"

	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/coerce"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/value/ical"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	hashNameSeparator  = ":"
	hashValueSeparator = ";"
	hashListSeparator  = ","
	rulePartAssign     = "="
	intervalOne        = "1"
)

var significantChangeProperties = []string{
	names.DTStart, names.DTEnd, names.Duration, names.Due, names.RRule, names.RDate, names.ExDate, names.Status,
}

func parseEventInfo(calendar *vobject.Document) (*eventInfo, error) {
	info := emptyEventInfo()
	hashes := []string{}
	for _, event := range vevents(&calendar.Component) {
		hash, err := info.collect(event)
		if err != nil {
			return nil, err
		}

		hashes = append(hashes, hash)
	}

	slices.SortStableFunc(hashes, coerce.Compare)
	info.significantChangeHash = strings.Join(hashes, "")

	return info, nil
}

func (info *eventInfo) collect(event *vobject.Component) (string, error) {
	if err := info.collectUID(event); err != nil {
		return "", err
	}

	if !event.Has(names.DTStart) {
		return "", newError(dtstartRequired)
	}

	if err := info.collectOrganizer(event); err != nil {
		return "", err
	}

	info.collectSequence(event)
	info.collectExceptionDates(event)
	if status := event.FirstProperty(names.Status); status != nil {
		info.status = stringPointer(ascii.Upper(rawValue(status)))
	}

	recurID := recurrenceID(event)
	if err := info.collectTimezone(event, recurID); err != nil {
		return "", err
	}

	info.setInstance(recurID, event)
	info.collectAttendees(event, recurID)

	return info.changeHash(event, ruleParts(event)), nil
}

func (info *eventInfo) collectUID(event *vobject.Component) error {
	uid := event.FirstProperty(names.UID)
	if uid == nil {
		return newError(uidRequired)
	}

	if !info.seenUID {
		info.uid, info.seenUID = rawValue(uid), true

		return nil
	}

	if info.uid != rawValue(uid) {
		return newError(sameUIDRequired)
	}

	return nil
}

func (info *eventInfo) collectOrganizer(event *vobject.Component) error {
	organizer := event.FirstProperty(names.Organizer)
	if organizer == nil {
		return nil
	}

	normalized := ical.NormalizedAddress(rawValue(organizer))
	switch {
	case info.organizer == nil:
		info.organizer = &normalized
		info.organizerName = parameterText(organizer, names.ParamCN)
	case ascii.Upper(*info.organizer) != ascii.Upper(normalized):
		return newSameOrganizerError()
	}

	info.organizerForceSend = upperParameterText(organizer, names.ParamScheduleForceSend)
	info.organizerScheduleAgent = scheduleAgentServer
	if agent := upperParameterText(organizer, names.ParamScheduleAgent); agent != nil {
		info.organizerScheduleAgent = *agent
	}

	return nil
}

func (info *eventInfo) collectSequence(event *vobject.Component) {
	if info.sequence != nil {
		return
	}

	if sequence := event.FirstProperty(names.Sequence); sequence != nil {
		info.sequence = stringPointer(rawValue(sequence))
	}
}

func (info *eventInfo) collectExceptionDates(event *vobject.Component) {
	for _, node := range event.Select(names.ExDate) {
		if property, ok := node.(*vobject.Property); ok {
			info.exdate = append(info.exdate, property.Parts()...)
		}
	}

	slices.SortStableFunc(info.exdate, coerce.Compare)
}

func ruleParts(event *vobject.Component) []string {
	parts := []string{}
	for _, node := range event.Select(names.RRule) {
		property, ok := node.(*vobject.Property)
		if !ok {
			continue
		}

		rule, _ := property.Value().(ical.Rule)
		for _, part := range rule {
			if part.Name == names.RuleInterval && len(part.Values) == 1 && part.Values[0] == intervalOne {
				continue
			}

			parts = append(parts, part.Name+rulePartAssign+strings.Join(part.Values, hashListSeparator))
		}
	}

	slices.SortStableFunc(parts, coerce.Compare)

	return parts
}

func recurrenceID(event *vobject.Component) string {
	if property := event.FirstProperty(names.RecurrenceID); property != nil {
		return rawValue(property)
	}

	return masterInstance
}

func (info *eventInfo) collectTimezone(event *vobject.Component, recurID string) error {
	if info.timezone != nil {
		return nil
	}

	source := event.FirstProperty(names.DTStart)
	if recurID != masterInstance {
		source = event.FirstProperty(names.RecurrenceID)
	}

	moment, err := ical.FirstDateTime(source, time.UTC)
	if err != nil {
		return err
	}

	info.timezone = moment.Location()

	return nil
}

func (info *eventInfo) collectAttendees(event *vobject.Component, recurID string) {
	for _, node := range event.Select(names.Attendee) {
		property, ok := node.(*vobject.Property)
		if !ok {
			continue
		}

		if agent := upperParameterText(property, names.ParamScheduleAgent); agent != nil && *agent == scheduleAgentClient {
			continue
		}

		info.collectAttendee(property, recurID)
	}
}

func (info *eventInfo) collectAttendee(property *vobject.Property, recurID string) {
	partstat := partstatNeedsAction
	if text := upperParameterText(property, names.ParamPartStat); text != nil {
		partstat = *text
	}

	href := ical.NormalizedAddress(rawValue(property))
	if existing := info.attendee(href); existing != nil {
		existing.setInstance(recurID, partstat)

		return
	}

	info.attendees = append(info.attendees, &attendeeInfo{
		href:      href,
		instances: []instanceStatus{{id: recurID, partstat: partstat}},
		name:      parameterText(property, names.ParamCN),
		forceSend: upperParameterText(property, names.ParamScheduleForceSend),
	})
}

func (info *eventInfo) changeHash(event *vobject.Component, rule []string) string {
	var builder strings.Builder
	for _, name := range significantChangeProperties {
		if !event.Has(name) {
			continue
		}

		builder.WriteString(name + hashNameSeparator)
		builder.WriteString(info.changeHashValues(event, name, rule))
	}

	return builder.String()
}

func (info *eventInfo) changeHashValues(event *vobject.Component, name string, rule []string) string {
	switch name {
	case names.ExDate:
		return strings.Join(info.exdate, hashListSeparator) + hashValueSeparator
	case names.RRule:
		return strings.Join(rule, hashListSeparator) + hashValueSeparator
	}

	var builder strings.Builder
	for _, node := range event.Select(name) {
		if property, ok := node.(*vobject.Property); ok {
			builder.WriteString(rawValue(property) + hashValueSeparator)
		}
	}

	return builder.String()
}
