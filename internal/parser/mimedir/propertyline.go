package mimedir

import (
	"strconv"

	"github.com/lewenbraun/vobject/internal/ascii"
	textformat "github.com/lewenbraun/vobject/internal/mimedir"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	conventionsMessage       = " did not follow iCalendar/vCard conventions"
	missingParameterNamePart = ": Missing parameter name for parameter value \""
	lineStartingAt           = "Invalid Mimedir file. Line starting at "
)

type parsedParameter struct {
	name   string
	values []string
}

type parsedLine struct {
	name       string
	parameters []*parsedParameter
	value      string
	hasValue   bool
	ignored    bool
}

func (l *parsedLine) parameter(name string) *parsedParameter {
	for _, parameter := range l.parameters {
		if parameter.name == name {
			return parameter
		}
	}

	return nil
}

type lineAssembler struct {
	options   Option
	startLine int
	result    parsedLine
	lastToken tokenKind
	lastParam *parsedParameter
}

func assembleLine(tokens []token, options Option, startLine int) (*parsedLine, error) {
	assembler := &lineAssembler{options: options, startLine: startLine}
	for _, current := range tokens {
		if err := assembler.consume(current); err != nil {
			return nil, err
		}
	}

	return assembler.finish()
}

func (a *lineAssembler) consume(current token) error {
	switch current.kind {
	case tokenParameterValue:
		return a.parameterValue(current)
	case tokenParameterName:
		a.parameterName(current.text)
	case tokenPropertyValue:
		a.result.value, a.result.hasValue = current.text, true
		a.lastToken = tokenPropertyValue
	case tokenPropertyName:
		a.result.name = ascii.Upper(current.text)
		a.lastToken = tokenPropertyName
	case tokenNone:
	}

	return nil
}

func (a *lineAssembler) parameterName(name string) {
	upperName := ascii.Upper(name)
	a.lastParam = a.result.parameter(upperName)
	if a.lastParam == nil {
		a.lastParam = &parsedParameter{name: upperName}
		a.result.parameters = append(a.result.parameters, a.lastParam)
	}

	a.lastToken = tokenParameterName
}

func (a *lineAssembler) parameterValue(current token) error {
	value := textformat.UnescapeParameter(unquote(current.text))
	if a.lastParam == nil {
		return a.orphanValue()
	}

	if current.leadByte == '=' && a.lastToken != tokenParameterName {
		return a.failure(missingParameterNamePart + current.text + "\"")
	}

	a.lastParam.values = mergeParameterValue(a.lastParam.values, value)
	a.lastToken = tokenParameterValue

	return nil
}

func (a *lineAssembler) orphanValue() error {
	if a.options&OptionIgnoreInvalidLines != 0 {
		a.lastToken = tokenParameterValue

		return nil
	}

	return a.failure(conventionsMessage)
}

func mergeParameterValue(existing []string, value string) []string {
	switch {
	case existing == nil:
		return []string{value}
	case len(existing) == 1 && existing[0] == value:
		return existing
	}

	return append(existing, value)
}

func unquote(text string) string {
	if text != "" && text[0] == quote {
		return text[1 : len(text)-1]
	}

	return text
}

func (a *lineAssembler) finish() (*parsedLine, error) {
	if a.result.name != "" {
		return &a.result, nil
	}

	if a.options&OptionIgnoreInvalidLines != 0 {
		a.result.ignored = true

		return &a.result, nil
	}

	return nil, a.failure(conventionsMessage)
}

func (a *lineAssembler) failure(suffix string) error {
	return vobject.NewParseError(lineStartingAt + strconv.Itoa(a.startLine) + suffix)
}
