package ical

import (
	"github.com/lewenbraun/vobject/internal/coerce"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	invalidValuePrefix = "Invalid value for "
	invalidValueMiddle = " in "
	byMonthMessage     = "BYMONTH in RRULE must have value(s) between 1 and 12!"
	byWeekNoMessage    = "BYWEEKNO in RRULE must have value(s) from -53 to -1, or 1 to 53!"
	byYearDayMessage   = "BYYEARDAY in RRULE must have value(s) from -366 to -1, or 1 to 366!"
	frequencyRequired  = "FREQ is required in "
	partFrequency      = "FREQ"
	partByMonth        = "BYMONTH"
	partByWeekNo       = "BYWEEKNO"
	partByYearDay      = "BYYEARDAY"
	maxMonth           = 12
	maxWeekNo          = 53
	maxYearDay         = 366
)

type rangeCheck struct {
	message string
	allowed func(number int64) bool
}

var rangeChecks = map[string]rangeCheck{
	partByMonth:   {message: byMonthMessage, allowed: func(n int64) bool { return n >= 1 && n <= maxMonth }},
	partByWeekNo:  {message: byWeekNoMessage, allowed: func(n int64) bool { return n != 0 && n >= -maxWeekNo && n <= maxWeekNo }},
	partByYearDay: {message: byYearDayMessage, allowed: func(n int64) bool { return n != 0 && n >= -maxYearDay && n <= maxYearDay }},
}

func (Recur) Validate(property *vobject.Property, options vobject.Options) []vobject.Problem {
	rule, _ := property.Value().(Rule)
	problems := []vobject.Problem{}
	kept := Rule{}
	for _, part := range rule {
		partProblems, remaining := validatePart(property, part, options)
		problems = append(problems, partProblems...)
		if remaining != nil {
			kept = append(kept, *remaining)
		}
	}

	problems = append(problems, frequencyCheck(property, kept, options)...)
	if options.Repair() {
		property.SetValue(kept)
	}

	return problems
}

func validatePart(property *vobject.Property, part RulePart, options vobject.Options) ([]vobject.Problem, *RulePart) {
	if len(part.Values) == 1 && part.Values[0] == "" {
		message := invalidValuePrefix + part.Name + invalidValueMiddle + property.Name()

		return []vobject.Problem{{Level: options.FailureLevel(), Message: message, Node: property}}, dropIfRepair(part, options)
	}

	check, limited := rangeChecks[part.Name]
	if !limited {
		return nil, &part
	}

	return validateRange(property, part, check, options)
}

func dropIfRepair(part RulePart, options vobject.Options) *RulePart {
	if options.Repair() {
		return nil
	}

	return &part
}

func validateRange(property *vobject.Property, part RulePart, check rangeCheck, options vobject.Options) ([]vobject.Problem, *RulePart) {
	problems := []vobject.Problem{}
	valid := []string{}
	for _, candidate := range part.Values {
		if coerce.IsNumeric(candidate) && check.allowed(coerce.ParseInt(candidate)) {
			valid = append(valid, candidate)

			continue
		}

		problems = append(problems, vobject.Problem{Level: options.FailureLevel(), Message: check.message, Node: property})
	}

	if !options.Repair() {
		return problems, &part
	}

	if len(valid) == 0 {
		return problems, nil
	}

	return problems, &RulePart{Name: part.Name, Values: valid}
}

func frequencyCheck(property *vobject.Property, kept Rule, options vobject.Options) []vobject.Problem {
	if _, found := kept.Lookup(partFrequency); found {
		return nil
	}

	if options.Repair() && property.Parent() != nil {
		_ = property.Parent().Remove(property)
	}

	return []vobject.Problem{{Level: options.FailureLevel(), Message: frequencyRequired + property.Name(), Node: property}}
}
