package vcard

import (
	"github.com/lewenbraun/vobject/internal/datetime"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	notCorrectPrefix = "The supplied value ("
	notCorrectSuffix = ") is not a correct DATE-AND-OR-TIME property"
)

func (DateAndOrTime) Validate(property *vobject.Property, _ vobject.Options) []vobject.Problem {
	value := property.String()
	if _, err := datetime.ParseCardDateTime(value); err != nil {
		return []vobject.Problem{{Level: vobject.LevelError, Message: notCorrectPrefix + value + notCorrectSuffix, Node: property}}
	}

	return nil
}
