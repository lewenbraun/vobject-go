package vobject

type Node interface {
	Name() string
	Serialize() string
	attachTo(parent *Component)
}
