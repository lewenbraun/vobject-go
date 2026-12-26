package clock

import "time"

var Now = time.Now

func NowUTC() time.Time {
	return Now().UTC()
}
