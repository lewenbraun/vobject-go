package freebusy

import (
	"slices"
	"time"

	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/coerce"
	"github.com/lewenbraun/vobject/internal/datetime"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/recur"
	"github.com/lewenbraun/vobject/internal/value/ical"
	"github.com/lewenbraun/vobject/internal/vobject"
	"github.com/lewenbraun/vobject/internal/wallclock"
)

const (
	defaultPriority = 10
	missingWindow   = "An AVAILABLE component MUST have a DTSTART and an end"
)

type window struct {
	start *time.Time
	end   *time.Time
}

func (g *Generator) calculateAvailability(data *Data) error {
	candidates := components(g.availability.Select(names.VAvailability))
	slices.SortStableFunc(candidates, func(left, right *vobject.Component) int {
		return priorityOf(left) - priorityOf(right)
	})

	kept, err := g.relevantAvailabilities(candidates)
	if err != nil {
		return err
	}

	for index := len(kept) - 1; index >= 0; index-- {
		if err := g.addAvailability(data, kept[index]); err != nil {
			return err
		}
	}

	return nil
}

func priorityOf(component *vobject.Component) int {
	property := component.FirstProperty(names.Priority)
	if property == nil {
		return defaultPriority
	}

	priority := int(coerce.ParseInt(propertyText(property)))
	if priority == 0 {
		return defaultPriority
	}

	return priority
}

func (g *Generator) relevantAvailabilities(candidates []*vobject.Component) ([]*vobject.Component, error) {
	kept := []*vobject.Component{}
	for _, candidate := range candidates {
		span, err := effectiveWindow(candidate)
		if err != nil {
			return nil, err
		}

		start, end := g.clamp(span)
		if start.After(g.end) || end.Before(g.start) {
			continue
		}

		covered, err := coveredByKept(kept, start, end)
		if err != nil {
			return nil, err
		}

		if !covered {
			kept = append(kept, candidate)
		}
	}

	return kept, nil
}

func effectiveWindow(component *vobject.Component) (window, error) {
	start, end, err := effectiveStartEnd(component)

	return window{start: start, end: end}, err
}

func (g *Generator) clamp(span window) (time.Time, time.Time) {
	start, end := g.start, g.end
	if span.start != nil && !span.start.Before(g.start) {
		start = *span.start
	}

	if span.end != nil && !span.end.After(g.end) {
		end = *span.end
	}

	return start, end
}

func coveredByKept(kept []*vobject.Component, start, end time.Time) (bool, error) {
	for _, higher := range kept {
		span, err := effectiveWindow(higher)
		if err != nil {
			return false, err
		}

		startsBefore := span.start == nil || span.start.Before(start)
		endsAfter := span.end == nil || span.end.After(end)
		if startsBefore && endsAfter {
			return true, nil
		}
	}

	return false, nil
}

func (g *Generator) addAvailability(data *Data, availability *vobject.Component) error {
	busyType := TypeBusyUnavailable
	if property := availability.FirstProperty(names.BusyType); property != nil {
		busyType = ascii.Upper(propertyText(property))
	}

	span, err := effectiveWindow(availability)
	if err != nil {
		return err
	}

	start, end := g.clamp(span)
	data.Add(start.Unix(), end.Unix(), busyType)
	for _, available := range components(availability.Select(names.Available)) {
		if err := addAvailableSlots(data, available, start, end); err != nil {
			return err
		}
	}

	return nil
}

func addAvailableSlots(data *Data, available *vobject.Component, start, end time.Time) error {
	span, err := effectiveWindow(available)
	if err != nil {
		return err
	}

	if span.start == nil || span.end == nil {
		return vobject.NewFailure(missingWindow)
	}

	data.Add(span.start.Unix(), span.end.Unix(), TypeFree)
	rrule := available.FirstProperty(names.RRule)
	if rrule == nil {
		return nil
	}

	rule, _ := rrule.Value().(ical.Rule)
	iterator, err := recur.NewRuleIterator(rule, *span.start)
	if err != nil {
		return err
	}

	iterator.FastForward(start)
	addRecurringSlots(data, iterator, lengthOf(*span.start, *span.end), end)

	return nil
}

func lengthOf(start, end time.Time) *datetime.Interval {
	days, seconds := wallclock.Diff(start, end)

	return &datetime.Interval{Days: days, Hours: seconds / 3600, Minutes: seconds % 3600 / 60, Seconds: seconds % 60}
}

func addRecurringSlots(data *Data, iterator *recur.RuleIterator, length *datetime.Interval, end time.Time) {
	for iterator.Valid() {
		slotStart := iterator.Current()
		if slotStart.After(end) {
			return
		}

		slotEnd := length.AddTo(slotStart)
		if slotEnd.After(end) {
			slotEnd = end
		}

		data.Add(slotStart.Unix(), slotEnd.Unix(), TypeFree)
		iterator.Next()
	}
}
