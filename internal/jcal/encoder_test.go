package jcal

import (
	"errors"
	"math"
	"testing"

	"github.com/lewenbraun/vobject/internal/vobject"
)

func encode(t *testing.T, tree any, pretty bool) string {
	t.Helper()

	encoded, err := Encode(tree, pretty)
	if err != nil {
		t.Fatal(err)
	}

	return encoded
}

func TestEncodeEscapesStringsLikePHP(t *testing.T) {
	cases := map[string]string{
		"a/b":      `"a\/b"`,
		"é":        `"\u00e9"`,
		"😀":        `"\ud83d\ude00"`,
		"tab\tend": `"tab\tend"`,
		"\x01":     `"\u0001"`,
		`q"b\`:     `"q\"b\\"`,
		"line\n":   `"line\n"`,
	}
	for input, want := range cases {
		if got := encode(t, input, false); got != want {
			t.Errorf("%q: got %s, want %s", input, got, want)
		}
	}
}

func TestEncodeNumbersLikePHP(t *testing.T) {
	cases := map[string]any{
		"1":        1.0,
		"-0":       math.Copysign(0, -1),
		"0.1":      0.1,
		"1.5":      1.5,
		"1.0e+25":  1e25,
		"1.0e-5":   0.00001,
		"3":        int64(3),
		"true":     true,
		"null":     nil,
		"12345678": vobject.JSONNumber("12345678"),
	}
	for want, input := range cases {
		if got := encode(t, input, false); got != want {
			t.Errorf("%v: got %s, want %s", input, got, want)
		}
	}
}

func TestEncodePrettyUsesFourSpaces(t *testing.T) {
	object := vobject.NewJSONObject()
	object.Set("freq", "DAILY")
	object.Set("count", int64(3))
	tree := []any{"rrule", object, []any{}, vobject.NewJSONObject()}
	want := "[\n    \"rrule\",\n    {\n        \"freq\": \"DAILY\",\n        \"count\": 3\n    },\n    [],\n    {}\n]"
	if got := encode(t, tree, true); got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	if got := encode(t, tree, false); got != `["rrule",{"freq":"DAILY","count":3},[],{}]` {
		t.Errorf("compact form: got %s", got)
	}
}

func TestEncodeRejectsInvalidUTF8(t *testing.T) {
	_, err := Encode([]any{"ok", "bad\xff"}, false)
	if !errors.Is(err, ErrInvalidUTF8) {
		t.Fatalf("got %v, want ErrInvalidUTF8", err)
	}
}

func TestParseTreeKeepsObjectKeyOrderAndNumbers(t *testing.T) {
	tree, err := ParseTreeText(`["x",{"b":1,"a":[1.5,"s",null,true]},"t"]`)
	if err != nil {
		t.Fatal(err)
	}

	if got := encode(t, tree, false); got != `["x",{"b":1,"a":[1.5,"s",null,true]},"t"]` {
		t.Errorf("round trip changed the tree: %s", got)
	}
}
