package calendar

import (
	"fmt"
	"testing"
	"time"
)

func TestEaster(t *testing.T) {
	tests := map[int]time.Time{
		2024: Date(2024, time.March, 31),
		2025: Date(2025, time.April, 20),
		2026: Date(2026, time.April, 5),
		2027: Date(2027, time.March, 28),
		2038: Date(2038, time.April, 25),
	}
	for year, want := range tests {
		if got := Easter(year); !got.Equal(want) {
			t.Errorf("Easter(%d) = %s, want %s", year, got.Format(time.DateOnly), want.Format(time.DateOnly))
		}
	}
}

func TestNational2026(t *testing.T) {
	want := map[string]Kind{
		"2026-01-01": Holiday,
		"2026-02-16": PontoFacultativo,
		"2026-02-17": PontoFacultativo,
		"2026-02-18": PontoFacultativo,
		"2026-04-03": Holiday,
		"2026-04-21": Holiday,
		"2026-05-01": Holiday,
		"2026-06-04": PontoFacultativo,
		"2026-09-07": Holiday,
		"2026-10-12": Holiday,
		"2026-11-02": Holiday,
		"2026-11-15": Holiday,
		"2026-11-20": Holiday,
		"2026-12-24": PontoFacultativo,
		"2026-12-25": Holiday,
		"2026-12-31": PontoFacultativo,
	}
	days := National(2026)
	if len(days) != len(want) {
		t.Fatalf("got %d days, want %d", len(days), len(want))
	}
	for _, d := range days {
		key := d.Date.Format(time.DateOnly)
		if kind, ok := want[key]; !ok || kind != d.Kind {
			t.Errorf("unexpected %s %q (%s)", key, d.Name, d.Kind)
		}
	}
}

func TestNationalIsSortedByDate(t *testing.T) {
	days := National(2026)
	for i := 1; i < len(days); i++ {
		if days[i-1].Date.After(days[i].Date) {
			t.Errorf("%s comes before %s", days[i-1].Date.Format(time.DateOnly), days[i].Date.Format(time.DateOnly))
		}
	}
}

func TestBlackConsciousnessDayStartsIn2024(t *testing.T) {
	tests := map[int]bool{2023: false, 2024: true}
	for year, want := range tests {
		if got := hasDate(National(year), Date(year, time.November, 20)); got != want {
			t.Errorf("%d: 20/nov listed = %v, want %v", year, got, want)
		}
	}
}

func TestIsWeekday(t *testing.T) {
	tests := map[string]bool{
		"2026-09-04": true,  // Friday
		"2026-09-05": false, // Saturday
		"2026-09-06": false, // Sunday
		"2026-09-07": true,  // Monday
	}
	for day, want := range tests {
		d, _ := time.Parse(time.DateOnly, day)
		if got := IsWeekday(d); got != want {
			t.Errorf("IsWeekday(%s) = %v, want %v", day, got, want)
		}
	}
}

func TestDateIsMidnightUTC(t *testing.T) {
	d := Date(2026, time.September, 7)
	if d.Location() != time.UTC || d.Hour() != 0 || d.Minute() != 0 {
		t.Errorf("Date(2026, 9, 7) = %s, want midnight UTC", d)
	}
}

func TestParseDate(t *testing.T) {
	got, err := ParseDate("2026-09-07")
	if err != nil || !got.Equal(Date(2026, time.September, 7)) {
		t.Errorf(`ParseDate("2026-09-07") = %s, %v`, got, err)
	}
	for _, bad := range []string{"", "2026-13-01", "07/09/2026", "2026-9-7"} {
		_, err := ParseDate(bad)
		if want := fmt.Sprintf("%q is not a YYYY-MM-DD date", bad); err == nil || err.Error() != want {
			t.Errorf("ParseDate(%q) error = %v, want %q", bad, err, want)
		}
	}
}

func hasDate(days []Day, date time.Time) bool {
	for _, d := range days {
		if d.Date.Equal(date) {
			return true
		}
	}
	return false
}
