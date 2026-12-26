package freebusy

import (
	"time"

	"github.com/lewenbraun/vobject/internal/clock"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/schema"
	"github.com/lewenbraun/vobject/internal/value/ical"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const timestampLayout = "20060102T150405Z"

func (g *Generator) calendar(data *Data) *vobject.Document {
	document := schema.Calendar.NewDocumentWith(nil)
	report := document.CreateComponent(names.VFreeBusy)
	document.Add(report)
	addMoment(report, names.DTStart, g.start)
	addMoment(report, names.DTEnd, g.end)
	addMoment(report, names.DTStamp, clock.NowUTC())
	for _, segment := range data.Segments() {
		if segment.Type == TypeFree {
			continue
		}

		addSegment(report, segment)
	}

	return document
}

func addMoment(report *vobject.Component, name string, moment time.Time) {
	property := report.Root().CreateProperty(name, "")
	ical.SetDateTimes(property, []time.Time{moment}, false)
	report.Add(property)
}

func addSegment(report *vobject.Component, segment Segment) {
	start := time.Unix(segment.Start, 0).UTC().Format(timestampLayout)
	end := time.Unix(segment.End, 0).UTC().Format(timestampLayout)
	property := report.AddProperty(names.FreeBusy, start+periodSeparator+end)
	if segment.Type != TypeBusy {
		property.SetParameter(names.ParamFBType, []string{segment.Type})
	}
}
