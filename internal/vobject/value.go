package vobject

import "slices"

type Value interface {
	Parts() []string
	Clone() Value
}

type Parts []string

func (p Parts) Parts() []string {
	return p
}

func (p Parts) Clone() Value {
	return slices.Clone(p)
}
