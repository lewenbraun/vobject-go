package app

import (
	"strconv"
	"strings"

	"github.com/lewenbraun/vobject/internal/value"
	"github.com/lewenbraun/vobject/internal/value/ical"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	beginKeyword         = "BEGIN"
	endKeyword           = "END"
	nameSeparator        = ":"
	parameterSeparator   = ";"
	groupSeparator       = "."
	subValueSeparator    = ","
	binaryStrippedPrefix = "embedded binary stripped. ("
	binaryStrippedSuffix = " bytes)"
)

var coloredEscapes = strings.NewReplacer(
	`\`, colorizeResetTo(colorPurple, `\\`, colorGreen),
	";", colorizeResetTo(colorPurple, `\;`, colorGreen),
	",", colorizeResetTo(colorPurple, `\,`, colorGreen),
	"\n", colorizeResetTo(colorPurple, "\\n\n\t", colorGreen),
	"\r", "",
)

func colorCommand(cli *CLI, document *vobject.Document) (int, error) {
	var builder strings.Builder
	writeColoredComponent(&builder, &document.Component)
	cli.write(builder.String())

	return exitOK, nil
}

func writeColoredComponent(builder *strings.Builder, component *vobject.Component) {
	writeColoredBoundary(builder, beginKeyword, component.Name())
	for _, child := range component.SortedChildren() {
		switch typed := child.(type) {
		case *vobject.Component:
			writeColoredComponent(builder, typed)
		case *vobject.Property:
			writeColoredProperty(builder, typed)
		}
	}

	writeColoredBoundary(builder, endKeyword, component.Name())
}

func writeColoredBoundary(builder *strings.Builder, keyword, name string) {
	builder.WriteString(colorize(colorCyan, keyword))
	builder.WriteString(colorize(colorRed, nameSeparator))
	builder.WriteString(colorize(colorYellow, name+"\n"))
}

func writeColoredProperty(builder *strings.Builder, property *vobject.Property) {
	if property.Group() != "" {
		builder.WriteString(colorize(colorDefault, property.Group()))
		builder.WriteString(colorize(colorRed, groupSeparator))
	}

	builder.WriteString(colorize(colorYellow, property.Name()))
	for _, parameter := range property.Parameters() {
		builder.WriteString(colorize(colorRed, parameterSeparator))
		builder.WriteString(colorize(colorBlue, parameter.Serialize()))
	}

	builder.WriteString(colorize(colorRed, nameSeparator))
	writeColoredValue(builder, property)
	builder.WriteString(colorize(colorDefault, "\n"))
}

func writeColoredValue(builder *strings.Builder, property *vobject.Property) {
	if _, isBinary := property.Codec().(value.Binary); isBinary {
		size := strconv.Itoa(len(property.String()))
		builder.WriteString(colorize(colorDefault, binaryStrippedPrefix+size+binaryStrippedSuffix))

		return
	}

	for index, group := range subValueGroups(property) {
		if index > 0 {
			builder.WriteString(colorize(colorRed, property.Delimiter()))
		}

		writeColoredGroup(builder, group)
	}
}

func writeColoredGroup(builder *strings.Builder, group []string) {
	for index, subValue := range group {
		if index > 0 {
			builder.WriteString(colorize(colorRed, subValueSeparator))
		}

		builder.WriteString(colorize(colorGreen, coloredEscapes.Replace(subValue)))
	}
}

func subValueGroups(property *vobject.Property) [][]string {
	switch typed := property.Value().(type) {
	case value.Nested:
		return typed
	case ical.Rule:
		return ruleGroups(typed)
	}

	groups := [][]string{}
	for _, part := range property.Parts() {
		groups = append(groups, []string{part})
	}

	return groups
}

func ruleGroups(rule ical.Rule) [][]string {
	groups := make([][]string, 0, len(rule))
	for _, part := range rule {
		groups = append(groups, part.Values)
	}

	return groups
}
