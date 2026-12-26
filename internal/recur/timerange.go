package recur

import (
	"errors"
	"time"

	"github.com/lewenbraun/vobject/internal/datetime"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/value/ical"
	"github.com/lewenbraun/vobject/internal/vobject"
	"github.com/lewenbraun/vobject/internal/wallclock"
)

func EventInTimeRange(event *vobject.Component, start, end time.Time) (bool, error) {
	if event.Has(names.RRule) || event.Has(names.RDate) {
		return recurringEventInTimeRange(event, start, end)
	}

	effectiveStart, effectiveEnd, err := effectiveSpan(event, start, end)
	if err != nil {
		return false, err
	}

	return start.Before(effectiveEnd) && end.After(effectiveStart), nil
}

func recurringEventInTimeRange(event *vobject.Component, start, end time.Time) (bool, error) {
	it, err := NewEventIterator([]*vobject.Component{event}, start.Location())
	var noInstances *NoInstancesError
	if errors.As(err, &noInstances) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	if err := it.FastForward(start); err != nil {
		return false, err
	}

	instanceEnd, err := it.DtEnd()
	if err != nil {
		return false, err
	}

	return it.DtStart().Before(end) && instanceEnd.After(start), nil
}

func effectiveSpan(event *vobject.Component, start, end time.Time) (time.Time, time.Time, error) {
	dtstart := event.FirstProperty(names.DTStart)
	if dtstart == nil {
		return time.Time{}, time.Time{}, vobject.NewInvalidDataError("Every VEVENT object must have a DTSTART property")
	}

	effectiveStart, err := ical.FirstDateTime(dtstart, start.Location())
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	effectiveEnd, err := effectiveEndOf(event, dtstart, effectiveStart, end.Location())
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	return effectiveStart, effectiveEnd, nil
}

func effectiveEndOf(event *vobject.Component, dtstart *vobject.Property, effectiveStart time.Time, endZone *time.Location) (time.Time, error) {
	switch {
	case event.Has(names.DTEnd):
		return ical.FirstDateTime(event.FirstProperty(names.DTEnd), endZone)
	case event.Has(names.Duration):
		interval, err := datetime.ParseDuration(firstPart(event.FirstProperty(names.Duration)))
		if err != nil {
			return time.Time{}, err
		}

		return interval.AddTo(effectiveStart), nil
	case !ical.HasTime(dtstart):
		return wallclock.AddDays(effectiveStart, 1), nil
	}

	return effectiveStart, nil
}
