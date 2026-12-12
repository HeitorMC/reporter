package preview

import (
	"strings"
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/report"
)

func TestRenderSeptember(t *testing.T) {
	r := report.Report{
		Month:  calendar.Date(2026, time.September, 1),
		Worked: []report.WorkedRow{{Name: "Ana Souza", Days: 21, Hours: 168}, {Name: "Diego Rocha", Days: 19, Hours: 152}},
		Off: []report.OffRow{
			{Name: "Ana Souza", Reasons: []string{"Dia da Independência (07/sep)"}, Days: 1, Hours: 8},
			{Name: "Diego Rocha", Reasons: []string{"PTO (04/sep)", "Dia da Independência (07/sep)"}, Days: 2, Hours: 16},
		},
	}
	var out strings.Builder
	if err := Render(&out, r, "Acme Software - Globex LLC", []string{"holidays/2026.yml not found"}); err != nil {
		t.Fatal(err)
	}
	want := `Acme Software - Globex LLC
September 2026

Hours Worked Report
┌─────────────┬─────────────┬──────────────┐
│ Name        │ Worked days │ Worked Hours │
├─────────────┼─────────────┼──────────────┤
│ Ana Souza   │          21 │          168 │
├─────────────┼─────────────┼──────────────┤
│ Diego Rocha │          19 │          152 │
└─────────────┴─────────────┴──────────────┘

Hours Off Report
┌─────────────┬───────────────────────────────┬──────┬───────┐
│ Name        │ Description                   │ Days │ Hours │
├─────────────┼───────────────────────────────┼──────┼───────┤
│ Ana Souza   │ Dia da Independência (07/sep) │    1 │     8 │
├─────────────┼───────────────────────────────┼──────┼───────┤
│ Diego Rocha │ PTO (04/sep)                  │    2 │    16 │
│             │ Dia da Independência (07/sep) │      │       │
└─────────────┴───────────────────────────────┴──────┴───────┘

Warning: holidays/2026.yml not found
`
	if out.String() != want {
		t.Errorf("Render =\n%s\nwant\n%s", out.String(), want)
	}
}

func TestRenderWithNoHoursOff(t *testing.T) {
	r := report.Report{Month: calendar.Date(2026, time.August, 1), Worked: []report.WorkedRow{{Name: "Ana Souza", Days: 21, Hours: 168}}}
	var out strings.Builder
	if err := Render(&out, r, "T", nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Hours Off Report\nNo hours off this month.\n") {
		t.Errorf("Render =\n%s\nwant the no-hours-off line", out.String())
	}
}
