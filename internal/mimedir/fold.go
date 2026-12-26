package mimedir

import "strings"

const (
	firstLineLimit = 75
	nextLineLimit  = 74
	lineBreak      = "\r\n"
	foldMarker     = "\r\n "
)

func Fold(line string) string {
	if line == "" {
		return ""
	}

	var builder strings.Builder
	position := 0
	for position < len(line) {
		position = foldStep(line, position, &builder)
	}

	folded := builder.String()

	return folded[:len(folded)-1]
}

func foldStep(line string, position int, builder *strings.Builder) int {
	if line[position] == '\n' {
		builder.WriteByte('\n')

		return position + 1
	}

	width := chunkWidth(line, position)
	if width == 0 {
		builder.WriteByte(line[position])

		return position + 1
	}

	builder.WriteString(line[position : position+width])
	builder.WriteString(foldMarker)

	return position + width
}

func chunkWidth(line string, position int) int {
	limit := nextLineLimit
	if position == 0 {
		limit = firstLineLimit
	}

	width := min(limit, len(line)-position)
	if newline := strings.IndexByte(line[position:position+width], '\n'); newline >= 0 {
		width = newline
	}

	for width > 0 && isContinuationByte(line, position+width) {
		width--
	}

	return width
}

func isContinuationByte(line string, position int) bool {
	return position < len(line) && line[position] >= 0x80 && line[position] <= 0xBF
}
