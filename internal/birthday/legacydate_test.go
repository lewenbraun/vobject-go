package birthday

import (
	"testing"
	"time"

	"github.com/lewenbraun/vobject/internal/clock"
)

func freezeClock(t *testing.T) {
	t.Helper()

	previous := clock.Now
	clock.Now = func() time.Time {
		return time.Date(2026, time.October, 23, 12, 0, 0, 0, time.UTC)
	}

	t.Cleanup(func() { clock.Now = previous })
}

func TestLegacyDateNormalizesLikePHP(t *testing.T) {
	freezeClock(t)
	cases := map[string]string{
		"2000-02-30":              "20000301",
		"2000-00-00":              "19991130",
		"1985-04":                 "19850401",
		"1985-00":                 "19841201",
		"2000-05-06T10:00:00":     "20000506",
		"1930-10-30T13:31:19.500": "19301030",
		"19990230":                "19990302",
		"20000000":                "19991130",
		"20000506T100000Z":        "20000506",
		"20000506T1030-0500":      "20000506",
		"1985":                    "19851023",
		"2459":                    "20261024",
		"190012":                  "20261023",
	}
	for input, want := range cases {
		moment, err := legacyDate(input)
		if err != nil {
			t.Errorf("%s: unexpected error %v", input, err)

			continue
		}

		if got := moment.Format(dateLayout); got != want {
			t.Errorf("%s: got %s, want %s", input, got, want)
		}
	}
}

func TestLegacyDateReportsPHPPositions(t *testing.T) {
	cases := map[string]string{
		"2000-13-10":           "at position 6 (3)",
		"2000-05-40":           "at position 9 (0)",
		"2000-05-32":           "at position 9 (2)",
		"2000--06":             "at position 4 (-)",
		"2000--":               "at position 4 (-)",
		"2000-05-":             "at position 7 (-)",
		"1985-13":              "at position 6 (3)",
		"20001310":             "at position 7 (0)",
		"20000540":             "at position 7 (0)",
		"20001366":             "at position 7 (6)",
		"20003700":             "at position 6 (0)",
		"198504":               "at position 4 (0)",
		"20000506T103000.123Z": "at position 16 (1)",
	}
	for input, fragment := range cases {
		_, err := legacyDate(input)
		want := "Failed to parse time string (" + input + ") " + fragment + ": Unexpected character"
		if err == nil || err.Error() != want {
			t.Errorf("%s: got %v, want %q", input, err, want)
		}
	}
}
