package schema

import (
	"strings"

	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const groupSeparator = "."

type codecAdjuster func(root *vobject.Document, codec vobject.Codec) vobject.Codec

type Registry struct {
	family         vobject.Family
	components     map[string]bool
	valueCodecs    map[string]vobject.Codec
	propertyCodecs map[string]vobject.Codec
	fallback       vobject.Codec
	adjust         codecAdjuster
}

func (r *Registry) Family() vobject.Family {
	return r.family
}

func (r *Registry) NewDocument() *vobject.Document {
	return vobject.NewDocument(r.family, r)
}

func (r *Registry) NewComponent(root *vobject.Document, name string) *vobject.Component {
	return vobject.NewComponent(root, name)
}

func (r *Registry) NewProperty(root *vobject.Document, name, valueType string) *vobject.Property {
	group, bareName := splitGroup(name)

	return vobject.NewProperty(root, bareName, group, r.codecFor(root, bareName, valueType))
}

func splitGroup(name string) (string, string) {
	group, bareName, found := strings.Cut(name, groupSeparator)
	if !found {
		return "", ascii.Upper(name)
	}

	return group, ascii.Upper(bareName)
}

func (r *Registry) codecFor(root *vobject.Document, name, valueType string) vobject.Codec {
	if codec, ok := r.valueCodecs[ascii.Upper(valueType)]; valueType != "" && ok {
		return codec
	}

	return r.propertyCodec(root, name)
}

func (r *Registry) propertyCodec(root *vobject.Document, name string) vobject.Codec {
	codec, ok := r.propertyCodecs[name]
	if !ok {
		codec = r.fallback
	}

	if r.adjust != nil {
		return r.adjust(root, codec)
	}

	return codec
}
