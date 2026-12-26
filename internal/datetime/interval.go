package datetime

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	unitWeek          = "week"
	unitDay           = "day"
	unitSign          = "sign"
	incorrectDuration = "The supplied iCalendar duration value is incorrect: "
	daysPerWeek       = 7
	zeroDurationText  = "+0 seconds"
)

var durationPattern = regexp.MustCompile(
	`^(?P<sign>\+|-)?P((?P<week>\d+)W)?((?P<day>\d+)D)?(T((?P<hour>\d+)H)?((?P<minute>\d+)M)?((?P<second>\d+)S)?)?$`,
)

var durationUnitNames = []string{unitWeek, unitDay, partHour, partMinute, partSecond}

type Interval struct {
	Days    int
	Hours   int
	Minutes int
	Seconds int
	Invert  bool
}

func ParseDuration(text string) (*Interval, error) {
	fields, err := durationFields(text)
	if err != nil {
		return nil, err
	}

	return &Interval{
		Days:    fields[unitDay] + fields[unitWeek]*daysPerWeek,
		Hours:   fields[partHour],
		Minutes: fields[partMinute],
		Seconds: fields[partSecond],
		Invert:  fields[unitSign] < 0,
	}, nil
}

func durationFields(text string) (map[string]int, error) {
	match := durationPattern.FindStringSubmatch(text)
	if match == nil {
		return nil, vobject.NewInvalidDataError(incorrectDuration + text)
	}

	fields := map[string]int{}
	for index, name := range durationPattern.SubexpNames() {
		if name == "" {
			continue
		}

		fields[name] = fieldNumber(name, match[index])
	}

	return fields, nil
}

func fieldNumber(name, text string) int {
	if name == unitSign {
		if text == "-" {
			return -1
		}

		return 0
	}

	number, _ := strconv.Atoi(text)

	return number
}

func (i *Interval) AddTo(moment time.Time) time.Time {
	sign := 1
	if i.Invert {
		sign = -1
	}

	shifted := moment.AddDate(0, 0, sign*i.Days)
	elapsed := time.Duration(i.Hours)*time.Hour + time.Duration(i.Minutes)*time.Minute + time.Duration(i.Seconds)*time.Second

	return shifted.Add(time.Duration(sign) * elapsed)
}

func ParseDurationAsString(text string) (string, error) {
	fields, err := durationFields(text)
	if err != nil {
		return "", err
	}

	var words []string
	for _, unit := range durationUnitNames {
		if fields[unit] != 0 {
			words = append(words, strconv.Itoa(fields[unit])+" "+unit+"s")
		}
	}

	sign := "+"
	if fields[unitSign] < 0 {
		sign = "-"
	}

	if len(words) == 0 && sign == "+" {
		return zeroDurationText, nil
	}

	return sign + strings.Join(words, " "), nil
}
