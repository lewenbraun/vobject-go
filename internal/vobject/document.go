package vobject

import "github.com/lewenbraun/vobject/internal/names"

type Factory interface {
	NewComponent(root *Document, name string) *Component
	NewProperty(root *Document, name, valueType string) *Property
}

type Document struct {
	Component
	family     Family
	cachedKind Kind
	factory    Factory
}

func NewDocument(family Family, factory Factory) *Document {
	document := &Document{family: family, factory: factory, cachedKind: KindUnknown}
	document.name = string(family)
	document.root = document

	return document
}

func (d *Document) Family() Family {
	return d.family
}

func (d *Document) Kind() Kind {
	if d.family == FamilyCalendar {
		return KindICalendar20
	}

	if d.cachedKind != KindUnknown {
		return d.cachedKind
	}

	d.cachedKind = cardKindForVersion(d.versionText())

	return d.cachedKind
}

func (d *Document) versionText() string {
	version := d.FirstProperty(names.Version)
	if version == nil {
		return ""
	}

	return version.String()
}

func (d *Document) CreateComponent(name string) *Component {
	return d.factory.NewComponent(d, name)
}

func (d *Document) CreateProperty(name, valueType string) *Property {
	return d.factory.NewProperty(d, name, valueType)
}
