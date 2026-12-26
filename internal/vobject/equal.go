package vobject

import (
	"reflect"
	"slices"
)

type SourceLineDropper interface {
	DropsSourceLine()
}

func (p *Property) Equal(other *Property) bool {
	sameShape := p.name == other.name && p.group == other.group && p.root == other.root &&
		reflect.TypeOf(p.codec) == reflect.TypeOf(other.codec)
	if !sameShape || p.selectionAccessed != other.selectionAccessed || !p.sameSourceLine(other) || !slices.Equal(p.Parts(), other.Parts()) {
		return false
	}

	return equalParameters(p.parameters, other.parameters)
}

func (p *Property) sameSourceLine(other *Property) bool {
	if _, drops := p.codec.(SourceLineDropper); drops {
		return true
	}

	return p.lineIndex == other.lineIndex
}

func equalParameters(left, right []*Parameter) bool {
	return slices.EqualFunc(left, right, func(first, second *Parameter) bool {
		return first.name == second.name && first.isNameless == second.isNameless &&
			slices.Equal(first.values, second.values)
	})
}
