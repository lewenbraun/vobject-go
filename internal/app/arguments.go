package app

import "strings"

const (
	longOptionPrefix  = "--"
	shortOptionPrefix = "-"
	optionAssign      = "="
)

type optionValue struct {
	text   string
	isFlag bool
}

func (v optionValue) String() string {
	if v.isFlag {
		return "1"
	}

	return v.text
}

type option struct {
	name  string
	value optionValue
}

type arguments struct {
	options    []option
	positional []string
}

func (a *arguments) option(name string) (optionValue, bool) {
	for _, candidate := range a.options {
		if candidate.name == name {
			return candidate.value, true
		}
	}

	return optionValue{}, false
}

func (a *arguments) setOption(name string, value optionValue) {
	for index := range a.options {
		if a.options[index].name == name {
			a.options[index].value = value

			return
		}
	}

	a.options = append(a.options, option{name: name, value: value})
}

func parseArguments(argv []string) *arguments {
	parsed := &arguments{options: []option{}, positional: []string{}}
	for _, argument := range argv[1:] {
		parsed.consume(argument)
	}

	return parsed
}

func (a *arguments) consume(argument string) {
	switch {
	case strings.HasPrefix(argument, longOptionPrefix):
		a.consumeLong(argument[len(longOptionPrefix):])
	case strings.HasPrefix(argument, shortOptionPrefix) && len(argument) > 1:
		a.consumeShort(argument[len(shortOptionPrefix):])
	default:
		a.positional = append(a.positional, argument)
	}
}

func (a *arguments) consumeLong(body string) {
	assign := strings.Index(body, optionAssign)
	if assign <= 0 {
		a.setOption(body, optionValue{isFlag: true})

		return
	}

	segments := strings.Split(body, optionAssign)
	a.setOption(segments[0], optionValue{text: segments[1]})
}

func (a *arguments) consumeShort(body string) {
	for index := range len(body) {
		a.setOption(body[index:index+1], optionValue{isFlag: true})
	}
}
