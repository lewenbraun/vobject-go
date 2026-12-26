package mimedir

import (
	"fmt"
	"strings"
)

const (
	quotedPrintableLineLimit = 75
	quotedPrintableSoftBreak = "=\r\n "
	printableLow             = 32
	printableHigh            = 126
)

func EncodeQuotedPrintableLine(prefix, value string) string {
	encoder := quotedPrintableEncoder{currentLine: prefix, hasLine: true}
	for index := range len(value) {
		encoder.add(value[index])
	}

	return encoder.finish()
}

type quotedPrintableEncoder struct {
	output      strings.Builder
	currentLine string
	hasLine     bool
}

func (e *quotedPrintableEncoder) add(current byte) {
	e.currentLine += encodeQuotedPrintableByte(current)
	e.hasLine = true
	if len(e.currentLine) >= quotedPrintableLineLimit {
		e.output.WriteString(e.currentLine + quotedPrintableSoftBreak)
		e.currentLine = ""
		e.hasLine = false
	}
}

func (e *quotedPrintableEncoder) finish() string {
	if e.hasLine {
		e.output.WriteString(e.currentLine + lineBreak)
	}

	return e.output.String()
}

func encodeQuotedPrintableByte(current byte) string {
	if current >= printableLow && current <= printableHigh {
		return string(current)
	}

	return fmt.Sprintf("=%02X", current)
}
