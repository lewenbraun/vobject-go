package recur

import "time"

type occurrenceSource interface {
	Valid() bool
	Current() time.Time
	Rewind()
	Next()
	IsInfinite() bool
	Err() error
}

func (it *RuleIterator) Err() error {
	return nil
}
