package value

import (
	"slices"

	"github.com/lewenbraun/vobject/internal/mimedir"
	"github.com/lewenbraun/vobject/internal/vobject"
)

type Bytes []byte

func (b Bytes) Clone() vobject.Value {
	return slices.Clone(b)
}

func (b Bytes) Parts() []string {
	return []string{string(b)}
}

type Binary struct{}

func (Binary) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValueBinary
}

func (Binary) Delimiter(string) string {
	return noDelimiter
}

func (Binary) DecodeRaw(property *vobject.Property, raw string) error {
	decoded, _ := mimedir.DecodeBase64Strict(raw)
	property.SetValue(Bytes(decoded))

	return nil
}

func (Binary) EncodeRaw(property *vobject.Property) string {
	return mimedir.EncodeBase64([]byte(firstPart(property)))
}

func (Binary) AssignParts(property *vobject.Property, parts []string) {
	if len(parts) == 0 {
		property.SetValue(Bytes{})

		return
	}

	property.SetValue(Bytes(parts[0]))
}
