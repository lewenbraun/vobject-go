package ical

import (
	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/value"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	listDelimiter = ","
)

type DateTime struct {
	value.Passthrough
}

func NewDateTime() DateTime {
	return DateTime{Passthrough: value.NewPassthrough(listDelimiter)}
}

func (DateTime) ValueType(property *vobject.Property) vobject.ValueType {
	if HasTime(property) {
		return vobject.ValueDateTime
	}

	return vobject.ValueDate
}

func HasTime(property *vobject.Property) bool {
	valueType := property.Parameter(names.ParamValue)

	return valueType == nil || vobject.ValueType(ascii.Upper(valueType.Value())) != vobject.ValueDate
}

type Date struct {
	DateTime
}

func NewDate() Date {
	return Date{DateTime: NewDateTime()}
}

type DateTimeCodec interface {
	MarksDateTime()
}

func (DateTime) MarksDateTime() {}
