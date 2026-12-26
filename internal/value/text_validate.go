package value

import (
	"strconv"

	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	minimumValuesPrefix = "The "
	minimumValuesMiddle = " property must have at least "
	minimumValuesSuffix = " values. It only has "
)

func (Text) DropsSourceLine() {}

func (Text) Validate(property *vobject.Property, options vobject.Options) []vobject.Problem {
	minimum, limited := minimumPartCounts[property.Name()]
	parts := property.Parts()
	if !limited || len(parts) >= minimum {
		return nil
	}

	message := minimumValuesPrefix + property.Name() + minimumValuesMiddle + strconv.Itoa(minimum) +
		minimumValuesSuffix + strconv.Itoa(len(parts))
	if options.Repair() {
		property.AssignParts(paddedParts(property))
	}

	return []vobject.Problem{{Level: options.FailureLevel(), Message: message, Node: property}}
}
