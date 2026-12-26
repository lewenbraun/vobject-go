package jcal

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/lewenbraun/vobject/internal/coerce"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	prettyIndent = "    "
	nullLiteral  = "null"
	trueLiteral  = "true"
	falseLiteral = "false"
)

var ErrInvalidUTF8 = errors.New("jcal: malformed utf-8 in string")

type encoder struct {
	pretty  bool
	builder strings.Builder
}

func Encode(tree any, pretty bool) (string, error) {
	writer := &encoder{pretty: pretty}
	if err := writer.value(tree, 0); err != nil {
		return "", err
	}

	return writer.builder.String(), nil
}

func (e *encoder) value(item any, depth int) error {
	switch typed := item.(type) {
	case nil:
		e.builder.WriteString(nullLiteral)
	case bool:
		e.boolean(typed)
	case string:
		return e.text(typed)
	case int64:
		e.builder.WriteString(strconv.FormatInt(typed, 10))
	case float64:
		e.builder.WriteString(coerce.FormatFloatJSON(typed))
	case vobject.JSONNumber:
		e.builder.WriteString(string(typed))
	case []any:
		return e.list(typed, depth)
	case *vobject.JSONObject:
		return e.object(typed, depth)
	default:
		return fmt.Errorf("jcal: cannot encode %T", item)
	}

	return nil
}

func (e *encoder) boolean(flag bool) {
	if flag {
		e.builder.WriteString(trueLiteral)

		return
	}

	e.builder.WriteString(falseLiteral)
}

func (e *encoder) list(items []any, depth int) error {
	if len(items) == 0 {
		e.builder.WriteString("[]")

		return nil
	}

	e.builder.WriteByte('[')
	for index, item := range items {
		e.separator(index, depth+1)
		if err := e.value(item, depth+1); err != nil {
			return err
		}
	}

	e.closing(']', depth)

	return nil
}

func (e *encoder) object(object *vobject.JSONObject, depth int) error {
	if len(object.Keys) == 0 {
		e.builder.WriteString("{}")

		return nil
	}

	e.builder.WriteByte('{')
	for index, key := range object.Keys {
		e.separator(index, depth+1)
		if err := e.text(key); err != nil {
			return err
		}

		e.builder.WriteByte(':')
		if e.pretty {
			e.builder.WriteByte(' ')
		}

		if err := e.value(object.Values[key], depth+1); err != nil {
			return err
		}
	}

	e.closing('}', depth)

	return nil
}

func (e *encoder) separator(index, depth int) {
	if index > 0 {
		e.builder.WriteByte(',')
	}

	e.newline(depth)
}

func (e *encoder) closing(bracket byte, depth int) {
	e.newline(depth)
	e.builder.WriteByte(bracket)
}

func (e *encoder) newline(depth int) {
	if !e.pretty {
		return
	}

	e.builder.WriteByte('\n')
	e.builder.WriteString(strings.Repeat(prettyIndent, depth))
}

func (e *encoder) text(text string) error {
	if !utf8.ValidString(text) {
		return ErrInvalidUTF8
	}

	e.builder.WriteByte('"')
	for _, character := range text {
		e.character(character)
	}

	e.builder.WriteByte('"')

	return nil
}

func (e *encoder) character(character rune) {
	switch character {
	case '"':
		e.builder.WriteString(`\"`)
	case '\\':
		e.builder.WriteString(`\\`)
	case '/':
		e.builder.WriteString(`\/`)
	case '\b':
		e.builder.WriteString(`\b`)
	case '\f':
		e.builder.WriteString(`\f`)
	case '\n':
		e.builder.WriteString(`\n`)
	case '\r':
		e.builder.WriteString(`\r`)
	case '\t':
		e.builder.WriteString(`\t`)
	default:
		e.plainCharacter(character)
	}
}

func (e *encoder) plainCharacter(character rune) {
	if character >= ' ' && character < utf8.RuneSelf {
		e.builder.WriteRune(character)

		return
	}

	if character < utf8.RuneSelf || character <= 0xFFFF {
		fmt.Fprintf(&e.builder, `\u%04x`, character)

		return
	}

	high, low := utf16.EncodeRune(character)
	fmt.Fprintf(&e.builder, `\u%04x\u%04x`, high, low)
}
