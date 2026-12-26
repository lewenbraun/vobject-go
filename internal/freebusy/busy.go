package freebusy

import (
	"errors"
	"strings"
	"time"

	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/datetime"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/recur"
	"github.com/lewenbraun/vobject/internal/value/ical"
	"github.com/lewenbraun/vobject/internal/vobject"
	"github.com/lewenbraun/vobject/internal/wallclock"
)

const (
	transparent      = "TRANSPARENT"
	statusCancelled  = "CANCELLED"
	statusTentative  = "TENTATIVE"
	periodSeparator  = "/"
	periodListSep    = ","
	durationPrefix   = "P"
	negativeDuration = "-P"
	invalidPeriod    = "The supplied FREEBUSY period is incorrect: "
)

type span struct {
	start time.Time
	end   time.Time
}

func (g *Generator) calculateBusy(data *Data) error {
	for _, object := range g.objects {
		for _, component := range baseComponents(object) {
			if err := g.addComponent(data, object, component); err != nil {
				return err
			}
		}
	}

	return nil
}

func baseComponents(document *vobject.Document) []*vobject.Component {
	base := []*vobject.Component{}
	for _, component := range document.Components() {
		if component.Name() == names.VTimeZone || component.Has(names.RecurrenceID) {
			continue
		}

		base = append(base, component)
	}

	return base
}

func (g *Generator) addComponent(data *Data, object *vobject.Document, component *vobject.Component) error {
	switch component.Name() {
	case names.VEvent:
		return g.addEvent(data, object, component)
	case names.VFreeBusy:
		return g.addFreeBusy(data, component)
	}

	return nil
}

func (g *Generator) addEvent(data *Data, object *vobject.Document, event *vobject.Component) error {
	busyType, skip := eventBusyType(event)
	if skip {
		return nil
	}

	spans, err := g.eventSpans(object, event)
	if err != nil {
		return err
	}

	for _, current := range spans {
		if current.start.After(g.end) || current.end.Before(g.start) {
			return nil
		}

		data.Add(current.start.Unix(), current.end.Unix(), busyType)
	}

	return nil
}

func eventBusyType(event *vobject.Component) (string, bool) {
	if transp := event.FirstProperty(names.Transp); transp != nil && ascii.Upper(propertyText(transp)) == transparent {
		return "", true
	}

	status := event.FirstProperty(names.Status)
	if status == nil {
		return TypeBusy, false
	}

	switch ascii.Upper(propertyText(status)) {
	case statusCancelled:
		return "", true
	case statusTentative:
		return TypeBusyTentative, false
	}

	return TypeBusy, false
}

func (g *Generator) eventSpans(object *vobject.Document, event *vobject.Component) ([]span, error) {
	if event.Has(names.RRule) {
		return g.recurringSpans(object, event)
	}

	return g.singleSpan(event)
}

func (g *Generator) recurringSpans(object *vobject.Document, event *vobject.Component) ([]span, error) {
	uid := ""
	if property := event.FirstProperty(names.UID); property != nil {
		uid = propertyText(property)
	}
	if uid == "" || uid == "0" {
		return nil, vobject.NewFailure("The UID argument is required when a VCALENDAR is passed to this constructor")
	}

	iterator, err := recur.NewEventIterator(componentsWithUID(object, uid), g.timeZone)
	var noInstances *recur.NoInstancesError
	if errors.As(err, &noInstances) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	if err := iterator.FastForward(g.start); err != nil {
		return nil, err
	}

	return g.drainSpans(iterator)
}

func (g *Generator) drainSpans(iterator *recur.EventIterator) ([]span, error) {
	spans := []span{}
	for remaining := recur.MaxRecurrences - 1; remaining > 0; remaining-- {
		valid, err := iterator.Valid()
		if err != nil || !valid || iterator.DtStart().After(g.end) {
			return spans, err
		}

		end, err := iterator.DtEnd()
		if err != nil {
			return nil, err
		}

		spans = append(spans, span{start: iterator.DtStart(), end: end})
		if err := iterator.Next(); err != nil {
			return nil, err
		}
	}

	return spans, nil
}

func (g *Generator) singleSpan(event *vobject.Component) ([]span, error) {
	dtstart := event.FirstProperty(names.DTStart)
	if dtstart == nil {
		return nil, vobject.NewFailure(missingWindow)
	}

	start, err := ical.FirstDateTime(dtstart, g.timeZone)
	if err != nil || start.After(g.end) {
		return nil, err
	}

	end, known, err := g.eventEnd(event, dtstart, start)
	if err != nil || !known {
		return nil, err
	}

	return []span{{start: start, end: end}}, nil
}

func (g *Generator) eventEnd(event *vobject.Component, dtstart *vobject.Property, start time.Time) (time.Time, bool, error) {
	if dtend := event.FirstProperty(names.DTEnd); dtend != nil {
		end, err := ical.FirstDateTime(dtend, g.timeZone)

		return end, true, err
	}

	if duration := event.FirstProperty(names.Duration); duration != nil {
		interval, err := datetime.ParseDuration(propertyText(duration))
		if err != nil {
			return time.Time{}, false, err
		}

		return interval.AddTo(start), true, nil
	}

	if !ical.HasTime(dtstart) {
		return wallclock.AddDays(start, 1), true, nil
	}

	return time.Time{}, false, nil
}

func componentsWithUID(document *vobject.Document, uid string) []*vobject.Component {
	matching := []*vobject.Component{}
	for _, component := range document.Components() {
		if property := component.FirstProperty(names.UID); property != nil && propertyText(property) == uid {
			matching = append(matching, component)
		}
	}

	return matching
}

func (g *Generator) addFreeBusy(data *Data, component *vobject.Component) error {
	for _, node := range component.Select(names.FreeBusy) {
		property, ok := node.(*vobject.Property)
		if !ok {
			continue
		}

		if err := g.addPeriods(data, property); err != nil {
			return err
		}
	}

	return nil
}

func (g *Generator) addPeriods(data *Data, property *vobject.Property) error {
	busyType := TypeBusy
	if parameter := property.Parameter(names.ParamFBType); parameter != nil {
		busyType = ascii.Upper(parameter.Value())
	}

	if busyType == TypeFree {
		return nil
	}

	for _, text := range strings.Split(strings.Join(property.Parts(), periodListSep), periodListSep) {
		current, err := parsePeriod(text)
		if err != nil {
			return err
		}

		if g.start.After(current.end) || g.end.Before(current.start) {
			continue
		}

		data.Add(current.start.Unix(), current.end.Unix(), busyType)
	}

	return nil
}

func parsePeriod(text string) (span, error) {
	startText, endText, found := strings.Cut(text, periodSeparator)
	if !found {
		return span{}, vobject.NewInvalidDataError(invalidPeriod + text)
	}

	start, err := datetime.ParseDateTime(startText, time.UTC)
	if err != nil {
		return span{}, err
	}

	if strings.HasPrefix(endText, durationPrefix) || strings.HasPrefix(endText, negativeDuration) {
		interval, err := datetime.ParseDuration(endText)
		if err != nil {
			return span{}, err
		}

		return span{start: start, end: interval.AddTo(start)}, nil
	}

	end, err := datetime.ParseDateTime(endText, time.UTC)

	return span{start: start, end: end}, err
}
