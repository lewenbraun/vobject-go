package ical

import (
	"github.com/lewenbraun/vobject/internal/value"
	"github.com/lewenbraun/vobject/internal/vobject"
)

type Duration struct {
	value.Passthrough
}

func NewDuration() Duration {
	return Duration{Passthrough: value.NewPassthrough(listDelimiter)}
}

func (Duration) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValueDuration
}

type Period struct {
	value.Passthrough
}

func NewPeriod() Period {
	return Period{Passthrough: value.NewPassthrough(listDelimiter)}
}

func (Period) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValuePeriod
}
