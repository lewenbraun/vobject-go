package cardconvert

import (
	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/datetime"
	"github.com/lewenbraun/vobject/internal/mimedir"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	defaultMimeType = "application/octet-stream"
	imagePrefix     = "image/"
)

var (
	removedIn40    = map[string]bool{"NAME": true, names.Mailer: true, names.Label: true, names.Class: true}
	knownImageType = map[string]bool{"JPEG": true, "PNG": true, "GIF": true}
)

func (c *converter) transformTo40(source, converted *vobject.Property, parameters []*vobject.Parameter) (*vobject.Property, []*vobject.Parameter, bool) {
	if removedIn40[source.Name()] {
		return nil, nil, false
	}

	switch {
	case isBinary(source):
		converted, parameters = c.binaryToURI(converted, parameters)
	case isDateAndOrTime(source) && findParameter(parameters, appleOmitYear) != nil:
		c.stripOmittedYear(source, converted, findParameter(parameters, appleOmitYear))
		parameters = removeParameter(parameters, appleOmitYear)
	}

	return c.appleExtensions(source, converted, parameters)
}

func (c *converter) stripOmittedYear(source, converted *vobject.Property, omitYear *vobject.Parameter) {
	parts, err := datetime.ParseCardDateTime(source.String())
	if err == nil && parts.Year == omitYear.Value() {
		converted.AssignParts([]string{"--" + parts.Month + "-" + parts.Date})
	}
}

func (c *converter) appleExtensions(source, converted *vobject.Property, parameters []*vobject.Parameter) (*vobject.Property, []*vobject.Parameter, bool) {
	switch source.Name() {
	case appleShowAs:
		if ascii.Upper(source.String()) == appleCompany {
			return c.plainProperty(names.Kind, kindOrganization), parameters, true
		}
	case addressBookKind:
		if ascii.Upper(source.String()) == kindGroup {
			return c.plainProperty(names.Kind, kindGroup), parameters, true
		}
	case addressBookMember:
		return c.plainProperty(names.Member, source.String()), parameters, true
	case microsoftAnniversary:
		converted.Rename(names.Anniversary)

		return converted, parameters, !c.hasAnniversary(converted.String())
	case appleDate:
		return c.appleDate(source, converted, parameters)
	case appleLabel:
		return converted, parameters, converted.String() != appleAnniversary
	}

	return converted, parameters, true
}

func (c *converter) hasAnniversary(text string) bool {
	for _, node := range c.output.Select(names.Anniversary) {
		if property, ok := node.(*vobject.Property); ok && property.String() == text {
			return true
		}
	}

	return false
}

func (c *converter) appleDate(source, converted *vobject.Property, parameters []*vobject.Parameter) (*vobject.Property, []*vobject.Parameter, bool) {
	if source.Group() == "" {
		return converted, parameters, true
	}

	label := c.input.FirstProperty(source.Group() + "." + appleLabel)
	if label == nil || label.String() != appleAnniversary {
		return converted, parameters, true
	}

	if c.hasAnniversary(converted.String()) {
		return nil, nil, false
	}

	converted.Rename(names.Anniversary)

	return converted, parameters, true
}

func (c *converter) binaryToURI(converted *vobject.Property, parameters []*vobject.Parameter) (*vobject.Property, []*vobject.Parameter) {
	payload := []byte(converted.String())
	uri := c.output.CreateProperty(converted.Name(), string(vobject.ValueURI))
	mimeType := defaultMimeType
	if typeParameter := findParameter(parameters, names.ParamType); typeParameter != nil {
		mimeType, parameters = c.mimeTypeFromParts(typeParameter, parameters)
	}

	uri.AssignParts([]string{dataURIPrefix + mimeType + ";base64," + mimedir.EncodeBase64(payload)})

	return uri, parameters
}

func (c *converter) mimeTypeFromParts(typeParameter *vobject.Parameter, parameters []*vobject.Parameter) (string, []*vobject.Parameter) {
	mimeType := defaultMimeType
	remaining := []string{}
	for _, part := range typeParameter.Parts() {
		if knownImageType[ascii.Upper(part)] {
			mimeType = imagePrefix + ascii.Lower(part)

			continue
		}

		remaining = append(remaining, part)
	}

	if len(remaining) == 0 {
		return mimeType, removeParameter(parameters, names.ParamType)
	}

	typeParameter.SetParts(remaining)

	return mimeType, parameters
}
