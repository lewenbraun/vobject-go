package vobject

import "slices"

func (c *Component) Clone() *Component {
	copied := &Component{name: c.name, root: c.root}
	for _, child := range c.children.all() {
		copied.Add(cloneNode(child))
	}

	return copied
}

func cloneNode(node Node) Node {
	switch typed := node.(type) {
	case *Component:
		return typed.Clone()
	case *Property:
		return typed.Clone()
	}

	return node
}

func (p *Property) Clone() *Property {
	copied := &Property{
		name:       p.name,
		group:      p.group,
		root:       p.root,
		parameters: make([]*Parameter, 0, len(p.parameters)),
		codec:      p.codec,
		lineIndex:  p.lineIndex,
	}
	for _, parameter := range p.parameters {
		copied.parameters = append(copied.parameters, parameter.Clone())
	}

	if p.value != nil {
		copied.value = p.value.Clone()
	}

	return copied
}

func (p *Parameter) Clone() *Parameter {
	return &Parameter{name: p.name, values: slices.Clone(p.values), isNameless: p.isNameless, isList: p.isList, root: p.root}
}
