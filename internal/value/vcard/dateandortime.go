package vcard

import (
	"github.com/lewenbraun/vobject/internal/value"
	"github.com/lewenbraun/vobject/internal/vobject"
)

type DateAndOrTime struct {
	value.Passthrough
}

func NewDateAndOrTime() DateAndOrTime {
	return DateAndOrTime{Passthrough: value.NewPassthrough("")}
}

func (DateAndOrTime) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValueDateAndOrTime
}

func (DateAndOrTime) AssignParts(property *vobject.Property, parts []string) {
	if len(parts) == 0 {
		property.SetValue(vobject.Parts{})

		return
	}

	property.SetValue(vobject.Parts{parts[0]})
}

type Date struct {
	DateAndOrTime
}

func NewDate() Date {
	return Date{DateAndOrTime: NewDateAndOrTime()}
}

func (Date) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValueDate
}

type DateTime struct {
	DateAndOrTime
}

func NewDateTime() DateTime {
	return DateTime{DateAndOrTime: NewDateAndOrTime()}
}

func (DateTime) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValueDateTime
}
