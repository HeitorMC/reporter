package intake

import (
	"testing"
	"time"
)

func TestReadRange(t *testing.T) {
	tests := map[string]string{
		"15 to 19 feb":             "2027-02-15 2027-02-19",
		"23/12 a 03/01":            "2026-12-23 2027-01-03",
		"2027-02-15":               "2027-02-15 2027-02-15",
		"dec 8":                    "2026-12-08 2026-12-08",
		"30/02":                    "error: February 2027 has no day 30",
		"15 feb and 19 feb":        `error: write one day or one range, like "15 to 19 feb" or "2027-02-15"`,
		"next week":                `error: write one day or one range, like "15 to 19 feb" or "2027-02-15"`,
		"":                         `error: write one day or one range, like "15 to 19 feb" or "2027-02-15"`,
		"2027-02-19 to 2027-02-15": "error: 19/02/2027 is after 15/02/2027",
	}
	for text, want := range tests {
		from, to, err := ReadRange(text, today)
		got := from.Format(time.DateOnly) + " " + to.Format(time.DateOnly)
		if err != nil {
			got = "error: " + err.Error()
		}
		if got != want {
			t.Errorf("ReadRange(%q) = %s, want %s", text, got, want)
		}
	}
}
