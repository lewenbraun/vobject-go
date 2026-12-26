package jcal

import (
	"reflect"

	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/schema"
	"github.com/lewenbraun/vobject/internal/value"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	rootCalendar       = "vcalendar"
	rootCard           = "vcard"
	unsupportedRootMsg = "The root component must either be a vcalendar, or a vcard"
	propertyMinimum    = 3
)

func Document(tree any) (*vobject.Document, error) {
	root, _ := tree.([]any)
	registry, err := registryFor(root)
	if err != nil {
		return nil, err
	}

	document := registry.NewDocument()
	if err := fillComponent(document, &document.Component, root); err != nil {
		return nil, err
	}

	return document, nil
}

func registryFor(root []any) (*schema.Registry, error) {
	if len(root) == 0 {
		return nil, vobject.NewParseError(unsupportedRootMsg)
	}

	switch vobject.JSONText(root[0]) {
	case rootCalendar:
		return schema.Calendar, nil
	case rootCard:
		return schema.Card, nil
	}

	return nil, vobject.NewParseError(unsupportedRootMsg)
}

func fillComponent(document *vobject.Document, component *vobject.Component, tree []any) error {
	properties := listAt(tree, 1)
	for _, item := range properties {
		property, err := decodeProperty(document, item)
		if err != nil {
			return err
		}

		component.Add(property)
	}

	children := listAt(tree, 2)
	for _, item := range children {
		child, err := decodeComponent(document, item)
		if err != nil {
			return err
		}

		component.Add(child)
	}

	return nil
}

func listAt(tree []any, index int) []any {
	if index >= len(tree) {
		return nil
	}

	list, _ := tree[index].([]any)

	return list
}

func decodeComponent(document *vobject.Document, item any) (*vobject.Component, error) {
	tree, _ := item.([]any)
	if len(tree) == 0 {
		return nil, vobject.NewParseError(unsupportedRootMsg)
	}

	component := document.CreateComponent(vobject.JSONText(tree[0]))

	return component, fillComponent(document, component, tree)
}

func decodeProperty(document *vobject.Document, item any) (*vobject.Property, error) {
	tree, _ := item.([]any)
	if len(tree) < propertyMinimum {
		return nil, vobject.NewParseError(unsupportedRootMsg)
	}

	name := ascii.Upper(vobject.JSONText(tree[0]))
	parameters, _ := tree[1].(*vobject.JSONObject)
	valueType := ascii.Upper(vobject.JSONText(tree[2]))
	defaultCodec := document.CreateProperty(name, "").Codec()
	qualifiedName := name
	if parameters != nil {
		if group, hasGroup := parameters.Get(groupKey); hasGroup {
			qualifiedName = vobject.JSONText(group) + "." + name
			parameters.Delete(groupKey)
		}
	}

	property := document.CreateProperty(qualifiedName, valueType)
	attachParameters(property, parameters)
	assignValues(property, tree[propertyMinimum:])
	if !sameCodecFamily(defaultCodec, property.Codec()) {
		setValueParameter(property, valueType)
	}

	return property, nil
}

func attachParameters(property *vobject.Property, parameters *vobject.JSONObject) {
	if parameters == nil {
		return
	}

	for _, key := range parameters.Keys {
		attachParameter(property, key, parameters.Values[key])
	}
}

func attachParameter(property *vobject.Property, key string, raw any) {
	if list, isList := raw.([]any); isList {
		property.AddListParameter(key, value.TextsOf(list))

		return
	}

	if raw == nil {
		property.AddParameter(key, nil)

		return
	}

	property.AddParameter(key, []string{vobject.JSONText(raw)})
}

func assignValues(property *vobject.Property, values []any) {
	if assigner, ok := property.Codec().(vobject.JSONAssigner); ok {
		assigner.AssignJSON(property, values)

		return
	}

	value.AssignJSONParts(property, values)
}

func sameCodecFamily(left, right vobject.Codec) bool {
	return normalizedCodecType(left) == normalizedCodecType(right)
}

func normalizedCodecType(codec vobject.Codec) reflect.Type {
	if _, isFlat := codec.(value.FlatText); isFlat {
		return reflect.TypeOf(value.Text{})
	}

	return reflect.TypeOf(codec)
}

func setValueParameter(property *vobject.Property, valueType string) {
	property.SetParameter(names.ParamValue, []string{valueType})
	if refresher, ok := property.Codec().(vobject.ValueParameterRefresher); ok {
		refresher.RefreshAfterValueParameter(property)
	}
}
