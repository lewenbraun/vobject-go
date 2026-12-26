package ical

import (
	"strings"
	"time"

	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/coerce"
	"github.com/lewenbraun/vobject/internal/datetime"
	"github.com/lewenbraun/vobject/internal/value"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	jsonDateLayout     = "2006-01-02"
	jsonDateTimeLayout = "2006-01-02T15:04:05"
	periodSeparator    = "/"
	partUntil          = "UNTIL"
	partCount          = "COUNT"
)

var jsonUTCZoneNames = map[string]bool{"UTC": true, "GMT": true, "Z": true}

func (DateTime) JSONValue(property *vobject.Property) ([]any, error) {
	moments, err := DateTimes(property, nil)
	if err != nil {
		return nil, err
	}

	hasTime := HasTime(property)
	isUTC := len(moments) > 0 && !IsFloating(property) && jsonUTCZoneNames[moments[0].Location().String()]
	values := []any{}
	for _, moment := range moments {
		values = append(values, jsonMoment(moment, hasTime, isUTC))
	}

	return values, nil
}

func jsonMoment(moment time.Time, hasTime, isUTC bool) string {
	if !hasTime {
		return moment.Format(jsonDateLayout)
	}

	if isUTC {
		return moment.Format(jsonDateTimeLayout) + utcMarker
	}

	return moment.Format(jsonDateTimeLayout)
}

func (DateTime) AssignJSON(property *vobject.Property, values []any) {
	property.AssignParts(compactDates(values))
}

func compactDates(values []any) []string {
	parts := make([]string, 0, len(values))
	for _, item := range values {
		parts = append(parts, strings.NewReplacer(":", "", "-", "").Replace(vobject.JSONText(item)))
	}

	return parts
}

func (Period) JSONValue(property *vobject.Property) ([]any, error) {
	values := []any{}
	for _, part := range property.Parts() {
		start, end, _ := strings.Cut(part, periodSeparator)
		pair, err := jsonPeriod(start, end)
		if err != nil {
			return nil, err
		}

		values = append(values, pair)
	}

	return values, nil
}

func jsonPeriod(start, end string) ([]any, error) {
	startMoment, err := datetime.ParseDateTime(start, nil)
	if err != nil {
		return nil, err
	}

	startText := startMoment.Format(jsonDateTimeLayout) + utcSuffixOf(start)
	if strings.HasPrefix(end, "P") {
		return []any{startText, end}, nil
	}

	endMoment, err := datetime.ParseDateTime(end, nil)
	if err != nil {
		return nil, err
	}

	return []any{startText, endMoment.Format(jsonDateTimeLayout) + utcSuffixOf(end)}, nil
}

func utcSuffixOf(text string) string {
	if strings.HasSuffix(text, utcMarker) {
		return utcMarker
	}

	return ""
}

func (Period) AssignJSON(property *vobject.Property, values []any) {
	joined := []any{}
	for _, item := range values {
		pair, _ := item.([]any)
		texts := make([]string, 0, len(pair))
		for _, piece := range pair {
			texts = append(texts, vobject.JSONText(piece))
		}

		joined = append(joined, strings.Join(texts, periodSeparator))
	}

	property.AssignParts(compactDates(joined))
}

func (Recur) JSONValue(property *vobject.Property) ([]any, error) {
	rule, _ := property.Value().(Rule)
	if len(rule) == 0 {
		return []any{[]any{}}, nil
	}

	object := vobject.NewJSONObject()
	for _, part := range rule {
		converted, err := jsonRulePart(property, part)
		if err != nil {
			return nil, err
		}

		object.Set(ascii.Lower(part.Name), converted)
	}

	return []any{object}, nil
}

func jsonRulePart(property *vobject.Property, part RulePart) (any, error) {
	switch part.Name {
	case partUntil:
		return jsonUntil(property, strings.Join(part.Values, recurValueSeparator))
	case partCount:
		return coerce.ParseInt(strings.Join(part.Values, recurValueSeparator)), nil
	}

	if len(part.Values) == 1 {
		return part.Values[0], nil
	}

	return value.AnyTexts(part.Values), nil
}

func jsonUntil(property *vobject.Property, text string) (any, error) {
	until := property.Root().CreateProperty(partUntil, "")
	if err := NewDateTime().DecodeRaw(until, text); err != nil {
		return nil, err
	}

	values, err := NewDateTime().JSONValue(until)
	if err != nil || len(values) == 0 {
		return nil, err
	}

	return values[0], nil
}

func (Recur) AssignJSON(property *vobject.Property, values []any) {
	rule := Rule{}
	if len(values) == 1 {
		if object, isObject := values[0].(*vobject.JSONObject); isObject {
			for _, key := range object.Keys {
				rule = rule.withPart(ascii.Upper(key), ruleValuesFromJSON(key, object.Values[key]))
			}
		}
	}

	property.SetValue(rule)
}

func ruleValuesFromJSON(key string, raw any) []string {
	if list, isList := raw.([]any); isList {
		texts := make([]string, 0, len(list))
		for _, item := range list {
			texts = append(texts, ascii.Upper(vobject.JSONText(item)))
		}

		return texts
	}

	text := ascii.Upper(vobject.JSONText(raw))
	if key == "until" {
		text = strings.NewReplacer(":", "", "-", "").Replace(text)
	}

	return strings.Split(text, recurValueSeparator)
}
