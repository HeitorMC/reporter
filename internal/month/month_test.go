package month

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/holidays"
)

func TestHolidaysWarnsWhenTheYearHasNoFile(t *testing.T) {
	dir := t.TempDir()
	f, warnings, err := Holidays(dir, 2027)
	want := filepath.Join(dir, "2027.yml") + " not found, so only national holidays count. Run report holidays fetch 2027 to add state and city holidays."
	if err != nil || len(f.Locations) != 0 || len(warnings) != 1 || warnings[0] != want {
		t.Errorf("file %+v, warnings %q, err %v", f, warnings, err)
	}
}

func TestInputReadsTimeOffAndTheYearsHolidays(t *testing.T) {
	path := filepath.Join(t.TempDir(), "time_off.yml")
	if err := os.WriteFile(path, []byte("time_off:\n  - {worker: Ana, date: 2027-03-15}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{HoursPerDay: 8, Workers: []config.Worker{{Name: "Ana"}}}
	in, err := Input(cfg, path, holidays.File{}, calendar.Date(2027, time.March, 1))
	if err != nil {
		t.Fatal(err)
	}
	if len(in.TimeOff.Entries) != 1 || in.HoursPerDay != 8 || len(in.National) == 0 || in.National[0].Date.Year() != 2027 {
		t.Errorf("input = %+v", in)
	}
}

func TestPDFName(t *testing.T) {
	if got := PDFName(calendar.Date(2026, time.September, 1), config.Config{FileName: "Globex"}); got != "2026-09_Globex.pdf" {
		t.Errorf("PDFName = %q", got)
	}
}
