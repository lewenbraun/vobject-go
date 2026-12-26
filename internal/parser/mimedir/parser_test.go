package mimedir

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/lewenbraun/vobject/internal/vobject"
)

func parseString(t *testing.T, input string, options Option) *vobject.Document {
	t.Helper()

	document, err := New(strings.NewReader(input), options).Parse()
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	return document
}

func TestParserComponents(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "crlf", input: "BEGIN:VCALENDAR\r\nEND:VCALENDAR", expected: "VCALENDAR"},
		{name: "lf", input: "BEGIN:VCALENDAR\nEND:VCALENDAR", expected: "VCALENDAR"},
		{name: "folded begin", input: "BEGIN:\r\n\tVCALENDAR\r\nE\r\n ND:VCALENDAR", expected: "VCALENDAR"},
		{name: "missing end", input: "BEGIN:VCALENDAR\r\nPROPNAME:propValue", expected: "VCALENDAR"},
		{name: "byte order mark", input: "\xEF\xBB\xBFBEGIN:VCALENDAR\r\nEND:VCALENDAR", expected: "VCALENDAR"},
		{name: "lowercase card", input: "begin:vcard\nend:vcard", expected: "VCARD"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := parseString(t, tt.input, 0).Name(); got != tt.expected {
				t.Errorf("root name = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestParserNestedComponents(t *testing.T) {
	t.Parallel()

	document := parseString(t, strings.Join([]string{
		"BEGIN:VCALENDAR", "BEGIN:VTIMEZONE", "BEGIN:DAYLIGHT", "END:DAYLIGHT", "END:VTIMEZONE", "END:VCALENDAR",
	}, "\r\n"), 0)

	timezone := document.Components()
	if len(timezone) != 1 || timezone[0].Name() != "VTIMEZONE" {
		t.Fatalf("components = %v", timezone)
	}

	if daylight := timezone[0].Components(); len(daylight) != 1 || daylight[0].Name() != "DAYLIGHT" {
		t.Fatalf("nested components = %v", daylight)
	}
}

func TestParserErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "corrupt end", input: "BEGIN:VCALENDAR\r\nEND:FOO", expected: `Invalid MimeDir file. expected: "END:VCALENDAR" got: "END:FOO"`},
		{name: "corrupt sub end", input: "BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nEND:FOO\r\nEND:VCALENDAR", expected: `Invalid MimeDir file. expected: "END:VEVENT" got: "END:FOO"`},
		{name: "unknown document", input: "BEGIN:FOO\r\nEND:FOO", expected: "This parser only supports VCARD and VCALENDAR files"},
		{name: "empty input", input: "", expected: "End of document reached prematurely"},
		{name: "underscore in name", input: "BEGIN:VCALENDAR\r\nX_PROP:v\r\nEND:VCALENDAR", expected: "Invalid Mimedir file. Line starting at 2 did not follow iCalendar/vCard conventions"},
		{name: "missing parameter name", input: "BEGIN:VCARD\nVERSION:4.0\nFN;P1=value1; P2=value2:value\nEND:VCARD", expected: `Invalid Mimedir file. Line starting at 3: Missing parameter name for parameter value "value2"`},
		{name: "nested root", input: "BEGIN:VCARD\nBEGIN:VCARD\nEND:VCARD\nEND:VCARD", expected: `Invalid MimeDir file. Unexpected component: "BEGIN:VCARD" in document type VCARD`},
		{name: "unsupported charset", input: "BEGIN:VCARD\nVERSION:2.1\nFN;CHARSET=foobar:nothing\nEND:VCARD", expected: "Unsupported CHARSET: foobar"},
		{name: "broken rrule", input: "BEGIN:VCALENDAR\nBEGIN:VEVENT\nRRULE:FREQ\nEND:VEVENT\nEND:VCALENDAR", expected: "The supplied iCalendar RRULE part is incorrect: FREQ"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := New(strings.NewReader(tt.input), 0).Parse()
			if err == nil || err.Error() != tt.expected {
				t.Errorf("error = %v, want %q", err, tt.expected)
			}
		})
	}
}

func TestParserEndOfDocumentInsideComponent(t *testing.T) {
	t.Parallel()

	_, err := New(strings.NewReader("BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nSUMMARY:x"), 0).Parse()

	var endOfDocument *vobject.EndOfDocumentError
	if !errors.As(err, &endOfDocument) {
		t.Fatalf("error = %v, want EndOfDocumentError", err)
	}
}

func TestParserParameters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		line           string
		expectedValue  string
		parameter      string
		expectedParts  []string
		expectNameless bool
	}{
		{name: "simple", line: "PROPNAME;PARAMNAME=paramvalue:propValue", expectedValue: "propValue", parameter: "PARAMNAME", expectedParts: []string{"paramvalue"}},
		{name: "repeating", line: `PROPNAME;N=1;N=2;N=3,4;N="5",6;N="7,8";N=9,10;N=^'11^':propValue`, expectedValue: "propValue", parameter: "N", expectedParts: []string{"1", "2", "3", "4", "5", "6", "7,8", "9", "10", `"11"`}},
		{name: "nameless guessed", line: "PROPNAME;WORK;VOICE;PREF:propValue", expectedValue: "propValue", parameter: "TYPE", expectedParts: []string{"WORK", "VOICE", "PREF"}, expectNameless: true},
		{name: "extra colon", line: "PROPNAME;PARAMNAME=paramvalue:propValue:anotherrandomstring", expectedValue: "propValue:anotherrandomstring", parameter: "PARAMNAME", expectedParts: []string{"paramvalue"}},
		{name: "quoted colon", line: `PROPNAME;PARAMNAME="param:value":propValue`, expectedValue: "propValue", parameter: "PARAMNAME", expectedParts: []string{"param:value"}},
		{name: "rfc6868 newlines", line: "PROPNAME;PARAMNAME=paramvalue1^nvalue2^^nvalue3:propValue", expectedValue: "propValue", parameter: "PARAMNAME", expectedParts: []string{"paramvalue1\nvalue2^nvalue3"}},
		{name: "duplicate value kept once", line: "PROPNAME;TYPE=HOME;TYPE=HOME:propValue", expectedValue: "propValue", parameter: "TYPE", expectedParts: []string{"HOME"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			document := parseString(t, "BEGIN:VCALENDAR\r\n"+tt.line+"\r\nEND:VCALENDAR", 0)
			property := document.FirstProperty("PROPNAME")
			if property == nil || property.String() != tt.expectedValue {
				t.Fatalf("property = %v", property)
			}

			parameter := property.Parameter(tt.parameter)
			if parameter == nil || !slices.Equal(parameter.Parts(), tt.expectedParts) || parameter.IsNameless() != tt.expectNameless {
				t.Errorf("parameter %s = %v, want %v", tt.parameter, parameter, tt.expectedParts)
			}
		})
	}
}

func TestParserOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		options  Option
		expected string
	}{
		{
			name:     "forgiving accepts underscores",
			input:    "BEGIN:VCALENDAR\r\nX_PROP:propValue\r\nEND:VCALENDAR",
			options:  OptionForgiving,
			expected: "BEGIN:VCALENDAR\r\nX_PROP:propValue\r\nEND:VCALENDAR\r\n",
		},
		{
			name:     "invalid lines ignored",
			input:    "BEGIN:VCALENDAR\r\nDESCRIPTION:propValue\r\nYes, a line without a colon\r\nEND:VCALENDAR",
			options:  OptionIgnoreInvalidLines,
			expected: "BEGIN:VCALENDAR\r\nDESCRIPTION:propValue\r\nEND:VCALENDAR\r\n",
		},
		{
			name:     "quoted printable soft breaks",
			input:    "BEGIN:VCARD\r\nLABEL;ENCODING=QUOTED-PRINTABLE:Aa=\r\n ch=\r\n en\r\nEND:VCARD",
			options:  0,
			expected: "BEGIN:VCARD\r\nLABEL;ENCODING=QUOTED-PRINTABLE:Aachen\r\nEND:VCARD\r\n",
		},
		{
			name:     "quoted printable microsoft folding",
			input:    "BEGIN:VCARD\r\nLABEL;ENCODING=QUOTED-PRINTABLE:Aachen=0D=0A=\r\nDeutschland:okay\r\nEND:VCARD",
			options:  OptionForgiving,
			expected: "BEGIN:VCARD\r\nLABEL;ENCODING=QUOTED-PRINTABLE:Aachen\\nDeutschland:okay\r\nEND:VCARD\r\n",
		},
		{
			name:     "inline latin1 charset",
			input:    "BEGIN:VCARD\r\nVERSION:2.1\r\nFN;CHARSET=ISO-8859-1:umlaut u - \xFC\r\nEND:VCARD",
			options:  0,
			expected: "BEGIN:VCARD\r\nVERSION:2.1\r\nFN;CHARSET=ISO-8859-1:umlaut u - \xC3\xBC\r\nEND:VCARD\r\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := parseString(t, tt.input, tt.options).Serialize(); got != tt.expected {
				t.Errorf("serialize = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestParserReadsSeveralDocuments(t *testing.T) {
	t.Parallel()

	parser := New(strings.NewReader("BEGIN:VCARD\nFN:A\nEND:VCARD\nBEGIN:VCARD\nFN:B\nEND:VCARD\n"), 0)
	names := []string{}
	for {
		document, err := parser.Parse()
		if err != nil {
			break
		}

		names = append(names, document.FirstProperty("FN").String())
	}

	if !slices.Equal(names, []string{"A", "B"}) {
		t.Errorf("documents = %v", names)
	}
}
