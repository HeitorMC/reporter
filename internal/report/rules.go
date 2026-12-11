package report

import (
	"fmt"
	"strings"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/holidays"
)

// dayOffRules answers "is this weekday off for this worker, and why?". Time
// off wins over a holiday on the same day: the period covers the holiday and
// the day counts once (202612071255-list-time-off-as-one-line-per-period).
type dayOffRules struct {
	national map[string]calendar.Day
	local    holidays.File
	timeOff  config.TimeOff
}

func newDayOffRules(national []calendar.Day, local holidays.File, timeOff config.TimeOff) dayOffRules {
	byDate := make(map[string]calendar.Day, len(national))
	for _, d := range national {
		byDate[dateKey(d.Date)] = d
	}
	return dayOffRules{national: byDate, local: local, timeOff: timeOff}
}

// timeOffEntry returns the index of the first time off entry of w that covers
// day, and false when there is none.
func (r dayOffRules) timeOffEntry(w config.Worker, day time.Time) (int, bool) {
	for i, e := range r.timeOff.Entries {
		if e.Worker == w.Name && e.Covers(day) {
			return i, true
		}
	}
	return 0, false
}

// holidayName returns the national or local holiday, or the ponto facultativo
// the team took off, that falls on day for w.
func (r dayOffRules) holidayName(w config.Worker, day time.Time) (string, bool) {
	if d, ok := r.national[dateKey(day)]; ok && r.isOff(d.Kind, day) {
		return d.Name, true
	}
	for _, h := range r.local.For(w.State, w.City) {
		if h.Date.Equal(day) && r.isOff(h.Kind, day) {
			return h.Name, true
		}
	}
	return "", false
}

// isOff assumes every ponto facultativo in the month was answered; Build
// refuses to run otherwise.
func (r dayOffRules) isOff(kind calendar.Kind, day time.Time) bool {
	if kind == calendar.Holiday {
		return true
	}
	answer, _ := r.timeOff.PontoAnswer(day)
	return answer == config.PontoOff
}

// label formats a day off the way the report prints it: "Name (07/sep)".
func label(name string, day time.Time) string {
	return fmt.Sprintf("%s (%s)", name, dayMonth(day))
}

// periodLabel formats time off the way the hand-made reports did:
// "PTO (09/nov - 26/nov)", or like label when the period is one day.
func periodLabel(name string, from, to time.Time) string {
	if from.Equal(to) {
		return label(name, from)
	}
	return fmt.Sprintf("%s (%s - %s)", name, dayMonth(from), dayMonth(to))
}

func dayMonth(day time.Time) string {
	return fmt.Sprintf("%02d/%s", day.Day(), strings.ToLower(day.Format("Jan")))
}

func dateKey(t time.Time) string {
	return t.Format(time.DateOnly)
}
