package vobject

import (
	"slices"

	"github.com/lewenbraun/vobject/internal/names"
)

type serializationRank int

const (
	rankVersionProperty serializationRank = iota + 1
	rankProperty
	rankTimezoneComponent
	rankComponent
)

func sortedForSerialization(nodes []Node) []Node {
	ordered := slices.Clone(nodes)
	slices.SortStableFunc(ordered, func(left, right Node) int {
		return int(rankOf(left)) - int(rankOf(right))
	})

	return ordered
}

func rankOf(node Node) serializationRank {
	switch typed := node.(type) {
	case *Component:
		return componentRank(typed)
	case *Property:
		return propertyRank(typed)
	}

	return 0
}

func componentRank(component *Component) serializationRank {
	if component.name == names.VTimeZone {
		return rankTimezoneComponent
	}

	return rankComponent
}

func propertyRank(property *Property) serializationRank {
	if property.name == names.Version {
		return rankVersionProperty
	}

	return rankProperty
}
