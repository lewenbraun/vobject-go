package value

import "github.com/lewenbraun/vobject/internal/vobject"

type Unknown struct {
	Text
}

func (Unknown) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValueUnknown
}
