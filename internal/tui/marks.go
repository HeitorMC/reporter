package tui

import (
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/holidays"
)

// marksFor marks, around today, the days that matter when picking time off
// for w: holidays where w lives, pontos facultativos, and days w is
// already off.
func (m Model) marksFor(w config.Worker) map[time.Time]dayMark {
	marks := map[time.Time]dayMark{}
	for year := m.deps.Today.Year() - 1; year <= m.deps.Today.Year()+1; year++ {
		markNational(marks, year)
		m.markLocal(marks, w, year)
	}
	for _, e := range m.timeOff.Entries {
		if e.Worker != w.Name {
			continue
		}
		for day := e.From; !day.After(e.To); day = day.AddDate(0, 0, 1) {
			marks[day] = dayMark{name: e.Label, kind: markTimeOff}
		}
	}
	return marks
}

func markNational(marks map[time.Time]dayMark, year int) {
	for _, d := range calendar.National(year) {
		marks[d.Date] = dayMark{name: d.Name, kind: kindOf(d.Kind)}
	}
}

// markLocal skips a year with no holidays file: the calendar still works with
// national holidays.
func (m Model) markLocal(marks map[time.Time]dayMark, w config.Worker, year int) {
	f, err := holidays.Load(m.deps.Files.HolidaysDir, year)
	if err != nil {
		return
	}
	for _, h := range f.For(w.State, w.City) {
		marks[h.Date] = dayMark{name: h.Name, kind: kindOf(h.Kind)}
	}
}

func kindOf(k calendar.Kind) markKind {
	if k == calendar.PontoFacultativo {
		return markPonto
	}
	return markHoliday
}
