package itip

import (
	"time"

	"github.com/lewenbraun/vobject/internal/clock"
	"github.com/lewenbraun/vobject/internal/datetime"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/schema"
	"github.com/lewenbraun/vobject/internal/value/ical"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	timestampLayout = "20060102T150405Z"
	dateValueLength = 8
)

func newCalendarWithTimezones(base *vobject.Document) *vobject.Document {
	document := schema.Calendar.NewDocumentWith(nil)
	for _, timezone := range components(base.Select(names.VTimeZone)) {
		document.Add(timezone.Clone())
	}

	return document
}

func newEvent(document *vobject.Document, uid string, sequence *int64) *vobject.Component {
	event := schema.Calendar.NewComponentWithDefaults(document, names.VEvent)
	event.FirstProperty(names.UID).AssignParts([]string{uid})
	event.AddProperty(names.Sequence, sequenceText(sequence))

	return event
}

func currentTimestamp() string {
	return clock.NowUTC().Format(timestampLayout)
}

func copyEnd(target, source *vobject.Component) {
	switch {
	case source.Has(names.DTEnd):
		target.Add(source.FirstProperty(names.DTEnd).Clone())
	case source.Has(names.Duration):
		target.Add(source.FirstProperty(names.Duration).Clone())
	}
}

func addParsedDate(event *vobject.Component, name, text string, zone *time.Location) error {
	moment, _, err := datetime.Parse(text, zone)
	if err != nil {
		return err
	}

	property := event.Root().CreateProperty(name, "")
	if len(text) <= dateValueLength {
		property.SetParameter(names.ParamValue, []string{string(vobject.ValueDate)})
	}

	ical.SetDateTimes(property, []time.Time{moment}, false)
	event.Add(property)

	return nil
}

func addAddress(event *vobject.Component, name, address string, displayName *string) *vobject.Property {
	property := event.AddProperty(name, address)
	if truthy(displayName) {
		property.SetParameter(names.ParamCN, []string{*displayName})
	}

	return property
}
