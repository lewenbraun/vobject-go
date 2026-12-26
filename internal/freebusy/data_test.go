package freebusy

import (
	"slices"
	"testing"
)

func segmentsOf(t *testing.T, data *Data, want []Segment) {
	t.Helper()

	if got := data.Segments(); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDataStartsFree(t *testing.T) {
	segmentsOf(t, NewData(100, 200), []Segment{{100, 200, TypeFree}})
}

func TestDataAddBeginningTwice(t *testing.T) {
	data := NewData(100, 200)
	data.Add(100, 150, TypeBusy)
	segmentsOf(t, data, []Segment{{100, 150, TypeBusy}, {150, 200, TypeFree}})
	data.Add(100, 150, TypeBusyTentative)
	segmentsOf(t, data, []Segment{{100, 150, TypeBusyTentative}, {150, 200, TypeFree}})
}

func TestDataAddEndAndMiddle(t *testing.T) {
	data := NewData(100, 200)
	data.Add(150, 200, TypeBusy)
	segmentsOf(t, data, []Segment{{100, 150, TypeFree}, {150, 200, TypeBusy}})

	data = NewData(100, 200)
	data.Add(150, 160, TypeBusy)
	segmentsOf(t, data, []Segment{{100, 150, TypeFree}, {150, 160, TypeBusy}, {160, 200, TypeFree}})
}

func TestDataAddMultiple(t *testing.T) {
	data := NewData(100, 200)
	data.Add(110, 120, TypeBusy)
	data.Add(130, 140, TypeBusy)
	segmentsOf(t, data, []Segment{
		{100, 110, TypeFree}, {110, 120, TypeBusy}, {120, 130, TypeFree}, {130, 140, TypeBusy}, {140, 200, TypeFree},
	})
}

func TestDataAddOverlapKeepsEdges(t *testing.T) {
	data := NewData(100, 200)
	data.Add(110, 120, TypeBusy)
	data.Add(130, 140, TypeBusy)
	data.Add(115, 135, TypeBusyTentative)
	segmentsOf(t, data, []Segment{
		{100, 110, TypeFree}, {110, 115, TypeBusy}, {115, 135, TypeBusyTentative}, {135, 140, TypeBusy}, {140, 200, TypeFree},
	})
}

func TestDataAddOverlapMergesSameType(t *testing.T) {
	data := NewData(100, 200)
	data.Add(110, 120, TypeBusy)
	data.Add(130, 140, TypeBusy)
	data.Add(115, 135, TypeBusy)
	segmentsOf(t, data, []Segment{{100, 110, TypeFree}, {110, 140, TypeBusy}, {140, 200, TypeFree}})
}

func TestDataIgnoresOutsideRanges(t *testing.T) {
	data := NewData(100, 200)
	data.Add(10, 50, TypeBusy)
	data.Add(250, 300, TypeBusy)
	data.Add(50, 120, TypeBusy)
	segmentsOf(t, data, []Segment{{100, 120, TypeBusy}, {120, 200, TypeFree}})
}
