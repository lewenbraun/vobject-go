package schema

import "github.com/lewenbraun/vobject/internal/vobject"

func (r *Registry) NewDocumentWith(children []vobject.Node) *vobject.Document {
	document := r.NewDocument()
	present := map[string]bool{}
	for _, child := range children {
		present[child.Name()] = true
	}

	for _, fallback := range Defaults(&document.Component) {
		if !present[fallback.Name] {
			document.AddProperty(fallback.Name, fallback.Value)
		}
	}

	for _, child := range children {
		document.Add(child)
	}

	return document
}

func (r *Registry) NewComponentWithDefaults(root *vobject.Document, name string) *vobject.Component {
	component := r.NewComponent(root, name)
	for _, fallback := range Defaults(component) {
		component.AddProperty(fallback.Name, fallback.Value)
	}

	return component
}
