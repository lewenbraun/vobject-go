package mimedir

import (
	"errors"
	"io"

	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/schema"
	"github.com/lewenbraun/vobject/internal/vobject"
)

type Option uint8

const (
	OptionForgiving Option = 1 << iota
	OptionIgnoreInvalidLines
)

const (
	beginPrefix          = "BEGIN:"
	endPrefix            = "END:"
	byteOrderMark        = "\xEF\xBB\xBF"
	beginCalendar        = "BEGIN:VCALENDAR"
	beginCard            = "BEGIN:VCARD"
	unsupportedDocument  = "This parser only supports VCARD and VCALENDAR files"
	invalidFilePrefix    = "Invalid MimeDir file. "
	unexpectedComponent  = "Unexpected component: \""
	unexpectedInDocument = "\" in document type "
)

type Parser struct {
	lines   *lineReader
	options Option
	charset string
	root    *vobject.Document
}

func New(input io.Reader, options Option) *Parser {
	return &Parser{lines: newLineReader(input), options: options, charset: charsetUTF8}
}

func (p *Parser) Parse() (*vobject.Document, error) {
	p.root = nil
	firstLine, err := p.lines.readLine()
	if err != nil {
		return nil, err
	}

	if err := p.openDocument(firstLine); err != nil {
		return nil, err
	}

	closingLine, err := p.readChildrenInto(&p.root.Component, true)
	if err != nil {
		return nil, err
	}

	return p.root, p.checkClosingLine(closingLine, p.root.Name())
}

func (p *Parser) openDocument(firstLine string) error {
	switch ascii.Upper(stripByteOrderMark(firstLine)) {
	case beginCalendar:
		p.root = schema.Calendar.NewDocument()
	case beginCard:
		p.root = schema.Card.NewDocument()
	default:
		return vobject.NewParseError(unsupportedDocument)
	}

	return nil
}

func stripByteOrderMark(line string) string {
	if len(line) >= len(byteOrderMark) && line[:len(byteOrderMark)] == byteOrderMark {
		return line[len(byteOrderMark):]
	}

	return line
}

func (p *Parser) readChildrenInto(component *vobject.Component, toleratesEOF bool) (string, error) {
	for {
		line, err := p.readComponentLine(component, toleratesEOF)
		if err != nil {
			return "", err
		}

		if isEndLine(line) {
			return line, nil
		}

		if err := p.parseLineInto(component, line); err != nil {
			return "", err
		}
	}
}

func (p *Parser) readComponentLine(component *vobject.Component, toleratesEOF bool) (string, error) {
	line, err := p.lines.readLine()
	var endOfDocument *vobject.EndOfDocumentError
	if toleratesEOF && errors.As(err, &endOfDocument) {
		return endPrefix + component.Name(), nil
	}

	return line, err
}

func isEndLine(line string) bool {
	return ascii.Upper(prefixOf(line, len(endPrefix))) == endPrefix
}

func prefixOf(line string, width int) string {
	if len(line) < width {
		return line
	}

	return line[:width]
}

func (p *Parser) checkClosingLine(line, expectedName string) error {
	actualName := ascii.Upper(line[len(endPrefix):])
	if actualName != expectedName {
		return vobject.NewParseError(invalidFilePrefix + "expected: \"END:" + expectedName + "\" got: \"END:" + actualName + "\"")
	}

	return nil
}

func (p *Parser) parseLineInto(parent *vobject.Component, line string) error {
	if ascii.Upper(prefixOf(line, len(beginPrefix))) == beginPrefix {
		component, err := p.parseComponent(line[len(beginPrefix):], line)
		if err != nil {
			return err
		}

		parent.Add(component)

		return nil
	}

	property, err := p.readProperty(line)
	if err != nil || property == nil {
		return err
	}

	parent.Add(property)

	return nil
}

func (p *Parser) parseComponent(name, line string) (*vobject.Component, error) {
	if name == p.root.Name() {
		return nil, vobject.NewParseError(invalidFilePrefix + unexpectedComponent + line + unexpectedInDocument + p.root.Name())
	}

	component := p.root.CreateComponent(name)
	closingLine, err := p.readChildrenInto(component, false)
	if err != nil {
		return nil, err
	}

	return component, p.checkClosingLine(closingLine, component.Name())
}
