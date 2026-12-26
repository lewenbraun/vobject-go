package mimedir

import (
	"strings"
	"unicode/utf8"
)

const windows1252ControlStart = 0x80

var windows1252ControlBlock = [...]rune{
	0x20AC, 0x0081, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
	0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0x008D, 0x017D, 0x008F,
	0x0090, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
	0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0x009D, 0x017E, 0x0178,
}

func DecodeISO88591(raw string) string {
	return decodeSingleByte(raw, func(current byte) rune { return rune(current) })
}

func DecodeWindows1252(raw string) string {
	return decodeSingleByte(raw, windows1252Rune)
}

func windows1252Rune(current byte) rune {
	if current >= windows1252ControlStart && current < windows1252ControlStart+byte(len(windows1252ControlBlock)) {
		return windows1252ControlBlock[current-windows1252ControlStart]
	}

	return rune(current)
}

func decodeSingleByte(raw string, lookup func(byte) rune) string {
	var builder strings.Builder
	builder.Grow(len(raw) * utf8.UTFMax)
	for index := range len(raw) {
		builder.WriteRune(lookup(raw[index]))
	}

	return builder.String()
}
