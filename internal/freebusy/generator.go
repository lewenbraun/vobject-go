package freebusy

import (
	"time"

	"github.com/lewenbraun/vobject/internal/datetime"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/value/ical"
	"github.com/lewenbraun/vobject/internal/vobject"
)

type Generator struct {
	start        time.Time
	end          time.Time
	objects      []*vobject.Document
	timeZone     *time.Location
	availability *vobject.Document
}

func New(start, end time.Time, objects []*vobject.Document, timeZone *time.Location) *Generator {
	if timeZone == nil {
		timeZone = time.UTC
	}

	return &Generator{start: start, end: end, objects: objects, timeZone: timeZone}
}

func (g *Generator) SetAvailability(availability *vobject.Document) {
	g.availability = availability
}

func (g *Generator) Result() (*vobject.Document, error) {
	data := NewData(g.start.Unix(), g.end.Unix())
	if g.availability != nil {
		if err := g.calculateAvailability(data); err != nil {
			return nil, err
		}
	}

	if err := g.calculateBusy(data); err != nil {
		return nil, err
	}

	return g.calendar(data), nil
}

func effectiveStartEnd(component *vobject.Component) (*time.Time, *time.Time, error) {
	start, err := optionalMoment(component, names.DTStart)
	if err != nil {
		return nil, nil, err
	}

	end, err := optionalMoment(component, names.DTEnd)
	if err != nil || end != nil || start == nil {
		return start, end, err
	}

	duration := component.FirstProperty(names.Duration)
	if duration == nil {
		return start, nil, nil
	}

	interval, err := datetime.ParseDuration(propertyText(duration))
	if err != nil {
		return nil, nil, err
	}

	moment := interval.AddTo(*start)

	return start, &moment, nil
}

func optionalMoment(component *vobject.Component, name string) (*time.Time, error) {
	property := component.FirstProperty(name)
	if property == nil {
		return nil, nil
	}

	moment, err := ical.FirstDateTime(property, time.UTC)
	if err != nil {
		return nil, err
	}

	return &moment, nil
}

func propertyText(property *vobject.Property) string {
	return property.String()
}

func components(nodes []vobject.Node) []*vobject.Component {
	found := make([]*vobject.Component, 0, len(nodes))
	for _, node := range nodes {
		if component, ok := node.(*vobject.Component); ok {
			found = append(found, component)
		}
	}

	return found
}
