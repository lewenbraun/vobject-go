package validate

import (
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/value/ical"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	dueTypeMismatch       = "The value type (DATE or DATE-TIME) must be identical for DUE and DTSTART"
	dueBeforeStart        = "DUE must occur after DTSTART"
	endAndDurationPresent = "DTEND and DURATION cannot both be present"
)

func extraChecks(target *vobject.Component, options vobject.Options) ([]vobject.Problem, error) {
	switch target.Name() {
	case names.VTodo:
		return todoChecks(target)
	case names.VAvailability, names.Available:
		return endOrDurationChecks(target), nil
	case names.VCalendar, names.VCard:
		return documentChecks(target, options)
	}

	return nil, nil
}

func todoChecks(target *vobject.Component) ([]vobject.Problem, error) {
	due := target.FirstProperty(names.Due)
	start := target.FirstProperty(names.DTStart)
	if due == nil || start == nil {
		return nil, nil
	}

	if due.ValueType() != start.ValueType() {
		return []vobject.Problem{failure(dueTypeMismatch, due)}, nil
	}

	dueMoment, err := ical.FirstDateTime(due, nil)
	if err != nil {
		return nil, err
	}

	startMoment, err := ical.FirstDateTime(start, nil)
	if err != nil {
		return nil, err
	}

	if dueMoment.Before(startMoment) {
		return []vobject.Problem{failure(dueBeforeStart, due)}, nil
	}

	return nil, nil
}

func endOrDurationChecks(target *vobject.Component) []vobject.Problem {
	if target.Has(names.DTEnd) && target.Has(names.Duration) {
		return []vobject.Problem{failure(endAndDurationPresent, target)}
	}

	return nil
}

func documentChecks(target *vobject.Component, options vobject.Options) ([]vobject.Problem, error) {
	document := target.Root()
	if document == nil || &document.Component != target {
		return nil, nil
	}

	if document.Family() == vobject.FamilyCalendar {
		return calendarChecks(document, options), nil
	}

	return nil, nil
}
