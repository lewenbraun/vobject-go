package cardconvert

import (
	"strconv"
	"strings"

	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/datetime"
	"github.com/lewenbraun/vobject/internal/mimedir"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	appleOmitYear        = "X-APPLE-OMIT-YEAR"
	appleFallbackYear    = "1604"
	appleShowAs          = "X-ABSHOWAS"
	appleDate            = "X-ABDATE"
	appleLabel           = "X-ABLABEL"
	appleAnniversary     = "_$!<Anniversary>!$_"
	appleCompany         = "COMPANY"
	addressBookKind      = "X-ADDRESSBOOKSERVER-KIND"
	addressBookMember    = "X-ADDRESSBOOKSERVER-MEMBER"
	microsoftAnniversary = "X-ANNIVERSARY"
	kindOrganization     = "ORG"
	kindIndividual       = "individual"
	kindGroup            = "GROUP"
	groupPrefix          = "ITEM"
	dataURIPrefix        = "data:"
	dataURIPrefixLength  = 5
	encodingBinaryLower  = "b"
	preferredRank        = "1"
)

var imageTypesByMime = map[string]string{"image/jpeg": "JPEG", "image/png": "PNG", "image/gif": "GIF"}

var mediaProperties = map[string]bool{names.Photo: true, names.Logo: true, names.Sound: true}

func (c *converter) transformTo30(source, converted *vobject.Property, parameters []*vobject.Parameter) (*vobject.Property, []*vobject.Parameter, bool) {
	switch {
	case isURI(source) && mediaProperties[source.Name()]:
		return c.uriToBinary(converted), parameters, true
	case isDateAndOrTime(source):
		return c.legacyDate(source, converted), parameters, true
	case source.Name() == names.Kind:
		return c.legacyKind(source, converted, parameters)
	case source.Name() == names.Member:
		return c.plainProperty(addressBookMember, source.String()), parameters, true
	}

	return converted, parameters, true
}

func (c *converter) plainProperty(name, text string) *vobject.Property {
	property := c.output.CreateProperty(name, "")
	property.AssignParts([]string{text})

	return property
}

func (c *converter) legacyDate(source, converted *vobject.Property) *vobject.Property {
	parts, err := datetime.ParseCardDateTime(source.String())
	if err == nil && parts.Year == "" {
		converted.AssignParts([]string{appleFallbackYear + "-" + parts.Month + "-" + parts.Date})
		converted.SetParameter(appleOmitYear, []string{appleFallbackYear})
	}

	if converted.Name() == names.Anniversary {
		converted.Rename(microsoftAnniversary)
		c.addAppleAnniversary(converted.String())
	}

	return converted
}

func (c *converter) addAppleAnniversary(text string) {
	index := 1
	for c.output.Has(groupPrefix + strconv.Itoa(index) + ".") {
		index++
	}

	group := groupPrefix + strconv.Itoa(index)
	date := c.output.CreateProperty(group+"."+appleDate, string(vobject.ValueDateAndOrTime))
	date.AddParameter(names.ParamValue, []string{string(vobject.ValueDateAndOrTime)})
	date.AssignParts([]string{text})
	c.output.Add(date)
	label := c.output.CreateProperty(group+"."+appleLabel, "")
	label.AssignParts([]string{appleAnniversary})
	c.output.Add(label)
}

func (c *converter) legacyKind(source, converted *vobject.Property, parameters []*vobject.Parameter) (*vobject.Property, []*vobject.Parameter, bool) {
	switch ascii.Lower(source.String()) {
	case "org":
		return c.plainProperty(appleShowAs, appleCompany), parameters, true
	case kindIndividual:
		return nil, nil, false
	case "group":
		return c.plainProperty(addressBookKind, kindGroup), parameters, true
	}

	return converted, parameters, true
}

func (c *converter) uriToBinary(converted *vobject.Property) *vobject.Property {
	text := converted.String()
	if !strings.HasPrefix(text, dataURIPrefix) {
		return converted
	}

	binary := c.output.CreateProperty(converted.Name(), string(vobject.ValueBinary))
	comma := strings.Index(text, ",")
	mimeType := text[dataURIPrefixLength:max(comma, dataURIPrefixLength)]
	payload := text[comma+1:]
	if semicolon := strings.Index(mimeType, ";"); semicolon > 0 {
		mimeType = mimeType[:semicolon]
		decoded, _ := mimedir.DecodeBase64Strict(payload)
		payload = string(decoded)
	}

	binary.AssignParts([]string{payload})
	binary.SetParameter(names.ParamEncoding, []string{encodingBinaryLower})
	if imageType, known := imageTypesByMime[mimeType]; known {
		binary.SetParameter(names.ParamType, []string{imageType})
	}

	return binary
}

func (c *converter) parameters(converted *vobject.Property, parameters []*vobject.Parameter) {
	for _, parameter := range parameters {
		if c.target == vobject.KindVCard40 {
			parameter40(converted, parameter)

			continue
		}

		parameter30(converted, parameter)
	}
}

func parameter30(converted *vobject.Property, parameter *vobject.Parameter) {
	switch parameter.Name() {
	case names.ParamEncoding:
		if ascii.Upper(parameter.Value()) != names.EncodingQuotedPrintable {
			converted.AddListParameter(parameter.Name(), parameter.Parts())
		}
	case names.ParamPref:
		if parameter.Value() == preferredRank {
			converted.AddParameter(names.ParamType, []string{names.ParamPref})
		}
	default:
		converted.AddListParameter(parameter.Name(), parameter.Parts())
	}
}

func parameter40(converted *vobject.Property, parameter *vobject.Parameter) {
	switch parameter.Name() {
	case names.ParamType:
		addTypeParts(converted, parameter.Parts())
	case names.ParamEncoding, names.ParamCharset:
	default:
		converted.AddListParameter(parameter.Name(), parameter.Parts())
	}
}

func addTypeParts(converted *vobject.Property, parts []string) {
	for _, part := range parts {
		if ascii.Upper(part) == names.ParamPref {
			converted.AddParameter(names.ParamPref, []string{preferredRank})

			continue
		}

		converted.AddParameter(names.ParamType, []string{part})
	}
}
