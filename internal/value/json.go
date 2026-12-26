package value

import (
	"strings"

	"github.com/lewenbraun/vobject/internal/mimedir"
	"github.com/lewenbraun/vobject/internal/vobject"
)

func partsAsJSON(property *vobject.Property) []any {
	if nested, ok := property.Value().(Nested); ok {
		return nestedAsJSON(nested)
	}

	values := []any{}
	for _, part := range property.Parts() {
		values = append(values, part)
	}

	return values
}

func nestedAsJSON(nested Nested) []any {
	values := []any{}
	for _, group := range nested {
		if len(group) == 1 {
			values = append(values, group[0])

			continue
		}

		values = append(values, AnyTexts(group))
	}

	return values
}

func AnyTexts(texts []string) []any {
	values := make([]any, 0, len(texts))
	for _, text := range texts {
		values = append(values, text)
	}

	return values
}

func AssignJSONParts(property *vobject.Property, values []any) {
	if len(values) == 1 {
		if group, isGroup := values[0].([]any); isGroup {
			assignGroup(property, group)

			return
		}
	}

	nested, hasGroup := nestedFromJSON(values)
	if hasGroup {
		property.SetValue(nested)

		return
	}

	property.AssignParts(nested.Parts())
}

func assignGroup(property *vobject.Property, group []any) {
	nested, hasGroup := nestedFromJSON(group)
	if hasGroup {
		property.SetValue(nested)

		return
	}

	property.AssignParts(nested.Parts())
}

func (Text) JSONValue(property *vobject.Property) ([]any, error) {
	if structuredPropertyNames[property.Name()] {
		return []any{partsAsJSON(property)}, nil
	}

	return partsAsJSON(property), nil
}

func (Text) AssignJSON(property *vobject.Property, values []any) {
	AssignJSONParts(property, values)
}

func (Unknown) JSONValue(property *vobject.Property) ([]any, error) {
	return []any{property.EncodeRaw()}, nil
}

func (Binary) JSONValue(property *vobject.Property) ([]any, error) {
	return []any{mimedir.EncodeBase64([]byte(firstPart(property)))}, nil
}

func (Binary) AssignJSON(property *vobject.Property, values []any) {
	decoded := []string{}
	for _, value := range values {
		raw, _ := mimedir.DecodeBase64Strict(vobject.JSONText(value))
		decoded = append(decoded, string(raw))
	}

	property.AssignParts(decoded)
}

func (BooleanCodec) JSONValue(property *vobject.Property) ([]any, error) {
	flag, _ := property.Value().(Boolean)

	return []any{bool(flag)}, nil
}

func (BooleanCodec) AssignJSON(property *vobject.Property, values []any) {
	if len(values) == 1 {
		if flag, isBool := values[0].(bool); isBool {
			property.SetValue(Boolean(flag))

			return
		}
	}

	property.AssignParts(TextsOf(values))
}

func (Float) JSONValue(property *vobject.Property) ([]any, error) {
	numbers, _ := property.Value().(Floats)
	values := make([]any, 0, len(numbers))
	for _, number := range numbers {
		values = append(values, number)
	}

	if property.Name() == geoPropertyName {
		return []any{values}, nil
	}

	return values, nil
}

func (IntegerCodec) JSONValue(property *vobject.Property) ([]any, error) {
	number, _ := property.Value().(Integer)

	return []any{int64(number)}, nil
}

func (UTCOffset) JSONValue(property *vobject.Property) ([]any, error) {
	values := []any{}
	for _, part := range property.Parts() {
		values = append(values, withOffsetColon(part))
	}

	return values, nil
}

func withOffsetColon(offset string) string {
	if len(offset) < offsetMinuteDigits {
		return ":" + offset
	}

	return offset[:len(offset)-offsetMinuteDigits] + ":" + offset[len(offset)-offsetMinuteDigits:]
}

func (UTCOffset) AssignJSON(property *vobject.Property, values []any) {
	AssignJSONParts(property, withoutColons(values))
}

func withoutColons(values []any) []any {
	stripped := make([]any, 0, len(values))
	for _, value := range values {
		stripped = append(stripped, strings.ReplaceAll(vobject.JSONText(value), ":", ""))
	}

	return stripped
}
