package mimedir

import "strings"

const (
	backslash        = '\\'
	escapedNewline   = `\n`
	escapedBackslash = `\\`
	escapedSemi      = `\;`
	escapedComma     = `\,`
)

func UnescapeValue(input, delimiter string) []string {
	splitter := valueSplitter{input: input, delimiter: delimiter}
	for splitter.position < len(input) {
		splitter.step()
	}

	splitter.finishPart()

	return splitter.parts
}

type valueSplitter struct {
	input     string
	delimiter string
	position  int
	current   strings.Builder
	parts     []string
}

func (s *valueSplitter) step() {
	if escaped, ok := s.escapeAt(s.position); ok {
		s.current.WriteString(escaped)
		s.position += 2

		return
	}

	if s.delimiter != "" && strings.HasPrefix(s.input[s.position:], s.delimiter) {
		s.finishPart()
		s.position += len(s.delimiter)

		return
	}

	s.current.WriteByte(s.input[s.position])
	s.position++
}

func (s *valueSplitter) escapeAt(position int) (string, bool) {
	if s.input[position] != backslash || position+1 >= len(s.input) {
		return "", false
	}

	switch s.input[position+1] {
	case backslash:
		return `\`, true
	case 'N', 'n':
		return "\n", true
	case ';':
		return ";", true
	case ',':
		return ",", true
	}

	return "", false
}

func (s *valueSplitter) finishPart() {
	s.parts = append(s.parts, s.current.String())
	s.current.Reset()
}

var textEscaper = strings.NewReplacer(
	`\`, escapedBackslash,
	";", escapedSemi,
	",", escapedComma,
	"\n", escapedNewline,
	"\r", "",
)

func EscapeText(value string) string {
	return textEscaper.Replace(value)
}

var parameterEscaper = strings.NewReplacer(
	"^", "^^",
	"\n", "^n",
	`"`, "^'",
)

func NeedsParameterQuoting(value string) bool {
	return strings.ContainsAny(value, "\n\":;^,+")
}

func QuoteParameter(value string) string {
	return `"` + parameterEscaper.Replace(value) + `"`
}

func UnescapeParameter(value string) string {
	var builder strings.Builder
	position := 0
	for position < len(value) {
		replacement, width := parameterEscapeAt(value, position)
		builder.WriteString(replacement)
		position += width
	}

	return builder.String()
}

func parameterEscapeAt(value string, position int) (string, int) {
	if value[position] != '^' || position+1 >= len(value) {
		return value[position : position+1], 1
	}

	switch value[position+1] {
	case 'n':
		return "\n", 2
	case '^':
		return "^", 2
	case '\'':
		return `"`, 2
	}

	return "^", 1
}
