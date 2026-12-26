package mimedir

import (
	"strings"

	"github.com/lewenbraun/vobject/internal/ascii"
	textformat "github.com/lewenbraun/vobject/internal/mimedir"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	charsetUTF8        = "UTF-8"
	charsetLatin1      = "iso-8859-1"
	charsetWindows1252 = "windows-1252"
	unsupportedCharset = "Unsupported CHARSET: "
)

func (p *Parser) readProperty(line string) (*vobject.Property, error) {
	parsed, err := assembleLine(tokenize(line, p.options&OptionForgiving != 0), p.options, p.lines.startLine)
	if err != nil || parsed.ignored {
		return nil, err
	}

	property := p.root.CreateProperty(parsed.name, valueTypeOf(parsed))
	property.SetLineIndex(p.lines.startLine)
	attachParameters(property, parsed.parameters)

	return property, p.assignValue(property, parsed.value)
}

func valueTypeOf(parsed *parsedLine) string {
	parameter := parsed.parameter(names.ParamValue)
	if parameter == nil || parameter.values == nil {
		return ""
	}

	return strings.Join(parameter.values, ",")
}

func attachParameters(property *vobject.Property, parameters []*parsedParameter) {
	nameless := []string{}
	for _, parameter := range parameters {
		if parameter.values == nil {
			nameless = append(nameless, parameter.name)

			continue
		}

		property.AddParameter(parameter.name, parameter.values)
	}

	for _, name := range nameless {
		property.AddNamelessParameter(name)
	}
}

func (p *Parser) assignValue(property *vobject.Property, rawValue string) error {
	if encoding := property.Parameter(names.ParamEncoding); encoding != nil && ascii.Upper(encoding.Value()) == names.EncodingQuotedPrintable {
		property.DecodeQuotedPrintable(p.extractQuotedPrintableValue())

		return nil
	}

	decoded, err := p.decodeCharset(property, rawValue)
	if err != nil {
		return err
	}

	return property.DecodeRaw(decoded)
}

func (p *Parser) decodeCharset(property *vobject.Property, rawValue string) (string, error) {
	charset := p.charset
	charsetParameter := property.Parameter(names.ParamCharset)
	if p.root.Kind() == vobject.KindVCard21 && charsetParameter != nil {
		charset = charsetParameter.Value()
	}

	switch ascii.Lower(charset) {
	case ascii.Lower(charsetUTF8):
		return rawValue, nil
	case charsetWindows1252:
		return textformat.DecodeWindows1252(rawValue), nil
	case charsetLatin1:
		return textformat.DecodeISO88591(rawValue), nil
	}

	return "", vobject.NewParseError(unsupportedCharset + parameterText(charsetParameter))
}

func parameterText(parameter *vobject.Parameter) string {
	if parameter == nil {
		return ""
	}

	return parameter.Value()
}

func (p *Parser) extractQuotedPrintableValue() string {
	rawLine := p.lines.rawLine
	colon := strings.IndexByte(rawLine, ':')
	if colon < 1 {
		return ""
	}

	value := strings.ReplaceAll(rawLine[colon+1:], foldedLineJoin, "\n")
	if p.options&OptionForgiving == 0 {
		return value
	}

	for strings.HasSuffix(value, "=") && p.lines.hasBufferedLine() {
		if _, err := p.lines.readLine(); err != nil {
			break
		}

		value += "\n" + p.lines.rawLine
	}

	return value
}
