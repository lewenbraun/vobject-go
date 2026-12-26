package ical

import (
	"time"

	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	dateLayout     = "20060102"
	dateTimeLayout = "20060102T150405"
	utcLayout      = "20060102T150405Z"
)

var utcZoneNames = map[string]bool{"UTC": true, "GMT": true, "Z": true, "+00:00": true}

func SetDateTimes(property *vobject.Property, moments []time.Time, floating bool) {
	if !HasTime(property) {
		property.SetValue(vobject.Parts(formatAll(moments, dateLayout)))
		property.RemoveParameter(names.ParamTZID)

		return
	}

	if floating {
		property.SetValue(vobject.Parts(formatAll(moments, dateTimeLayout)))
		property.RemoveParameter(names.ParamTZID)

		return
	}

	property.SetValue(vobject.Parts(formatZoned(property, moments)))
}

func formatAll(moments []time.Time, layout string) []string {
	values := make([]string, 0, len(moments))
	for _, moment := range moments {
		values = append(values, moment.Format(layout))
	}

	return values
}

func formatZoned(property *vobject.Property, moments []time.Time) []string {
	if len(moments) == 0 {
		return []string{}
	}

	zone := moments[0].Location()
	isUTC := utcZoneNames[zone.String()]
	if isUTC {
		property.RemoveParameter(names.ParamTZID)

		return formatAll(inZone(moments, zone), utcLayout)
	}

	property.SetParameter(names.ParamTZID, []string{zone.String()})

	return formatAll(inZone(moments, zone), dateTimeLayout)
}

func inZone(moments []time.Time, zone *time.Location) []time.Time {
	converted := make([]time.Time, 0, len(moments))
	for _, moment := range moments {
		converted = append(converted, moment.In(zone))
	}

	return converted
}

func (DateTime) RefreshAfterValueParameter(property *vobject.Property) {
	moments, err := DateTimes(property, nil)
	if err != nil {
		return
	}

	SetDateTimes(property, moments, false)
}
