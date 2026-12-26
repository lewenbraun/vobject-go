package vobject

import (
	"slices"

	"github.com/lewenbraun/vobject/internal/ascii"
)

func (p *Property) Parameters() []*Parameter {
	return slices.Clone(p.parameters)
}

func (p *Property) Parameter(name string) *Parameter {
	wanted := ascii.Upper(name)
	for _, parameter := range p.parameters {
		if parameter.name == wanted {
			return parameter
		}
	}

	return nil
}

func (p *Property) HasParameter(name string) bool {
	return p.Parameter(name) != nil
}

func (p *Property) AddParameter(name string, values []string) *Parameter {
	if existing := p.Parameter(name); existing != nil {
		existing.AddValues(values)

		return existing
	}

	parameter := NewParameter(p.root, name, values)
	p.parameters = append(p.parameters, parameter)

	return parameter
}

func (p *Property) AddListParameter(name string, values []string) *Parameter {
	if existing := p.Parameter(name); existing != nil {
		existing.AddListValues(values)

		return existing
	}

	parameter := NewListParameter(p.root, name, values)
	p.parameters = append(p.parameters, parameter)

	return parameter
}

func (p *Property) AddNamelessParameter(value string) *Parameter {
	guessed := GuessParameterName(value)
	if existing := p.Parameter(guessed); guessed != "" && existing != nil {
		existing.AddValues([]string{value})

		return existing
	}

	parameter := NewNamelessParameter(p.root, value)
	p.parameters = append(p.parameters, parameter)

	return parameter
}

func (p *Property) RemoveParameter(name string) {
	wanted := ascii.Upper(name)
	p.parameters = slices.DeleteFunc(p.parameters, func(candidate *Parameter) bool {
		return candidate.name == wanted
	})
}

func (p *Property) SetParameter(name string, values []string) *Parameter {
	parameter := NewParameter(p.root, name, values)
	index := slices.IndexFunc(p.parameters, func(candidate *Parameter) bool {
		return candidate.name == parameter.name
	})
	if index >= 0 {
		p.parameters[index] = parameter

		return parameter
	}

	p.parameters = append(p.parameters, parameter)

	return parameter
}
