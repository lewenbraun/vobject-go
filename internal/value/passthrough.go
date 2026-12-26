package value

import (
	"strings"

	"github.com/lewenbraun/vobject/internal/vobject"
)

type Passthrough struct {
	delimiter string
}

func NewPassthrough(delimiter string) Passthrough {
	return Passthrough{delimiter: delimiter}
}

func (p Passthrough) Delimiter(string) string {
	return p.delimiter
}

func (p Passthrough) DecodeRaw(property *vobject.Property, raw string) error {
	if p.delimiter == noDelimiter {
		property.SetValue(vobject.Parts{raw})

		return nil
	}

	property.SetValue(vobject.Parts(strings.Split(raw, p.delimiter)))

	return nil
}

func (p Passthrough) EncodeRaw(property *vobject.Property) string {
	return strings.Join(property.Parts(), p.delimiter)
}

func (Passthrough) AssignParts(property *vobject.Property, parts []string) {
	property.SetValue(vobject.Parts(parts))
}
