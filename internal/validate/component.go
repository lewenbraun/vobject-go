package validate

import (
	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/schema"
	"github.com/lewenbraun/vobject/internal/vobject"
)

type cardinality string

const (
	forbidden   cardinality = "0"
	exactlyOnce cardinality = "1"
	atLeastOnce cardinality = "+"
	anyNumber   cardinality = "*"
	atMostOnce  cardinality = "?"
)

const (
	mustNotAppear      = " MUST NOT appear in a "
	mustAppearOnce     = " MUST appear exactly once in a "
	mustAppearAtLeast  = " MUST appear at least once in a "
	mustNotAppearTwice = " MUST NOT appear more than once in a "
	componentSuffix    = " component"
)

type rule struct {
	name  string
	count cardinality
}

func component(target *vobject.Component, options vobject.Options) ([]vobject.Problem, error) {
	problems, counters, err := children(target, options)
	if err != nil {
		return nil, err
	}

	for _, current := range rulesFor(target) {
		problems = append(problems, applyRule(target, current, counters[current.name], options)...)
	}

	extra, err := extraChecks(target, options)

	return append(problems, extra...), err
}

func children(target *vobject.Component, options vobject.Options) ([]vobject.Problem, map[string]int, error) {
	problems := []vobject.Problem{}
	counters := map[string]int{}
	for _, child := range target.Children() {
		counters[ascii.Upper(child.Name())]++
		childProblems, err := node(child, options)
		if err != nil {
			return nil, nil, err
		}

		problems = append(problems, childProblems...)
	}

	return problems, counters, nil
}

func node(child vobject.Node, options vobject.Options) ([]vobject.Problem, error) {
	switch typed := child.(type) {
	case *vobject.Property:
		return property(typed, options), nil
	case *vobject.Component:
		return component(typed, options)
	}

	return nil, nil
}

func applyRule(target *vobject.Component, current rule, seen int, options vobject.Options) []vobject.Problem {
	switch current.count {
	case forbidden:
		return ruleForbidden(target, current.name, seen)
	case exactlyOnce:
		return ruleExactlyOnce(target, current.name, seen, options)
	case atLeastOnce:
		return ruleAtLeastOnce(target, current.name, seen)
	case atMostOnce:
		return ruleAtMostOnce(target, current.name, seen, options)
	case anyNumber:
	}

	return nil
}

func ruleForbidden(target *vobject.Component, name string, seen int) []vobject.Problem {
	if seen == 0 {
		return nil
	}

	return []vobject.Problem{failure(name+mustNotAppear+target.Name()+componentSuffix, target)}
}

func ruleExactlyOnce(target *vobject.Component, name string, seen int, options vobject.Options) []vobject.Problem {
	if seen == 1 {
		return nil
	}

	level := vobject.LevelError
	if fallback, exists := schema.DefaultValue(target, name); options.Repair() && exists {
		target.AddProperty(name, fallback)
		level = vobject.LevelRepaired
	}

	return []vobject.Problem{problem(level, name+mustAppearOnce+target.Name()+componentSuffix, target)}
}

func ruleAtLeastOnce(target *vobject.Component, name string, seen int) []vobject.Problem {
	if seen >= 1 {
		return nil
	}

	return []vobject.Problem{failure(name+mustAppearAtLeast+target.Name()+componentSuffix, target)}
}

func ruleAtMostOnce(target *vobject.Component, name string, seen int, options vobject.Options) []vobject.Problem {
	if seen <= 1 {
		return nil
	}

	level := vobject.LevelError
	if options.Repair() && collapseDuplicates(target, name) {
		level = vobject.LevelRepaired
	}

	return []vobject.Problem{problem(level, name+mustNotAppearTwice+target.Name()+componentSuffix, target)}
}

func collapseDuplicates(target *vobject.Component, name string) bool {
	duplicates := target.Select(name)
	first, ok := duplicates[0].(*vobject.Property)
	if !ok || !allEqual(first, duplicates[1:]) {
		return false
	}

	target.RemoveNamed(name)
	target.Add(first)

	return true
}

func allEqual(first *vobject.Property, others []vobject.Node) bool {
	for _, other := range others {
		candidate, ok := other.(*vobject.Property)
		if !ok || !first.Equal(candidate) {
			return false
		}
	}

	return true
}
