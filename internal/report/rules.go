package report

import (
	"fmt"
	"strings"
	"time"

	"reporter/internal/calendar"
	"reporter/internal/config"
	"reporter/internal/holidays"
)

// dayOffRules answers "is this weekday off for this worker, and why?". When a
// day has several reasons, the first one wins: national holiday, local
// holiday, ponto facultativo taken off, then time off. That way a holiday
// that falls on PTO counts once, under the holiday's name.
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

// reason returns the label for the day off, like "PTO (04/sep)", and false
// when the worker works that day.
func (r dayOffRules) reason(w config.Worker, day time.Time) (string, bool) {
	if name, ok := r.holidayName(w, day); ok {
		return label(name, day), true
	}
	for _, e := range r.timeOff.Entries {
		if e.Worker == w.Name && e.Covers(day) {
			return label(e.Label, day), true
		}
	}
	return "", false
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
	return fmt.Sprintf("%s (%02d/%s)", name, day.Day(), strings.ToLower(day.Format("Jan")))
}

func dateKey(t time.Time) string {
	return t.Format(time.DateOnly)
}
