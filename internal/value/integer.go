package value

import (
	"strconv"

	"github.com/lewenbraun/vobject/internal/coerce"
	"github.com/lewenbraun/vobject/internal/vobject"
)

type Integer int64

func (i Integer) Clone() vobject.Value {
	return i
}

func (i Integer) Parts() []string {
	return []string{strconv.FormatInt(int64(i), 10)}
}

type IntegerCodec struct{}

func (IntegerCodec) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValueInteger
}

func (IntegerCodec) Delimiter(string) string {
	return structuredDelimiter
}

func (IntegerCodec) DecodeRaw(property *vobject.Property, raw string) error {
	property.SetValue(Integer(coerce.ParseInt(raw)))

	return nil
}

func (IntegerCodec) EncodeRaw(property *vobject.Property) string {
	return firstPart(property)
}

func (IntegerCodec) AssignParts(property *vobject.Property, parts []string) {
	if len(parts) == 0 {
		property.SetValue(Integer(0))

		return
	}

	property.SetValue(Integer(coerce.ParseInt(parts[0])))
}
