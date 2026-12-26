package ical

import (
	"slices"
	"strings"

	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	recurPartSeparator   = ";"
	recurAssign          = "="
	recurValueSeparator  = ","
	incorrectRulePartMsg = "The supplied iCalendar RRULE part is incorrect: "
)

type RulePart struct {
	Name   string
	Values []string
}

type Rule []RulePart

func (r Rule) Clone() vobject.Value {
	copied := make(Rule, 0, len(r))
	for _, part := range r {
		copied = append(copied, RulePart{Name: part.Name, Values: slices.Clone(part.Values)})
	}

	return copied
}

func (r Rule) Parts() []string {
	parts := make([]string, 0, len(r))
	for _, part := range r {
		parts = append(parts, part.Name+recurAssign+strings.Join(part.Values, recurValueSeparator))
	}

	return parts
}

func (r Rule) Lookup(name string) ([]string, bool) {
	for _, part := range r {
		if part.Name == name {
			return part.Values, true
		}
	}

	return nil, false
}

func (r Rule) withPart(name string, values []string) Rule {
	for index := range r {
		if r[index].Name == name {
			r[index].Values = values

			return r
		}
	}

	return append(r, RulePart{Name: name, Values: values})
}

type Recur struct{}

func (Recur) ValueType(*vobject.Property) vobject.ValueType {
	return vobject.ValueRecur
}

func (Recur) Delimiter(string) string {
	return recurPartSeparator
}

func (Recur) DecodeRaw(property *vobject.Property, raw string) error {
	rule, err := ParseRule(raw)
	if err != nil {
		return err
	}

	property.SetValue(rule)

	return nil
}

func ParseRule(raw string) (Rule, error) {
	rule := Rule{}
	for _, segment := range strings.Split(ascii.Upper(raw), recurPartSeparator) {
		if segment == "" {
			continue
		}

		name, values, ok := strings.Cut(segment, recurAssign)
		if !ok || strings.Contains(values, recurAssign) {
			return nil, vobject.NewInvalidDataError(incorrectRulePartMsg + segment)
		}

		rule = rule.withPart(name, strings.Split(values, recurValueSeparator))
	}

	return rule, nil
}

func (Recur) EncodeRaw(property *vobject.Property) string {
	return ascii.Upper(strings.Join(property.Parts(), recurPartSeparator))
}

func (Recur) AssignParts(property *vobject.Property, parts []string) {
	rule := Rule{}
	for _, part := range parts {
		name, values, _ := strings.Cut(ascii.Upper(part), recurAssign)
		rule = rule.withPart(name, strings.Split(values, recurValueSeparator))
	}

	property.SetValue(rule)
}
