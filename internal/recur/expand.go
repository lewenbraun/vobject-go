package recur

import (
	"errors"
	"time"

	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/schema"
	"github.com/lewenbraun/vobject/internal/value/ical"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const missingUIDMessage = "Every VEVENT object must have a UID property"

type expansion struct {
	start, end time.Time
	timeZone   *time.Location
	children   []vobject.Node
	groups     map[string][]*vobject.Component
	order      []string
}

func Expand(document *vobject.Document, start, end time.Time, timeZone *time.Location) (*vobject.Document, error) {
	if timeZone == nil {
		timeZone = time.UTC
	}

	work := &expansion{start: start, end: end, timeZone: timeZone, children: []vobject.Node{}, groups: map[string][]*vobject.Component{}}
	for _, child := range document.Children() {
		if err := work.collect(child); err != nil {
			return nil, err
		}
	}

	for _, uid := range work.order {
		if err := work.expandGroup(work.groups[uid]); err != nil {
			return nil, err
		}
	}

	return schema.Calendar.NewDocumentWith(work.children), nil
}

func (w *expansion) collect(child vobject.Node) error {
	switch typed := child.(type) {
	case *vobject.Property:
		if typed.Name() != names.ProdID {
			w.children = append(w.children, typed.Clone())
		}
	case *vobject.Component:
		return w.collectComponent(typed)
	}

	return nil
}

func (w *expansion) collectComponent(component *vobject.Component) error {
	if component.Name() == names.VTimeZone || component.Name() != names.VEvent {
		return nil
	}

	if isRecurring(component) {
		return w.collectRecurring(component)
	}

	inRange, err := EventInTimeRange(component, w.start, w.end)
	if err != nil || !inRange {
		return err
	}

	stripped, err := w.stripTimezones(component.Clone())
	if err != nil {
		return err
	}

	w.children = append(w.children, stripped)

	return nil
}

func isRecurring(component *vobject.Component) bool {
	return component.Has(names.RecurrenceID) || component.Has(names.RRule) || component.Has(names.RDate)
}

func (w *expansion) collectRecurring(component *vobject.Component) error {
	uid := ""
	if property := component.FirstProperty(names.UID); property != nil {
		uid = property.String()
	}

	if uid == "" || uid == "0" {
		return vobject.NewInvalidDataError(missingUIDMessage)
	}

	if _, seen := w.groups[uid]; !seen {
		w.order = append(w.order, uid)
	}

	w.groups[uid] = append(w.groups[uid], component.Clone())

	return nil
}

func (w *expansion) expandGroup(events []*vobject.Component) error {
	it, err := NewEventIterator(events, w.timeZone)
	var noInstances *NoInstancesError
	if errors.As(err, &noInstances) {
		return nil
	}

	if err != nil {
		return err
	}

	if err := it.FastForward(w.start); err != nil {
		return err
	}

	return w.drain(it)
}

func (w *expansion) drain(it *EventIterator) error {
	for {
		valid, err := it.Valid()
		if err != nil || !valid || !it.DtStart().Before(w.end) {
			return err
		}

		if err := w.appendInstance(it); err != nil {
			return err
		}

		if err := it.Next(); err != nil {
			return err
		}
	}
}

func (w *expansion) appendInstance(it *EventIterator) error {
	end, err := it.DtEnd()
	if err != nil || !end.After(w.start) {
		return err
	}

	event, err := it.EventObject()
	if err != nil {
		return err
	}

	stripped, err := w.stripTimezones(event)
	if err != nil {
		return err
	}

	w.children = append(w.children, stripped)

	return nil
}

func (w *expansion) stripTimezones(component *vobject.Component) (*vobject.Component, error) {
	for _, child := range component.Children() {
		if err := w.stripChild(child); err != nil {
			return nil, err
		}
	}

	return component, nil
}

func (w *expansion) stripChild(child vobject.Node) error {
	switch typed := child.(type) {
	case *vobject.Property:
		return w.stripProperty(typed)
	case *vobject.Component:
		_, err := w.stripTimezones(typed)

		return err
	}

	return nil
}

func (w *expansion) stripProperty(property *vobject.Property) error {
	if _, isDateTime := property.Codec().(ical.DateTimeCodec); !isDateTime || !ical.HasTime(property) {
		return nil
	}

	moments, err := ical.DateTimes(property, w.timeZone)
	if err != nil || len(moments) == 0 {
		return err
	}

	moments[0] = moments[0].In(time.UTC)
	ical.SetDateTimes(property, moments, false)

	return nil
}
