package vobject

import (
	"strings"

	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/mimedir"
)

const (
	parameterSeparator = ";"
	valueSeparator     = ":"
)

type Property struct {
	name              string
	group             string
	root              *Document
	parent            *Component
	parameters        []*Parameter
	value             Value
	codec             Codec
	lineIndex         int
	selectionAccessed bool
}

func NewProperty(root *Document, name, group string, codec Codec) *Property {
	return &Property{
		name:       ascii.Upper(name),
		group:      group,
		root:       root,
		parameters: []*Parameter{},
		codec:      codec,
	}
}

func (p *Property) Name() string {
	return p.name
}

func (p *Property) Rename(name string) {
	p.name = name
}

func (p *Property) Codec() Codec {
	return p.codec
}

func (p *Property) SetGroup(group string) {
	p.group = group
}

func (p *Property) Group() string {
	return p.group
}

func (p *Property) Root() *Document {
	return p.root
}

func (p *Property) Parent() *Component {
	return p.parent
}

func (p *Property) attachTo(parent *Component) {
	p.parent = parent
}

func (p *Property) SetLineIndex(lineIndex int) {
	p.lineIndex = lineIndex
}

// MarkSelectionAccessed records the reference's property selection iterator state.
func (p *Property) MarkSelectionAccessed() {
	p.selectionAccessed = true
}

func (p *Property) Delimiter() string {
	return p.codec.Delimiter(p.name)
}

func (p *Property) ValueType() ValueType {
	return p.codec.ValueType(p)
}

func (p *Property) Value() Value {
	return p.value
}

func (p *Property) SetValue(value Value) {
	p.value = value
}

func (p *Property) Parts() []string {
	if p.value == nil {
		return []string{}
	}

	return p.value.Parts()
}

func (p *Property) AssignParts(parts []string) {
	p.codec.AssignParts(p, parts)
}

func (p *Property) String() string {
	parts := p.Parts()
	switch len(parts) {
	case 0:
		return ""
	case 1:
		return parts[0]
	}

	return p.EncodeRaw()
}

func (p *Property) DecodeRaw(raw string) error {
	return p.codec.DecodeRaw(p, raw)
}

func (p *Property) EncodeRaw() string {
	return p.codec.EncodeRaw(p)
}

func (p *Property) DecodeQuotedPrintable(raw string) {
	if decoder, ok := p.codec.(QuotedPrintableDecoder); ok {
		decoder.DecodeQuotedPrintable(p, raw)

		return
	}

	p.SetValue(Parts{raw})
}

func (p *Property) Serialize() string {
	if serializer, ok := p.codec.(LineSerializer); ok {
		if line, done := serializer.SerializeLine(p); done {
			return line
		}
	}

	return mimedir.Fold(p.QualifiedName() + p.serializeParameters() + valueSeparator + p.EncodeRaw())
}

func (p *Property) QualifiedName() string {
	if p.group != "" {
		return p.group + groupSeparator + p.name
	}

	return p.name
}

func (p *Property) serializeParameters() string {
	var builder strings.Builder
	for _, parameter := range p.SerializedParameters() {
		builder.WriteString(parameterSeparator + parameter.Serialize())
	}

	return builder.String()
}

func (p *Property) SerializedParameters() []*Parameter {
	if lister, ok := p.codec.(ParameterLister); ok {
		return lister.SerializedParameters(p)
	}

	return p.Parameters()
}
