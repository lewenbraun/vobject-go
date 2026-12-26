package birthday

import (
	"github.com/lewenbraun/vobject/internal/cardconvert"
	"github.com/lewenbraun/vobject/internal/datetime"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/schema"
	"github.com/lewenbraun/vobject/internal/value/vcard"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	DefaultYear       = "2000"
	summarySuffix     = "'s Birthday"
	yearlyRule        = "FREQ=YEARLY"
	transparent       = "TRANSPARENT"
	sabreBirthday     = "X-SABRE-BDAY"
	sabreCardUID      = "X-SABRE-VCARD-UID"
	sabreCardFullName = "X-SABRE-VCARD-FN"
	sabreOmitYear     = "X-SABRE-OMIT-YEAR"
	notCardMessage    = `String could not be parsed as \Sabre\VObject\Component\VCard by setObjects`
)

func Calendar(cards []*vobject.Document) (*vobject.Document, error) {
	calendar := schema.Calendar.NewDocumentWith([]vobject.Node{})
	for _, card := range cards {
		if card.Family() != vobject.FamilyCard {
			return nil, vobject.NewFailure(notCardMessage)
		}

		if err := addBirthday(calendar, card); err != nil {
			return nil, err
		}
	}

	return calendar, nil
}

func addBirthday(calendar *vobject.Document, card *vobject.Document) error {
	birthday := card.FirstProperty(names.Birthday)
	if birthday == nil || birthday.String() == "" {
		return nil
	}

	converted, err := cardconvert.Convert(card, vobject.KindVCard40)
	if err != nil {
		return err
	}

	parts, usable := usableBirthday(converted)
	if !usable {
		return nil
	}

	unknownYear := parts.Year == ""
	if unknownYear {
		converted.ReplaceProperty(names.Birthday, DefaultYear+"-"+parts.Month+"-"+parts.Date)
	}

	return addEvent(calendar, converted, unknownYear)
}

func usableBirthday(card *vobject.Document) (datetime.CardParts, bool) {
	birthday := card.FirstProperty(names.Birthday)
	if !card.Has(names.FullName) || !isDateAndOrTime(birthday) {
		return datetime.CardParts{}, false
	}

	parts, err := datetime.ParseCardDateTime(birthday.String())
	if err != nil {
		return datetime.CardParts{}, false
	}

	return parts, true
}

func isDateAndOrTime(property *vobject.Property) bool {
	switch property.Codec().(type) {
	case vcard.DateAndOrTime, vcard.Date, vcard.DateTime:
		return true
	}

	return false
}

func addEvent(calendar *vobject.Document, card *vobject.Document, unknownYear bool) error {
	moment, err := legacyDate(card.FirstProperty(names.Birthday).String())
	if err != nil {
		return err
	}

	fullName := card.FirstProperty(names.FullName).String()
	event := schema.Calendar.NewComponentWithDefaults(calendar, names.VEvent)
	event.AddProperty(names.Summary, fullName+summarySuffix)
	start := event.AddProperty(names.DTStart, moment.Format(dateLayout))
	event.AddProperty(names.RRule, yearlyRule)
	event.AddProperty(names.Transp, transparent)
	start.SetParameter(names.ParamValue, []string{string(vobject.ValueDate)})
	marker := event.AddProperty(sabreBirthday, names.Birthday)
	marker.AddParameter(sabreCardUID, []string{propertyText(card, names.UID)})
	marker.AddParameter(sabreCardFullName, []string{fullName})
	if unknownYear {
		marker.AddParameter(sabreOmitYear, []string{DefaultYear})
	}

	calendar.Add(event)

	return nil
}

func propertyText(card *vobject.Document, name string) string {
	property := card.FirstProperty(name)
	if property == nil {
		return ""
	}

	return property.String()
}
