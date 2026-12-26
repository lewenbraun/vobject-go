package cardconvert

import (
	"github.com/lewenbraun/vobject/internal/datetime"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/schema"
	"github.com/lewenbraun/vobject/internal/value"
	"github.com/lewenbraun/vobject/internal/value/vcard"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	unsupportedInput  = "Only vCard 2.1, 3.0 and 4.0 are supported for the input data"
	unsupportedTarget = "You can only use vCard 3.0 or 4.0 for the target version"
	version30         = "3.0"
	version40         = "4.0"
)

var supportedInputs = map[vobject.Kind]bool{vobject.KindVCard21: true, vobject.KindVCard30: true, vobject.KindVCard40: true}

type converter struct {
	input  *vobject.Document
	output *vobject.Document
	target vobject.Kind
}

func Convert(input *vobject.Document, target vobject.Kind) (*vobject.Document, error) {
	if input.Kind() == target {
		return cloneDocument(input), nil
	}

	if !supportedInputs[input.Kind()] {
		return nil, vobject.NewFailure(unsupportedInput)
	}

	if target != vobject.KindVCard30 && target != vobject.KindVCard40 {
		return nil, vobject.NewFailure(unsupportedTarget)
	}

	work := &converter{input: input, output: newOutput(target), target: target}
	for _, child := range input.Children() {
		if property, ok := child.(*vobject.Property); ok {
			if err := conversionDateError(property, target); err != nil {
				return nil, err
			}

			work.property(property)
		}
	}

	return work.output, nil
}

func conversionDateError(property *vobject.Property, target vobject.Kind) error {
	if !isDateAndOrTime(property) {
		return nil
	}
	if target != vobject.KindVCard30 && property.Parameter(appleOmitYear) == nil {
		return nil
	}

	_, err := datetime.ParseCardDateTime(property.String())

	return err
}

func cloneDocument(input *vobject.Document) *vobject.Document {
	document := schema.Card.NewDocument()
	for _, child := range input.Clone().Children() {
		document.Add(child)
	}

	return document
}

func newOutput(target vobject.Kind) *vobject.Document {
	version := version30
	if target == vobject.KindVCard40 {
		version = version40
	}

	document := schema.Card.NewDocument()
	document.AddProperty(names.Version, version)
	document.AddProperty(names.ProdID, schema.ProductID)

	return document
}

func (c *converter) property(property *vobject.Property) {
	if property.Name() == names.Version || property.Name() == names.ProdID {
		return
	}

	parameters, valueType := splitValueType(property)
	if c.target != vobject.KindVCard30 && valueType == string(vobject.ValuePhoneNumber) {
		valueType = ""
	}

	converted := c.output.CreateProperty(property.Name(), valueType)
	converted.AssignParts(property.Parts())
	if _, isBoolean := converted.Codec().(value.BooleanCodec); isBoolean {
		converted.SetValue(value.Boolean(len(property.Parts()) > 0))
	}
	converted, parameters, keep := c.transform(property, converted, parameters)
	if !keep {
		return
	}

	converted.SetGroup(property.Group())
	c.parameters(converted, parameters)
	c.announceValueType(converted)
	c.output.Add(converted)
}

func splitValueType(property *vobject.Property) ([]*vobject.Parameter, string) {
	parameters := []*vobject.Parameter{}
	valueType := ""
	for _, parameter := range property.Parameters() {
		if parameter.Name() == names.ParamValue {
			valueType = parameter.Value()

			continue
		}

		parameters = append(parameters, parameter.Clone())
	}

	if valueType == "" {
		valueType = string(property.ValueType())
	}

	return parameters, valueType
}

func (c *converter) transform(source, converted *vobject.Property, parameters []*vobject.Parameter) (*vobject.Property, []*vobject.Parameter, bool) {
	if c.target == vobject.KindVCard30 {
		return c.transformTo30(source, converted, parameters)
	}

	return c.transformTo40(source, converted, parameters)
}

func (c *converter) announceValueType(converted *vobject.Property) {
	probe := c.output.CreateProperty(converted.Name(), "")
	if probe.ValueType() != converted.ValueType() {
		converted.SetParameter(names.ParamValue, []string{string(converted.ValueType())})
	}
}

func isDateAndOrTime(property *vobject.Property) bool {
	switch property.Codec().(type) {
	case vcard.DateAndOrTime, vcard.Date, vcard.DateTime:
		return true
	}

	return false
}

func isURI(property *vobject.Property) bool {
	_, ok := property.Codec().(value.URI)

	return ok
}

func isBinary(property *vobject.Property) bool {
	_, ok := property.Codec().(value.Binary)

	return ok
}

func removeParameter(parameters []*vobject.Parameter, name string) []*vobject.Parameter {
	kept := []*vobject.Parameter{}
	for _, parameter := range parameters {
		if parameter.Name() != name {
			kept = append(kept, parameter)
		}
	}

	return kept
}

func findParameter(parameters []*vobject.Parameter, name string) *vobject.Parameter {
	for _, parameter := range parameters {
		if parameter.Name() == name {
			return parameter
		}
	}

	return nil
}
