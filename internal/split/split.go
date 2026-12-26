package split

import (
	"crypto/sha1" //nolint:gosec // the reference derives import ids from sha1, the hash is an identifier, not a secret
	"encoding/hex"
	"errors"
	"io"
	"strconv"

	"github.com/lewenbraun/vobject/internal/clock"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/parser/mimedir"
	"github.com/lewenbraun/vobject/internal/schema"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	notCalendarMessage = "Supplied input could not be parsed as VCALENDAR."
	notCardMessage     = "The supplied input contained non-VCARD data."
	importedUIDSuffix  = "-vobjectimport"
	gregorian          = "GREGORIAN"
	calendarVersion    = "2.0"
)

func Calendars(input io.Reader, options mimedir.Option) ([]*vobject.Document, error) {
	document, err := mimedir.New(input, options).Parse()
	if err != nil {
		return nil, err
	}

	if document.Family() != vobject.FamilyCalendar {
		return nil, vobject.NewParseError(notCalendarMessage)
	}

	return splitCalendar(document), nil
}

type calendarSplitter struct {
	timezones map[string]*vobject.Component
	zoneOrder []string
	objects   map[string]*vobject.Document
	order     []string
}

func splitCalendar(document *vobject.Document) []*vobject.Document {
	splitter := &calendarSplitter{timezones: map[string]*vobject.Component{}, objects: map[string]*vobject.Document{}}
	for _, component := range document.Components() {
		splitter.collect(component)
	}

	return splitter.results()
}

func (s *calendarSplitter) collect(component *vobject.Component) {
	if component.Name() == names.VTimeZone {
		s.collectTimezone(component)

		return
	}

	if component.FirstProperty(names.UID) == nil {
		component.ReplaceProperty(names.UID, GeneratedUID())
	}

	uid := component.FirstProperty(names.UID).String()
	if _, seen := s.objects[uid]; !seen {
		s.objects[uid] = schema.Calendar.NewDocumentWith([]vobject.Node{})
		s.order = append(s.order, uid)
	}

	s.objects[uid].Add(component.Clone())
}

func (s *calendarSplitter) collectTimezone(component *vobject.Component) {
	tzid := ""
	if property := component.FirstProperty(names.TZID); property != nil {
		tzid = property.String()
	}

	if _, seen := s.timezones[tzid]; !seen {
		s.zoneOrder = append(s.zoneOrder, tzid)
	}

	s.timezones[tzid] = component
}

func GeneratedUID() string {
	digest := sha1.Sum( //nolint:gosec // identifier only, mirrors the reference
		[]byte(strconv.FormatInt(clock.Now().UnixMicro(), 10)),
	)

	return hex.EncodeToString(digest[:]) + importedUIDSuffix
}

func (s *calendarSplitter) results() []*vobject.Document {
	documents := make([]*vobject.Document, 0, len(s.order))
	for _, uid := range s.order {
		object := s.objects[uid]
		object.ReplaceProperty(names.Version, calendarVersion)
		object.ReplaceProperty(names.ProdID, schema.ProductID)
		object.ReplaceProperty(names.CalScale, gregorian)
		for _, tzid := range s.zoneOrder {
			object.Add(s.timezones[tzid])
		}

		documents = append(documents, object)
	}

	return documents
}

func Cards(input io.Reader, options mimedir.Option) ([]*vobject.Document, error) {
	parser := mimedir.New(input, options)
	documents := []*vobject.Document{}
	for {
		document, err := parser.Parse()
		if isEndOfInput(err) {
			return documents, nil
		}

		if err != nil {
			return documents, err
		}

		if document.Family() != vobject.FamilyCard {
			return documents, vobject.NewParseError(notCardMessage)
		}

		documents = append(documents, document)
	}
}

func isEndOfInput(err error) bool {
	var endOfDocument *vobject.EndOfDocumentError

	return errors.As(err, &endOfDocument)
}
