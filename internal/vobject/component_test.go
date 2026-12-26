package vobject

import (
	"slices"
	"testing"
)

type rawCodec struct{}

func (rawCodec) ValueType(*Property) ValueType { return ValueText }

func (rawCodec) Delimiter(string) string { return "" }

func (rawCodec) DecodeRaw(property *Property, raw string) error {
	property.SetValue(Parts{raw})

	return nil
}

func (rawCodec) EncodeRaw(property *Property) string { return property.String() }

func (rawCodec) AssignParts(property *Property, parts []string) { property.SetValue(Parts(parts)) }

type rawFactory struct{}

func (rawFactory) NewComponent(root *Document, name string) *Component {
	return NewComponent(root, name)
}

func (rawFactory) NewProperty(root *Document, name, _ string) *Property {
	return NewProperty(root, name, "", rawCodec{})
}

func newCard(t *testing.T) *Document {
	t.Helper()

	return NewDocument(FamilyCard, rawFactory{})
}

func addProperty(document *Document, parent *Component, name, group, value string) *Property {
	property := NewProperty(document, name, group, rawCodec{})
	property.SetValue(Parts{value})
	parent.Add(property)

	return property
}

func nodeNames(nodes []Node) []string {
	collected := make([]string, 0, len(nodes))
	for _, node := range nodes {
		collected = append(collected, node.Name())
	}

	return collected
}

func TestComponentSelect(t *testing.T) {
	t.Parallel()

	document := newCard(t)
	addProperty(document, &document.Component, "EMAIL", "", "plain@example.org")
	addProperty(document, &document.Component, "EMAIL", "home", "home@example.org")
	addProperty(document, &document.Component, "TEL", "home", "123")

	tests := []struct {
		name     string
		selector string
		expected []string
	}{
		{name: "by name", selector: "email", expected: []string{"plain@example.org", "home@example.org"}},
		{name: "by group and name", selector: "HOME.EMAIL", expected: []string{"home@example.org"}},
		{name: "ungrouped only", selector: ".EMAIL", expected: []string{"plain@example.org"}},
		{name: "group only", selector: "HOME.", expected: []string{"home@example.org", "123"}},
		{name: "missing", selector: "FN", expected: []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			values := []string{}
			for _, node := range document.Select(tt.selector) {
				values = append(values, node.(*Property).String())
			}

			if !slices.Equal(values, tt.expected) {
				t.Errorf("Select(%q) = %v, want %v", tt.selector, values, tt.expected)
			}
		})
	}
}

func TestComponentChildrenGroupedByName(t *testing.T) {
	t.Parallel()

	document := newCard(t)
	addProperty(document, &document.Component, "TEL", "", "1")
	addProperty(document, &document.Component, "EMAIL", "", "a")
	addProperty(document, &document.Component, "TEL", "", "2")

	if got := nodeNames(document.Children()); !slices.Equal(got, []string{"TEL", "TEL", "EMAIL"}) {
		t.Errorf("Children = %v", got)
	}

	document.RemoveNamed("tel")
	addProperty(document, &document.Component, "TEL", "", "3")

	if got := nodeNames(document.Children()); !slices.Equal(got, []string{"EMAIL", "TEL"}) {
		t.Errorf("Children after remove = %v", got)
	}
}

func TestComponentRemove(t *testing.T) {
	t.Parallel()

	document := newCard(t)
	first := addProperty(document, &document.Component, "TEL", "", "1")
	second := addProperty(document, &document.Component, "TEL", "", "2")

	if err := document.Remove(first); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	if err := document.Remove(first); err == nil {
		t.Error("removing twice should fail")
	}

	if got := document.Select("TEL"); len(got) != 1 || got[0] != second {
		t.Errorf("remaining = %v", got)
	}
}

func TestComponentSerializeOrder(t *testing.T) {
	t.Parallel()

	calendar := NewDocument(FamilyCalendar, rawFactory{})
	calendar.Add(NewComponent(calendar, "VEVENT"))
	addProperty(calendar, &calendar.Component, "PRODID", "", "x")
	calendar.Add(NewComponent(calendar, "VTIMEZONE"))
	addProperty(calendar, &calendar.Component, "VERSION", "", "2.0")

	expected := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:x\r\nBEGIN:VTIMEZONE\r\nEND:VTIMEZONE\r\nBEGIN:VEVENT\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
	if got := calendar.Serialize(); got != expected {
		t.Errorf("Serialize = %q, want %q", got, expected)
	}
}

func TestDocumentKind(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		family   Family
		version  string
		expected Kind
	}{
		{name: "calendar", family: FamilyCalendar, version: "", expected: KindICalendar20},
		{name: "card without version", family: FamilyCard, version: "", expected: KindUnknown},
		{name: "card 2.1", family: FamilyCard, version: "2.1", expected: KindVCard21},
		{name: "card 3.0", family: FamilyCard, version: "3.0", expected: KindVCard30},
		{name: "card 4.0", family: FamilyCard, version: "4.0", expected: KindVCard40},
		{name: "card odd version", family: FamilyCard, version: "9.9", expected: KindUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			document := NewDocument(tt.family, rawFactory{})
			if tt.version != "" {
				addProperty(document, &document.Component, "VERSION", "", tt.version)
			}

			if got := document.Kind(); got != tt.expected {
				t.Errorf("Kind = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestDocumentKindIsCachedOnceKnown(t *testing.T) {
	t.Parallel()

	document := newCard(t)
	addProperty(document, &document.Component, "VERSION", "", "3.0")
	_ = document.Kind()
	document.RemoveNamed("VERSION")

	if got := document.Kind(); got != KindVCard30 {
		t.Errorf("Kind after removal = %q, want cached vcard 3.0", got)
	}
}
