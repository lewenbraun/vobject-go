package vcard

import (
	"github.com/lewenbraun/vobject/internal/value"
	"github.com/lewenbraun/vobject/internal/vobject"
)

type TimeStamp struct {
	value.Text
}

func (TimeStamp) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValueTimeStamp
}

func (TimeStamp) Delimiter(string) string {
	return ""
}

type PhoneNumber struct {
	value.Text
}

func (PhoneNumber) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValuePhoneNumber
}

type LanguageTag struct {
	value.Passthrough
}

func NewLanguageTag() LanguageTag {
	return LanguageTag{Passthrough: value.NewPassthrough("")}
}

func (LanguageTag) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValueLanguageTag
}
