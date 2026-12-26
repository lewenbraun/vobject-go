package value

import (
	"slices"
	"strings"

	"github.com/lewenbraun/vobject/internal/mimedir"
	"github.com/lewenbraun/vobject/internal/vobject"
)

type Nested [][]string

func (n Nested) Parts() []string {
	parts := make([]string, 0, len(n))
	for _, group := range n {
		parts = append(parts, strings.Join(group, listDelimiter))
	}

	return parts
}

func (n Nested) Clone() vobject.Value {
	copied := make(Nested, 0, len(n))
	for _, group := range n {
		copied = append(copied, slices.Clone(group))
	}

	return copied
}

func (n Nested) encoded() []string {
	parts := make([]string, 0, len(n))
	for _, group := range n {
		escaped := make([]string, 0, len(group))
		for _, item := range group {
			escaped = append(escaped, mimedir.EscapeText(item))
		}

		parts = append(parts, strings.Join(escaped, listDelimiter))
	}

	return parts
}

func nestedFromJSON(values []any) (Nested, bool) {
	hasGroup := false
	nested := make(Nested, 0, len(values))
	for _, item := range values {
		group, isGroup := item.([]any)
		if !isGroup {
			nested = append(nested, []string{vobject.JSONText(item)})

			continue
		}

		hasGroup = true
		nested = append(nested, TextsOf(group))
	}

	return nested, hasGroup
}

func TextsOf(items []any) []string {
	texts := make([]string, 0, len(items))
	for _, item := range items {
		texts = append(texts, vobject.JSONText(item))
	}

	return texts
}
