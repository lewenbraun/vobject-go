package itip

import (
	"strconv"
	"strings"

	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/coerce"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const phpFalseText = "0"

func truthy(text *string) bool {
	return text != nil && *text != "" && *text != phpFalseText
}

func stringPointer(text string) *string {
	return &text
}

func parameterText(property *vobject.Property, name string) *string {
	parameter := property.Parameter(name)
	if parameter == nil {
		return nil
	}

	return stringPointer(parameter.Value())
}

func upperParameterText(property *vobject.Property, name string) *string {
	text := parameterText(property, name)
	if text == nil {
		return nil
	}

	return stringPointer(ascii.Upper(*text))
}

func optionalValues(text *string) []string {
	if text == nil {
		return nil
	}

	return []string{*text}
}

func rawValue(property *vobject.Property) string {
	return strings.Join(property.Parts(), property.Delimiter())
}

func sequenceNumber(text *string) *int64 {
	if text == nil {
		return nil
	}

	number := coerce.ParseInt(*text)

	return &number
}

func sequenceText(number *int64) string {
	if number == nil {
		return ""
	}

	return strconv.FormatInt(*number, 10)
}

func incrementedSequence(text *string) *string {
	if text == nil {
		return stringPointer("1")
	}

	return stringPointer(strconv.FormatInt(coerce.ParseInt(*text)+1, 10))
}

func components(nodes []vobject.Node) []*vobject.Component {
	found := make([]*vobject.Component, 0, len(nodes))
	for _, node := range nodes {
		if component, ok := node.(*vobject.Component); ok {
			found = append(found, component)
		}
	}

	return found
}

func vevents(component *vobject.Component) []*vobject.Component {
	return components(component.Select(names.VEvent))
}

func firstVEvent(component *vobject.Component) *vobject.Component {
	events := vevents(component)
	if len(events) == 0 {
		return nil
	}

	return events[0]
}

func componentsWithUID(document *vobject.Document, uid string) []*vobject.Component {
	matching := []*vobject.Component{}
	for _, component := range document.Components() {
		if property := component.FirstProperty(names.UID); property != nil && rawValue(property) == uid {
			matching = append(matching, component)
		}
	}

	return matching
}
