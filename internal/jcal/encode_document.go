package jcal

import (
	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/value"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const groupKey = "group"

func Tree(document *vobject.Document) (any, error) {
	if document.Family() == vobject.FamilyCard {
		return cardTree(document)
	}

	return componentTree(&document.Component)
}

func cardTree(document *vobject.Document) ([]any, error) {
	properties := []any{}
	for _, child := range document.Children() {
		encoded, err := childTree(child)
		if err != nil {
			return nil, err
		}

		properties = append(properties, encoded)
	}

	return []any{ascii.Lower(document.Name()), properties}, nil
}

func componentTree(component *vobject.Component) ([]any, error) {
	properties, components := []any{}, []any{}
	for _, child := range component.Children() {
		encoded, err := childTree(child)
		if err != nil {
			return nil, err
		}

		if _, isComponent := child.(*vobject.Component); isComponent {
			components = append(components, encoded)

			continue
		}

		properties = append(properties, encoded)
	}

	return []any{ascii.Lower(component.Name()), properties, components}, nil
}

func childTree(child vobject.Node) (any, error) {
	switch typed := child.(type) {
	case *vobject.Component:
		return componentTree(typed)
	case *vobject.Property:
		return propertyTree(typed)
	}

	return nil, nil
}

func propertyTree(property *vobject.Property) ([]any, error) {
	values, err := propertyValues(property)
	if err != nil {
		return nil, err
	}

	encoded := []any{ascii.Lower(property.Name()), parameterTree(property), ascii.Lower(string(property.ValueType()))}

	return append(encoded, values...), nil
}

func propertyValues(property *vobject.Property) ([]any, error) {
	if valuer, ok := property.Codec().(vobject.JSONValuer); ok {
		return valuer.JSONValue(property)
	}

	values := []any{}
	for _, part := range property.Parts() {
		values = append(values, part)
	}

	return values, nil
}

func parameterTree(property *vobject.Property) *vobject.JSONObject {
	object := vobject.NewJSONObject()
	for _, parameter := range property.Parameters() {
		if parameter.Name() == names.ParamValue {
			continue
		}

		object.Set(ascii.Lower(parameter.Name()), parameterValue(parameter))
	}

	if property.Group() != "" {
		object.Set(groupKey, property.Group())
	}

	return object
}

func parameterValue(parameter *vobject.Parameter) any {
	values := parameter.Parts()
	switch {
	case parameter.IsList():
		return value.AnyTexts(values)
	case len(values) == 0:
		return nil
	}

	return values[0]
}
