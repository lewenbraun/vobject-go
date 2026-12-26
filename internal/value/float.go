package value

import (
	"slices"
	"strings"

	"github.com/lewenbraun/vobject/internal/coerce"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const geoPropertyName = "GEO"

type Floats []float64

func (f Floats) Clone() vobject.Value {
	return slices.Clone(f)
}

func (f Floats) Parts() []string {
	parts := make([]string, 0, len(f))
	for _, number := range f {
		parts = append(parts, coerce.FormatFloat(number))
	}

	return parts
}

type Float struct{}

func (Float) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValueFloat
}

func (Float) Delimiter(string) string {
	return structuredDelimiter
}

func (f Float) DecodeRaw(property *vobject.Property, raw string) error {
	f.AssignParts(property, strings.Split(raw, property.Delimiter()))

	return nil
}

func (Float) EncodeRaw(property *vobject.Property) string {
	return strings.Join(property.Parts(), property.Delimiter())
}

func (Float) AssignParts(property *vobject.Property, parts []string) {
	numbers := make(Floats, 0, len(parts))
	for _, part := range parts {
		numbers = append(numbers, coerce.ParseFloat(part))
	}

	property.SetValue(numbers)
}
