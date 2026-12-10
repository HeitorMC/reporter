package config

import (
	"path/filepath"
	"testing"
	"time"

	"reporter/internal/calendar"
)

var testWorkers = []Worker{{Name: "Bruno Lima"}, {Name: "Diego Rocha"}}

func TestLoadTimeOffReadsEntriesAndAnswers(t *testing.T) {
	timeOff, err := LoadTimeOff(writeYAML(t, `
time_off:
  - {worker: Diego Rocha, date: 2026-09-04}
  - {worker: Bruno Lima, from: 2026-12-21, to: 2026-12-30, label: Vacation}
pontos_facultativos:
  2026-12-24: off
  2026-12-31: worked
`), testWorkers)
	if err != nil {
		t.Fatal(err)
	}
	want := []TimeOffEntry{
		{Worker: "Diego Rocha", From: calendar.Date(2026, time.September, 4), To: calendar.Date(2026, time.September, 4), Label: "PTO"},
		{Worker: "Bruno Lima", From: calendar.Date(2026, time.December, 21), To: calendar.Date(2026, time.December, 30), Label: "Vacation"},
	}
	for i, e := range timeOff.Entries {
		if e != want[i] {
			t.Errorf("entry %d = %+v, want %+v", i+1, e, want[i])
		}
	}
	assertPonto(t, timeOff, calendar.Date(2026, time.December, 24), PontoOff, true)
	assertPonto(t, timeOff, calendar.Date(2026, time.December, 31), PontoWorked, true)
	assertPonto(t, timeOff, calendar.Date(2027, time.February, 8), "", false)
}

func TestLoadTimeOffMissingFileIsEmpty(t *testing.T) {
	timeOff, err := LoadTimeOff(filepath.Join(t.TempDir(), "time_off.yml"), testWorkers)
	if err != nil || len(timeOff.Entries) != 0 {
		t.Fatalf("LoadTimeOff = %+v, %v", timeOff, err)
	}
	assertPonto(t, timeOff, calendar.Date(2026, time.December, 24), "", false)
}

func TestLoadTimeOffErrors(t *testing.T) {
	tests := map[string]struct{ yaml, want string }{
		"unknown worker": {"time_off:\n  - {worker: Diego Rocah, date: 2026-09-04}\n", `entry 1: worker "Diego Rocah" not in config.yml`},
		"date and range": {"time_off:\n  - {worker: Diego Rocha, date: 2026-09-04, to: 2026-09-05}\n", "entry 1: Diego Rocha: set either date, or from and to, not both"},
		"no date":        {"time_off:\n  - {worker: Diego Rocha}\n", "entry 1: Diego Rocha: needs a date, or both from and to"},
		"half a range":   {"time_off:\n  - {worker: Diego Rocha, from: 2026-09-04}\n", "entry 1: Diego Rocha: needs a date, or both from and to"},
		"bad date":       {"time_off:\n  - {worker: Diego Rocha, date: 04/09/2026}\n", `entry 1: Diego Rocha: date: "04/09/2026" is not a YYYY-MM-DD date`},
		"bad from":       {"time_off:\n  - {worker: Diego Rocha, from: x, to: 2026-09-05}\n", `entry 1: Diego Rocha: from: "x" is not a YYYY-MM-DD date`},
		"bad to":         {"time_off:\n  - {worker: Diego Rocha, from: 2026-09-04, to: x}\n", `entry 1: Diego Rocha: to: "x" is not a YYYY-MM-DD date`},
		"reversed range": {"time_off:\n  - {worker: Diego Rocha, from: 2026-09-05, to: 2026-09-04}\n", "entry 1: Diego Rocha: from 2026-09-05 is after to 2026-09-04"},
		"bad ponto date": {"pontos_facultativos:\n  24/12: off\n", `pontos_facultativos: "24/12" is not a YYYY-MM-DD date`},
		"bad answer":     {"pontos_facultativos:\n  2026-12-24: yes\n", `pontos_facultativos: 2026-12-24: answer "yes" must be off or worked`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			path := writeYAML(t, tt.yaml)
			_, err := LoadTimeOff(path, testWorkers)
			if got := errorWithoutPath(err, path); got != tt.want {
				t.Errorf("error = %q\nwant    %q", got, tt.want)
			}
		})
	}
}

func TestTimeOffEntryCovers(t *testing.T) {
	e := TimeOffEntry{From: calendar.Date(2026, time.December, 21), To: calendar.Date(2026, time.December, 23)}
	tests := map[int]bool{20: false, 21: true, 22: true, 23: true, 24: false}
	for day, want := range tests {
		if got := e.Covers(calendar.Date(2026, time.December, day)); got != want {
			t.Errorf("Covers(%d/dec) = %v, want %v", day, got, want)
		}
	}
}

func TestSavePontoAnswerIsReadBack(t *testing.T) {
	path := writeYAML(t, "time_off:\n  - {worker: Diego Rocha, date: 2026-09-04}\n")
	day := calendar.Date(2026, time.December, 24)
	if err := SavePontoAnswer(path, day, PontoOff); err != nil {
		t.Fatal(err)
	}
	timeOff, err := LoadTimeOff(path, testWorkers)
	if err != nil {
		t.Fatal(err)
	}
	assertPonto(t, timeOff, day, PontoOff, true)
	if len(timeOff.Entries) != 1 {
		t.Errorf("Entries = %+v, want the original entry kept", timeOff.Entries)
	}
}

func assertPonto(t *testing.T, timeOff TimeOff, day time.Time, want PontoAnswer, wantOK bool) {
	t.Helper()
	got, ok := timeOff.PontoAnswer(day)
	if got != want || ok != wantOK {
		t.Errorf("PontoAnswer(%s) = %q, %v; want %q, %v", day.Format(time.DateOnly), got, ok, want, wantOK)
	}
}
