package vobject

import (
	"strings"

	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/mimedir"
)

const (
	parameterAssign    = "="
	parameterValueJoin = ","
	namelessValueJoin  = ";"
)

type Parameter struct {
	name       string
	values     []string
	isNameless bool
	isList     bool
	root       *Document
}

func NewParameter(root *Document, name string, values []string) *Parameter {
	return &Parameter{name: ascii.Upper(name), values: values, isList: len(values) > 1, root: root}
}

func NewListParameter(root *Document, name string, values []string) *Parameter {
	return &Parameter{name: ascii.Upper(name), values: values, isList: true, root: root}
}

func NewNamelessParameter(root *Document, value string) *Parameter {
	guessed := GuessParameterName(value)
	if guessed == "" {
		return &Parameter{name: ascii.Upper(value), isNameless: true, root: root}
	}

	return &Parameter{name: guessed, values: []string{value}, isNameless: true, root: root}
}

func (p *Parameter) Name() string {
	return p.name
}

func (p *Parameter) IsNameless() bool {
	return p.isNameless
}

func (p *Parameter) IsList() bool {
	return p.isList
}

func (p *Parameter) Parts() []string {
	if p.values == nil {
		return []string{}
	}

	return p.values
}

func (p *Parameter) Value() string {
	return strings.Join(p.values, parameterValueJoin)
}

func (p *Parameter) SetParts(values []string) {
	p.values = values
	p.isList = true
}

func (p *Parameter) AddValues(values []string) {
	if len(p.values) == 0 && !p.isList {
		p.values = values
		p.isList = len(values) > 1

		return
	}

	p.AddListValues(values)
}

func (p *Parameter) AddListValues(values []string) {
	p.values = append(p.values, values...)
	p.isList = true
}

func (p *Parameter) Has(value string) bool {
	wanted := ascii.Lower(value)
	for _, candidate := range p.values {
		if ascii.Lower(candidate) == wanted {
			return true
		}
	}

	return false
}

func (p *Parameter) Serialize() string {
	values := p.Parts()
	if len(values) == 0 {
		return p.name + parameterAssign
	}

	if p.isNameless && p.root.Kind() == KindVCard21 {
		return strings.Join(values, namelessValueJoin)
	}

	return p.name + parameterAssign + joinQuoted(values)
}

func joinQuoted(values []string) string {
	quoted := make([]string, 0, len(values))
	for _, value := range values {
		quoted = append(quoted, quoteIfNeeded(value))
	}

	return strings.Join(quoted, parameterValueJoin)
}

func quoteIfNeeded(value string) string {
	if mimedir.NeedsParameterQuoting(value) {
		return mimedir.QuoteParameter(value)
	}

	return value
}
