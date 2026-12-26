package recur

import (
	"slices"
	"strconv"
	"time"

	"github.com/lewenbraun/vobject/internal/datetime"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/value/ical"
	"github.com/lewenbraun/vobject/internal/vobject"
	"github.com/lewenbraun/vobject/internal/wallclock"
)

const (
	MaxRecurrences      = 3500
	secondsPerDay       = 86400
	noInstancesMessage  = "This recurrence rule does not generate any valid instances"
	maxInstancesMessage = "Recurring events are only allowed to generate "
)

type NoInstancesError struct {
	vobject.Failure
}

func newNoInstancesError() *NoInstancesError {
	return &NoInstancesError{Failure: *vobject.NewFailure(noInstancesMessage)}
}

type MaxInstancesError struct {
	vobject.Failure
}

func newMaxInstancesError() *MaxInstancesError {
	return &MaxInstancesError{Failure: *vobject.NewFailure(maxInstancesMessage + strconv.Itoa(MaxRecurrences))}
}

type overriddenGroup struct {
	stamp   int64
	offsets []int
}

type EventIterator struct {
	timeZone          *time.Location
	master            *vobject.Component
	overridden        []*vobject.Component
	exceptions        map[int64]bool
	start             time.Time
	allDay            bool
	eventDuration     int
	source            occurrenceSource
	overriddenIndex   []overriddenGroup
	counter           int
	current           time.Time
	hasCurrent        bool
	pending           time.Time
	hasPending        bool
	currentOverridden *vobject.Component
}

func NewEventIterator(events []*vobject.Component, timeZone *time.Location) (*EventIterator, error) {
	if timeZone == nil {
		timeZone = time.UTC
	}

	it := &EventIterator{timeZone: timeZone, exceptions: map[int64]bool{}, overridden: []*vobject.Component{}}
	if err := it.sortEvents(events); err != nil {
		return nil, err
	}

	if err := it.readMaster(); err != nil {
		return nil, err
	}

	if err := it.Rewind(); err != nil {
		return nil, err
	}

	if valid, err := it.Valid(); err != nil || !valid {
		return nil, firstError(err, newNoInstancesError())
	}

	return it, nil
}

func firstError(primary, fallback error) error {
	if primary != nil {
		return primary
	}

	return fallback
}

func (it *EventIterator) sortEvents(events []*vobject.Component) error {
	for _, event := range events {
		recurrenceID := event.FirstProperty(names.RecurrenceID)
		if recurrenceID == nil {
			it.master = event

			continue
		}

		moment, err := ical.FirstDateTime(recurrenceID, it.timeZone)
		if err != nil {
			return err
		}

		it.exceptions[moment.Unix()] = true
		it.overridden = append(it.overridden, event)
	}

	if it.master == nil {
		it.master, it.overridden = it.overridden[0], it.overridden[1:]
	}

	return nil
}

func (it *EventIterator) readMaster() error {
	dtstart := it.master.FirstProperty(names.DTStart)
	if dtstart == nil {
		return vobject.NewInvalidDataError("Every VEVENT object must have a DTSTART property")
	}

	start, err := ical.FirstDateTime(dtstart, it.timeZone)
	if err != nil {
		return err
	}

	it.start, it.allDay = start, !ical.HasTime(dtstart)
	if err := it.readExceptions(); err != nil {
		return err
	}

	if err := it.readDuration(); err != nil {
		return err
	}

	return it.createSource()
}

func (it *EventIterator) readExceptions() error {
	for _, node := range it.master.Select(names.ExDate) {
		moments, err := ical.DateTimes(node.(*vobject.Property), it.timeZone)
		if err != nil {
			return err
		}

		for _, moment := range moments {
			it.exceptions[moment.Unix()] = true
		}
	}

	return nil
}

func (it *EventIterator) readDuration() error {
	switch {
	case it.master.Has(names.DTEnd):
		end, err := ical.FirstDateTime(it.master.FirstProperty(names.DTEnd), it.timeZone)
		it.eventDuration = int(end.Unix() - it.start.Unix())

		return err
	case it.master.Has(names.Duration):
		interval, err := datetime.ParseDuration(firstPart(it.master.FirstProperty(names.Duration)))
		if err != nil {
			return err
		}

		it.eventDuration = int(interval.AddTo(it.start).Unix() - it.start.Unix())
	case it.allDay:
		it.eventDuration = secondsPerDay
	}

	return nil
}

func firstPart(property *vobject.Property) string {
	parts := property.Parts()
	if len(parts) == 0 {
		return ""
	}

	return parts[0]
}

func (it *EventIterator) createSource() error {
	if it.master.Has(names.RDate) {
		dates := []string{}
		for _, node := range it.master.Select(names.RDate) {
			dates = append(dates, node.(*vobject.Property).Parts()...)
		}

		it.source = NewDateListIterator(dates, it.start)

		return nil
	}

	parts := ical.Rule{{Name: partFrequency, Values: []string{"DAILY"}}, {Name: partCount, Values: []string{"1"}}}
	if rrule := it.master.FirstProperty(names.RRule); rrule != nil {
		parts, _ = rrule.Value().(ical.Rule)
	}

	source, err := NewRuleIterator(parts, it.start)
	it.source = source

	return err
}

func (it *EventIterator) DtStart() time.Time {
	return it.current
}

func (it *EventIterator) DtEnd() (time.Time, error) {
	valid, err := it.Valid()
	if err != nil || !valid {
		return time.Time{}, err
	}

	if it.currentOverridden != nil && it.currentOverridden.Has(names.DTEnd) {
		return ical.FirstDateTime(it.currentOverridden.FirstProperty(names.DTEnd), it.timeZone)
	}

	return wallclock.AddSeconds(it.current, it.eventDuration), nil
}

func (it *EventIterator) Valid() (bool, error) {
	if it.counter > MaxRecurrences {
		return false, newMaxInstancesError()
	}

	return it.hasCurrent, nil
}

func (it *EventIterator) IsInfinite() bool {
	return it.source.IsInfinite()
}

func (it *EventIterator) Rewind() error {
	it.source.Rewind()
	groups, err := it.buildOverriddenIndex()
	if err != nil {
		return err
	}

	it.overriddenIndex = groups
	it.counter = 0
	it.currentOverridden = nil
	it.hasPending = false
	it.current, it.hasCurrent = it.start, true

	return it.Next()
}

func (it *EventIterator) buildOverriddenIndex() ([]overriddenGroup, error) {
	groups := []overriddenGroup{}
	for offset, event := range it.overridden {
		moment, err := ical.FirstDateTime(event.FirstProperty(names.DTStart), it.timeZone)
		if err != nil {
			return nil, err
		}
		stamp := moment.Unix()
		position := slices.IndexFunc(groups, func(group overriddenGroup) bool { return group.stamp == stamp })
		if position < 0 {
			groups = append(groups, overriddenGroup{stamp: stamp, offsets: []int{offset}})

			continue
		}

		groups[position].offsets = append(groups[position].offsets, offset)
	}

	slices.SortFunc(groups, func(left, right overriddenGroup) int { return int(left.stamp - right.stamp) })

	return groups, nil
}

func (it *EventIterator) Next() error {
	it.currentOverridden = nil
	it.counter++
	next, hasNext, err := it.takeNext()
	if err != nil {
		return err
	}

	if it.overrideCutsAhead(next, hasNext) {
		return nil
	}

	it.current, it.hasCurrent = next, hasNext

	return nil
}

func (it *EventIterator) takeNext() (time.Time, bool, error) {
	if it.hasPending {
		it.hasPending = false

		return it.pending, true, nil
	}

	for {
		if !it.source.Valid() {
			return time.Time{}, false, nil
		}

		next := it.source.Current()
		it.source.Next()
		if err := it.source.Err(); err != nil {
			return time.Time{}, false, err
		}

		if !it.exceptions[next.Unix()] {
			return next, true, nil
		}
	}
}

func (it *EventIterator) overrideCutsAhead(next time.Time, hasNext bool) bool {
	if len(it.overriddenIndex) == 0 {
		return false
	}

	group := &it.overriddenIndex[0]
	if hasNext && group.stamp >= next.Unix() {
		return false
	}

	offset := group.offsets[len(group.offsets)-1]
	it.currentOverridden = it.overridden[offset]
	it.pending, it.hasPending = next, hasNext
	it.current, _ = ical.FirstDateTime(it.currentOverridden.FirstProperty(names.DTStart), it.timeZone)
	it.hasCurrent = true
	group.offsets = group.offsets[:len(group.offsets)-1]
	if len(group.offsets) == 0 {
		it.overriddenIndex = it.overriddenIndex[1:]
	}

	return true
}

func (it *EventIterator) FastForward(moment time.Time) error {
	for {
		valid, err := it.Valid()
		if err != nil || !valid {
			return err
		}

		end, err := it.DtEnd()
		if err != nil || end.After(moment) {
			return err
		}

		if err := it.Next(); err != nil {
			return err
		}
	}
}

func (it *EventIterator) EventObject() (*vobject.Component, error) {
	if it.currentOverridden != nil {
		return it.currentOverridden, nil
	}

	event := it.master.Clone()
	for _, name := range []string{names.RRule, names.ExDate, names.RDate, names.ExRule, names.RecurrenceID} {
		event.RemoveNamed(name)
	}

	dtstart := event.FirstProperty(names.DTStart)
	ical.SetDateTimes(dtstart, []time.Time{it.DtStart()}, ical.IsFloating(dtstart))
	if dtend := event.FirstProperty(names.DTEnd); dtend != nil {
		end, err := it.DtEnd()
		if err != nil {
			return nil, err
		}

		ical.SetDateTimes(dtend, []time.Time{end}, ical.IsFloating(dtend))
	}

	recurrenceID := dtstart.Clone()
	recurrenceID.Rename(names.RecurrenceID)
	event.Add(recurrenceID)

	return event, nil
}
