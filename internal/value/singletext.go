package value

import "github.com/lewenbraun/vobject/internal/vobject"

const offsetMinuteDigits = 2

type singleText struct {
	Text
}

func (singleText) Delimiter(string) string {
	return noDelimiter
}

type UTCOffset struct {
	singleText
}

func (UTCOffset) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValueUTCOffset
}

type Time struct {
	singleText
}

func (Time) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValueTime
}
