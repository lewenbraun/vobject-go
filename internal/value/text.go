package value

import (
	"strings"

	"github.com/lewenbraun/vobject/internal/mimedir"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	structuredDelimiter   = ";"
	listDelimiter         = ","
	noDelimiter           = ""
	quotedPrintablePrefix = ";ENCODING=QUOTED-PRINTABLE:"
)

var structuredPropertyNames = map[string]bool{
	names.Name:          true,
	names.Address:       true,
	names.Organization:  true,
	names.Gender:        true,
	names.ClientPIDMap:  true,
	names.RequestStatus: true,
}

var minimumPartCounts = map[string]int{
	names.Name:    5,
	names.Address: 7,
}

type Text struct{}

func (Text) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValueText
}

func (Text) Delimiter(propertyName string) string {
	if structuredPropertyNames[propertyName] {
		return structuredDelimiter
	}

	return listDelimiter
}

func (t Text) DecodeRaw(property *vobject.Property, raw string) error {
	property.SetValue(vobject.Parts(mimedir.UnescapeValue(raw, property.Delimiter())))

	return nil
}

func (Text) DecodeQuotedPrintable(property *vobject.Property, raw string) {
	property.SetValue(vobject.Parts(splitUnescapedSemicolons(mimedir.DecodeQuotedPrintable(raw))))
}

func splitUnescapedSemicolons(text string) []string {
	parts := []string{}
	start := 0
	for index := range len(text) {
		if text[index] == ';' && (index == 0 || text[index-1] != '\\') {
			parts = append(parts, text[start:index])
			start = index + 1
		}
	}

	return append(parts, text[start:])
}

func (Text) EncodeRaw(property *vobject.Property) string {
	return strings.Join(encodedParts(property), property.Delimiter())
}

func encodedParts(property *vobject.Property) []string {
	nested, isNested := property.Value().(Nested)
	escaped := []string{}
	if isNested {
		escaped = nested.encoded()
	} else {
		for _, part := range property.Parts() {
			escaped = append(escaped, mimedir.EscapeText(part))
		}
	}

	for len(escaped) < minimumPartCounts[property.Name()] {
		escaped = append(escaped, "")
	}

	return escaped
}

func paddedParts(property *vobject.Property) []string {
	parts := property.Parts()
	for len(parts) < minimumPartCounts[property.Name()] {
		parts = append(parts, "")
	}

	return parts
}

func (Text) AssignParts(property *vobject.Property, parts []string) {
	property.SetValue(vobject.Parts(parts))
}

func (Text) SerializeLine(property *vobject.Property) (string, bool) {
	if property.Root().Kind() != vobject.KindVCard21 {
		return "", false
	}

	rawValue := legacyCardValue(property)
	prefix := property.QualifiedName() + legacyCardParameters(property)
	if strings.Contains(rawValue, "\n") {
		return mimedir.EncodeQuotedPrintableLine(prefix+quotedPrintablePrefix, rawValue), true
	}

	return mimedir.Fold(prefix + ":" + rawValue), true
}

func legacyCardValue(property *vobject.Property) string {
	parts := paddedParts(property)
	switch len(parts) {
	case 0:
		return ""
	case 1:
		return parts[0]
	}

	escaped := make([]string, 0, len(parts))
	for _, part := range parts {
		escaped = append(escaped, strings.ReplaceAll(part, ";", `\;`))
	}

	return strings.Join(escaped, structuredDelimiter)
}

func legacyCardParameters(property *vobject.Property) string {
	var builder strings.Builder
	for _, parameter := range property.Parameters() {
		if parameter.Value() == names.EncodingQuotedPrintable {
			continue
		}

		builder.WriteString(";" + parameter.Serialize())
	}

	return builder.String()
}
