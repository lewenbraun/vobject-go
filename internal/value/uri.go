package value

import (
	"strings"

	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/vobject"
)

type URI struct {
	Text
}

func (URI) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValueURI
}

func (URI) Delimiter(string) string {
	return noDelimiter
}

func (URI) SerializedParameters(property *vobject.Property) []*vobject.Parameter {
	parameters := property.Parameters()
	announcesValueType := property.Name() == names.URL || property.Name() == names.Photo
	if announcesValueType && !property.HasParameter(names.ParamValue) {
		parameters = append(parameters, vobject.NewParameter(property.Root(), names.ParamValue, []string{string(vobject.ValueURI)}))
	}

	return parameters
}

func (URI) DecodeRaw(property *vobject.Property, raw string) error {
	if property.Name() == names.URL {
		property.SetValue(vobject.Parts{unescapeURLColons(raw)})

		return nil
	}

	property.SetValue(vobject.Parts{strings.ReplaceAll(raw, `\,`, ",")})

	return nil
}

func unescapeURLColons(raw string) string {
	var builder strings.Builder
	position := 0
	for position < len(raw) {
		replacement, width := urlEscapeAt(raw, position)
		builder.WriteString(replacement)
		position += width
	}

	return builder.String()
}

func urlEscapeAt(raw string, position int) (string, int) {
	if raw[position] != '\\' || position+1 >= len(raw) {
		return raw[position : position+1], 1
	}

	switch raw[position+1] {
	case ':':
		return ":", 2
	case '\\':
		return `\\`, 2
	}

	return `\`, 1
}

func (URI) EncodeRaw(property *vobject.Property) string {
	return strings.ReplaceAll(firstPart(property), ",", `\,`)
}

func firstPart(property *vobject.Property) string {
	parts := property.Parts()
	if len(parts) == 0 {
		return ""
	}

	return parts[0]
}
