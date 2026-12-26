package freebusy

import "slices"

const (
	TypeFree            = "FREE"
	TypeBusy            = "BUSY"
	TypeBusyTentative   = "BUSY-TENTATIVE"
	TypeBusyUnavailable = "BUSY-UNAVAILABLE"
)

type Segment struct {
	Start int64
	End   int64
	Type  string
}

type Data struct {
	start    int64
	end      int64
	segments []Segment
}

func NewData(start, end int64) *Data {
	return &Data{start: start, end: end, segments: []Segment{{Start: start, End: end, Type: TypeFree}}}
}

func (d *Data) Segments() []Segment {
	return d.segments
}

func (d *Data) Add(start, end int64, kind string) {
	if start > d.end || end < d.start {
		return
	}

	start, end = max(start, d.start), min(end, d.end)
	insertIndex := d.indexAfter(start) + 1
	preceding := d.segments[insertIndex-1]
	if preceding.Start == start {
		insertIndex--
	}

	lastIndex := d.indexCovering(max(insertIndex-1, 0), end)
	newItems := []Segment{{Start: start, End: end, Type: kind}}
	toDelete := lastIndex - insertIndex
	if d.segments[lastIndex].End <= end {
		toDelete++
	}

	if toDelete == -1 {
		toDelete = 0
		newItems = append(newItems, remainderOf(preceding, end)...)
	}

	d.splice(insertIndex, toDelete, newItems)
	d.mergeAround(insertIndex, start, end)
}

func (d *Data) indexAfter(start int64) int {
	index := 0
	for start > d.segments[index].End {
		index++
	}

	return index
}

func (d *Data) indexCovering(from int, end int64) int {
	index := from
	for end > d.segments[index].End {
		index++
	}

	return index
}

func remainderOf(preceding Segment, end int64) []Segment {
	if end >= preceding.End {
		return nil
	}

	return []Segment{{Start: end + 1, End: preceding.End, Type: preceding.Type}}
}

func (d *Data) splice(index, count int, items []Segment) {
	count = min(count, len(d.segments)-index)
	d.segments = slices.Concat(d.segments[:index], items, d.segments[index+count:])
}

func (d *Data) mergeAround(index int, start, end int64) {
	merged := d.segments[index]
	offset, count, doMerge := index, 1, false
	if index-1 >= 0 {
		d.segments[index-1].End = start
		if d.segments[index-1].Type == merged.Type {
			doMerge, offset, count = true, offset-1, count+1
			merged.Start = d.segments[index-1].Start
		}
	}

	if index+1 < len(d.segments) {
		d.segments[index+1].Start = end
		if d.segments[index+1].Type == merged.Type {
			doMerge, count = true, count+1
			merged.End = d.segments[index+1].End
		}
	}

	if doMerge {
		d.splice(offset, count, []Segment{merged})
	}
}
