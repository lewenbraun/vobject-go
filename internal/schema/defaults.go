package schema

import (
	"github.com/lewenbraun/vobject/internal/clock"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/uid"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	ProductID         = "-//Sabre//Sabre VObject 5.0.0//EN"
	calendarVersion   = "2.0"
	cardVersion       = "4.0"
	gregorianCalendar = "GREGORIAN"
	generatedUIDPrefx = "sabre-vobject-"
	timestampLayout   = "20060102T150405Z"
)

type Default struct {
	Name  string
	Value string
}

func Defaults(component *vobject.Component) []Default {
	switch component.Name() {
	case names.VCalendar:
		return calendarDefaults()
	case names.VCard:
		return cardDefaults()
	case names.VEvent, names.VTodo, names.VJournal:
		return timestampedDefaults()
	}

	return []Default{}
}

func calendarDefaults() []Default {
	return []Default{
		{Name: names.Version, Value: calendarVersion},
		{Name: names.ProdID, Value: ProductID},
		{Name: names.CalScale, Value: gregorianCalendar},
	}
}

func cardDefaults() []Default {
	return []Default{
		{Name: names.Version, Value: cardVersion},
		{Name: names.ProdID, Value: ProductID},
		{Name: names.UID, Value: GeneratedUID()},
	}
}

func timestampedDefaults() []Default {
	return []Default{
		{Name: names.UID, Value: GeneratedUID()},
		{Name: names.DTStamp, Value: clock.NowUTC().Format(timestampLayout)},
	}
}

func GeneratedUID() string {
	return generatedUIDPrefx + uid.New()
}

func DefaultValue(component *vobject.Component, name string) (string, bool) {
	for _, candidate := range Defaults(component) {
		if candidate.Name == name {
			return candidate.Value, true
		}
	}

	return "", false
}
