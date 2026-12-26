package schema

import (
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/value"
	"github.com/lewenbraun/vobject/internal/value/vcard"
	"github.com/lewenbraun/vobject/internal/vobject"
)

var Card = &Registry{
	family:     vobject.FamilyCard,
	components: map[string]bool{names.VCard: true},
	valueCodecs: map[string]vobject.Codec{
		"BINARY":           value.Binary{},
		"BOOLEAN":          value.BooleanCodec{},
		"CONTENT-ID":       value.FlatText{},
		"DATE":             vcard.NewDate(),
		"DATE-TIME":        vcard.NewDateTime(),
		"DATE-AND-OR-TIME": vcard.NewDateAndOrTime(),
		"FLOAT":            value.Float{},
		"INTEGER":          value.IntegerCodec{},
		"LANGUAGE-TAG":     vcard.NewLanguageTag(),
		"PHONE-NUMBER":     vcard.PhoneNumber{},
		"TIMESTAMP":        vcard.TimeStamp{},
		"TEXT":             value.Text{},
		"TIME":             value.Time{},
		"UNKNOWN":          value.Unknown{},
		"URI":              value.URI{},
		"URL":              value.URI{},
		"UTC-OFFSET":       value.UTCOffset{},
	},
	propertyCodecs: cardPropertyCodecs(),
	fallback:       value.Unknown{},
	adjust:         uriInsteadOfBinaryForCard40,
}

func cardPropertyCodecs() map[string]vobject.Codec {
	codecs := map[string]vobject.Codec{}
	assign(codecs, value.Text{}, names.Name, names.Address, names.Organization, names.Timezone, names.Categories,
		names.Nickname, names.ClientPIDMap, names.Gender)
	assign(codecs, value.FlatText{},
		names.FullName, names.Label, names.Telephone, names.Email, names.Mailer, names.Geo, names.Title, names.Role,
		names.Note, names.Sound, names.UID, names.Version, names.Key, names.SortString, names.ProdID, names.Class,
		names.XML, names.Kind, names.Birthplace, names.DeathPlace, names.Expertise, names.Hobby, names.Interest,
		names.OrgDirectory)
	assign(codecs, value.Binary{}, names.Photo, names.Logo)
	assign(codecs, vcard.NewDateAndOrTime(), names.Birthday, names.Anniversary, names.DeathDate)
	assign(codecs, vcard.TimeStamp{}, names.Revision)
	assign(codecs, value.URI{},
		names.URL, names.FreeBusyURL, names.CapabilityURI, names.CalendarURI, names.CalAddressURI, names.Impp,
		names.Source, names.Member, names.Related)
	assign(codecs, vcard.NewLanguageTag(), names.Language)

	return codecs
}

func uriInsteadOfBinaryForCard40(root *vobject.Document, codec vobject.Codec) vobject.Codec {
	if _, isBinary := codec.(value.Binary); isBinary && root.Kind() == vobject.KindVCard40 {
		return value.URI{}
	}

	return codec
}
