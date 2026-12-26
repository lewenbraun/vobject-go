package recur

import (
	"time"

	"github.com/lewenbraun/vobject/internal/datetime"
)

type DateListIterator struct {
	dates   []string
	start   time.Time
	current time.Time
	counter int
	failure error
}

func NewDateListIterator(dates []string, start time.Time) *DateListIterator {
	return &DateListIterator{dates: dates, start: start, current: start}
}

func (it *DateListIterator) Valid() bool {
	return it.counter <= len(it.dates)
}

func (it *DateListIterator) Current() time.Time {
	return it.current
}

func (it *DateListIterator) Rewind() {
	it.current, it.counter, it.failure = it.start, 0, nil
}

func (it *DateListIterator) Next() {
	it.counter++
	if !it.Valid() {
		return
	}

	moment, _, err := datetime.Parse(it.dates[it.counter-1], it.start.Location())
	if err != nil {
		it.failure = err

		return
	}

	it.current = moment
}

func (it *DateListIterator) IsInfinite() bool {
	return false
}

func (it *DateListIterator) Err() error {
	return it.failure
}
