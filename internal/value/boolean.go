package value

import (
	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	booleanTrue  = "TRUE"
	booleanFalse = "FALSE"
)

type Boolean bool

func (b Boolean) Clone() vobject.Value {
	return b
}

func (b Boolean) Parts() []string {
	if b {
		return []string{"1"}
	}

	return []string{""}
}

type BooleanCodec struct{}

func (BooleanCodec) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValueBoolean
}

func (BooleanCodec) Delimiter(string) string {
	return structuredDelimiter
}

func (BooleanCodec) DecodeRaw(property *vobject.Property, raw string) error {
	property.SetValue(Boolean(ascii.Upper(raw) == booleanTrue))

	return nil
}

func (BooleanCodec) EncodeRaw(property *vobject.Property) string {
	if flag, ok := property.Value().(Boolean); ok && bool(flag) {
		return booleanTrue
	}

	return booleanFalse
}

func (BooleanCodec) AssignParts(property *vobject.Property, parts []string) {
	property.SetValue(Boolean(len(parts) > 0 && parts[0] != "" && parts[0] != "0"))
}
