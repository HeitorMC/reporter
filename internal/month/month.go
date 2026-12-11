// Package month gathers what one month's report needs from a client folder,
// for the command line and the full-screen interface alike.
package month

import (
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/holidays"
	"github.com/HeitorMC/reporter/internal/report"
)

// Holidays loads the year's state and city holidays. A missing file is a
// warning: the report still works with national holidays only.
func Holidays(dir string, year int) (holidays.File, []string, error) {
	f, err := holidays.Load(dir, year)
	if errors.Is(err, fs.ErrNotExist) {
		warning := fmt.Sprintf("%s not found, so only national holidays count. Run report holidays fetch %d to add state and city holidays.",
			holidays.Path(dir, year), year)
		return holidays.File{}, []string{warning}, nil
	}
	return f, nil, err
}

// Input reads time_off.yml and puts together what report.Build needs. It's
// called again after each edit, so it reads the file every time.
func Input(cfg config.Config, timeOffPath string, local holidays.File, month time.Time) (report.Input, error) {
	timeOff, err := config.LoadTimeOff(timeOffPath, cfg.Workers)
	if err != nil {
		return report.Input{}, err
	}
	return report.Input{
		Month: month, HoursPerDay: cfg.HoursPerDay, Workers: cfg.Workers,
		TimeOff: timeOff, National: calendar.National(month.Year()), Local: local,
	}, nil
}

// PDFName is the file name the hand-made reports used: 2026-09_Globex.pdf.
func PDFName(month time.Time, cfg config.Config) string {
	return fmt.Sprintf("%s_%s.pdf", month.Format("2006-01"), cfg.FileName)
}
