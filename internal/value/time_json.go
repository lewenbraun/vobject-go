package value

import (
	"regexp"
	"strings"

	"github.com/lewenbraun/vobject/internal/datetime"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	dashSeparator  = "-"
	colonSeparator = ":"
	utcMarker      = "Z"
)

var trailingOffsetDigits = regexp.MustCompile(`([0-9]{2})([0-9]{2})$`)

func (Time) JSONValue(property *vobject.Property) ([]any, error) {
	parts, err := datetime.ParseCardTime(property.String())
	if err != nil {
		return nil, err
	}

	return []any{jsonTimeOnly(parts)}, nil
}

func jsonTimeOnly(parts datetime.CardParts) string {
	text := ""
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

	return text + parts.Second + jsonTimezone(parts.Timezone)
}

func jsonTimezone(zone string) string {
	if zone == "" || zone == utcMarker {
		return zone
	}

	return trailingOffsetDigits.ReplaceAllString(zone, "$1:$2")
}

func (Time) AssignJSON(property *vobject.Property, values []any) {
	stripped := make([]any, 0, len(values))
	for _, item := range values {
		stripped = append(stripped, strings.ReplaceAll(vobject.JSONText(item), colonSeparator, ""))
	}

	AssignJSONParts(property, stripped)
}
