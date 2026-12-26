package vobject

import "testing"

func TestParameterSerialize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		version  string
		build    func(root *Document) *Parameter
		expected string
	}{
		{
			name:     "plain",
			build:    func(root *Document) *Parameter { return NewParameter(root, "type", []string{"home"}) },
			expected: "TYPE=home",
		},
		{
			name:     "several values",
			build:    func(root *Document) *Parameter { return NewParameter(root, "TYPE", []string{"HOME", "WORK"}) },
			expected: "TYPE=HOME,WORK",
		},
		{
			name:     "quoted when special",
			build:    func(root *Document) *Parameter { return NewParameter(root, "X", []string{"a:b", "c+d", `e"f`}) },
			expected: `X="a:b","c+d","e^'f"`,
		},
		{
			name:     "no value",
			build:    func(root *Document) *Parameter { return NewParameter(root, "X", nil) },
			expected: "X=",
		},
		{
			name:     "nameless in vcard 3.0",
			version:  "3.0",
			build:    func(root *Document) *Parameter { return NewNamelessParameter(root, "HOME") },
			expected: "TYPE=HOME",
		},
		{
			name:     "nameless in vcard 2.1",
			version:  "2.1",
			build:    func(root *Document) *Parameter { return NewNamelessParameter(root, "HOME") },
			expected: "HOME",
		},
		{
			name:     "unguessable nameless keeps the token as name",
			version:  "2.1",
			build:    func(root *Document) *Parameter { return NewNamelessParameter(root, "foo") },
			expected: "FOO=",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			root := newCard(t)
			if tt.version != "" {
				addProperty(root, &root.Component, "VERSION", "", tt.version)
			}

			if got := tt.build(root).Serialize(); got != tt.expected {
				t.Errorf("Serialize = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestParameterHas(t *testing.T) {
	t.Parallel()

	parameter := NewParameter(newCard(t), "TYPE", []string{"Home", "WORK"})
	if !parameter.Has("home") || !parameter.Has("work") || parameter.Has("cell") {
		t.Error("Has is not case-insensitive")
	}
}

func TestPropertyParameters(t *testing.T) {
	t.Parallel()

	root := newCard(t)
	property := NewProperty(root, "TEL", "", rawCodec{})
	property.AddParameter("TYPE", []string{"HOME"})
	property.AddParameter("type", []string{"VOICE"})
	property.AddNamelessParameter("PREF")
	property.SetParameter("X-ORDER", []string{"1"})
	property.SetParameter("TYPE", []string{"CELL"})

	if got := property.Parameter("TYPE").Value(); got != "CELL" {
		t.Errorf("TYPE = %q, want replaced value", got)
	}

	if got := len(property.Parameters()); got != 2 {
		t.Errorf("parameter count = %d, want 2", got)
	}
}
