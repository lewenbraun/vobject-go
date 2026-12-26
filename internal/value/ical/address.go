package ical

import (
	"strings"

	"github.com/lewenbraun/vobject/internal/ascii"
)

const (
	mailtoScheme    = "mailto"
	schemeSeparator = ":"
)

func NormalizedAddress(text string) string {
	index := strings.Index(text, schemeSeparator)
	if index <= 0 {
		return text
	}

	scheme := ascii.Lower(text[:index])
	rest := text[index+1:]
	if scheme == mailtoScheme {
		rest = ascii.Lower(rest)
	}

	return scheme + schemeSeparator + rest
}
