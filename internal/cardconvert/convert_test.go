package cardconvert

import (
	"strings"
	"testing"

	"github.com/lewenbraun/vobject/internal/parser/mimedir"
	"github.com/lewenbraun/vobject/internal/vobject"
)

func convertText(t *testing.T, text string, target vobject.Kind) string {
	t.Helper()

	document, err := mimedir.New(strings.NewReader(text), 0).Parse()
	if err != nil {
		t.Fatal(err)
	}

	converted, err := Convert(document, target)
	if err != nil {
		t.Fatal(err)
	}

	return strings.ReplaceAll(converted.Serialize(), "\r\n", "\n")
}

func TestConvertToVCard30MatchesReference(t *testing.T) {
	input := `BEGIN:VCARD
VERSION:4.0
FN:Steve
TEL;PREF=1;TYPE=HOME:+1 555
EMAIL;PREF=3:a@b
PHOTO:data:image/jpeg;base64,Zm9v
KIND:org
ANNIVERSARY:20100101
BDAY:--0506
END:VCARD
`
	want := `BEGIN:VCARD
VERSION:3.0
PRODID:-//Sabre//Sabre VObject 5.0.0//EN
FN:Steve
TEL;TYPE=PREF,HOME:+1 555
EMAIL:a@b
PHOTO;ENCODING=b;TYPE=JPEG:Zm9v
X-ABSHOWAS:COMPANY
ITEM1.X-ABDATE;VALUE=DATE-AND-OR-TIME:20100101
ITEM1.X-ABLABEL:_$!<Anniversary>!$_
X-ANNIVERSARY;VALUE=DATE-AND-OR-TIME:20100101
BDAY;X-APPLE-OMIT-YEAR=1604:1604-05-06
END:VCARD
`
	if got := convertText(t, input, vobject.KindVCard30); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestConvertToVCard40MatchesReference(t *testing.T) {
	input := `BEGIN:VCARD
VERSION:3.0
FN:Steve
TEL;TYPE=PREF,HOME,VOICE:+1 555
PHOTO;ENCODING=b;TYPE=JPEG:Zm9v
X-ABSHOWAS:COMPANY
X-ANNIVERSARY:20100101
ITEM1.X-ABDATE:20100101
ITEM1.X-ABLABEL:_$!<Anniversary>!$_
BDAY;X-APPLE-OMIT-YEAR=1604:1604-05-06
LABEL:dropped
END:VCARD
`
	want := `BEGIN:VCARD
VERSION:4.0
PRODID:-//Sabre//Sabre VObject 5.0.0//EN
FN:Steve
TEL;PREF=1;TYPE=HOME,VOICE:+1 555
PHOTO;VALUE=URI:data:image/jpeg;base64\,Zm9v
KIND:ORG
ANNIVERSARY;VALUE=UNKNOWN:20100101
BDAY:--05-06
END:VCARD
`
	if got := convertText(t, input, vobject.KindVCard40); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestConvertRejectsUnsupportedVersions(t *testing.T) {
	document, err := mimedir.New(strings.NewReader("BEGIN:VCARD\nVERSION:4.0\nEND:VCARD\n"), 0).Parse()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := Convert(document, vobject.KindVCard21); err == nil || err.Error() != unsupportedTarget {
		t.Fatalf("got %v, want %q", err, unsupportedTarget)
	}
}
