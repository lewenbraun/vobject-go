package vcard

import (
	"github.com/lewenbraun/vobject/internal/datetime"
	"github.com/lewenbraun/vobject/internal/value"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	dashSeparator  = "-"
	colonSeparator = ":"
	timeMarker     = "T"
	utcMarker      = "Z"
)

func (DateAndOrTime) JSONValue(property *vobject.Property) ([]any, error) {
	parts, err := datetime.ParseCardDateTime(property.String())
	if err != nil {
		return nil, err
	}

	return []any{jsonDatePart(parts) + jsonTimePart(parts)}, nil
}

func jsonDatePart(parts datetime.CardParts) string {
	text := ""
	switch {
	case parts.Year != "":
		text += parts.Year
		if parts.Month != "" {
			text += dashSeparator
		}
	case parts.Month != "" || parts.Date != "":
		text += dashSeparator + dashSeparator
	}

	switch {
	case parts.Month != "":
		text += parts.Month
		if parts.Date != "" {
			text += dashSeparator
		}
	case parts.Date != "":
		text += dashSeparator
	}

	return text + parts.Date
}

func jsonTimePart(parts datetime.CardParts) string {
	if !parts.HasTime() {
		return ""
	}

	text := timeMarker
	switch {
	case parts.Hour != "":
		text += parts.Hour
		if parts.Minute != "" {
			text += colonSeparator
		}
	default:
		text += dashSeparator
	}

	switch {
	case parts.Minute != "":
		text += parts.Minute
		if parts.Second != "" {
			text += colonSeparator
		}
	case parts.Second != "":
		text += dashSeparator
	}

	return text + parts.Second + parts.Timezone
}

func (TimeStamp) JSONValue(property *vobject.Property) ([]any, error) {
	parts, err := datetime.ParseCardDateTime(property.String())
	if err != nil {
		return nil, err
	}

	text := parts.Year + dashSeparator + parts.Month + dashSeparator + parts.Date + timeMarker +
		parts.Hour + colonSeparator + parts.Minute + colonSeparator + parts.Second + parts.Timezone

	return []any{text}, nil
}

func (DateAndOrTime) AssignJSON(property *vobject.Property, values []any) {
	value.AssignJSONParts(property, values)
}
