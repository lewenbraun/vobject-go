package ical

import (
	"github.com/lewenbraun/vobject/internal/value"
	"github.com/lewenbraun/vobject/internal/vobject"
)

type CalAddress struct {
	value.Text
}

func (CalAddress) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValueCalAddress
}

func (CalAddress) Delimiter(string) string {
	return ""
}
