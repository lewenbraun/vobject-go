package ical

import (
	"strings"
	"time"

	"github.com/lewenbraun/vobject/internal/datetime"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/timezone"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	notCorrectPrefix = "The supplied value ("
	notCorrectMiddle = ") is not a correct "
	utcMarker        = "Z"
)

func IsFloating(property *vobject.Property) bool {
	if !HasTime(property) {
		return true
	}

	return !property.HasParameter(names.ParamTZID) && !strings.Contains(property.String(), utcMarker)
}

func DateTimes(property *vobject.Property, fallback *time.Location) ([]time.Time, error) {
	location := fallback
	if tzid := property.Parameter(names.ParamTZID); tzid != nil && tzid.Value() != "" {
		location = timezone.Find(tzid.Value(), &property.Root().Component)
	}

	moments := []time.Time{}
	for _, part := range property.Parts() {
		moment, _, err := datetime.Parse(part, location)
		if err != nil {
			return nil, err
		}

		moments = append(moments, moment)
	}

	return moments, nil
}

func FirstDateTime(property *vobject.Property, fallback *time.Location) (time.Time, error) {
	moments, err := DateTimes(property, fallback)
	if err != nil || len(moments) == 0 {
		return time.Time{}, err
	}

	return moments[0], nil
}

func (DateTime) Validate(property *vobject.Property, _ vobject.Options) []vobject.Problem {
	valueType := property.ValueType()
	for _, part := range property.Parts() {
		if parseByType(part, valueType) != nil {
			return []vobject.Problem{{
				Level:   vobject.LevelError,
				Message: notCorrectPrefix + part + notCorrectMiddle + string(valueType),
				Node:    property,
			}}
		}
	}

	return nil
}

var parsersByType = map[vobject.ValueType]func(string) error{
	vobject.ValueDate:     func(part string) error { _, err := datetime.ParseDate(part, nil); return err },
	vobject.ValueDateTime: func(part string) error { _, err := datetime.ParseDateTime(part, nil); return err },
}

func parseByType(part string, valueType vobject.ValueType) error {
	parser, known := parsersByType[valueType]
	if !known {
		return nil
	}

	return parser(part)
}
