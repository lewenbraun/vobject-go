package value

import (
	"github.com/lewenbraun/vobject/internal/mimedir"
	"github.com/lewenbraun/vobject/internal/vobject"
)

type FlatText struct {
	Text
}

func (FlatText) Delimiter(string) string {
	return listDelimiter
}

func (FlatText) DecodeQuotedPrintable(property *vobject.Property, raw string) {
	property.SetValue(vobject.Parts{mimedir.DecodeQuotedPrintable(raw)})
}
