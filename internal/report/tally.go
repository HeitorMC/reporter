package report

import (
	"cmp"
	"slices"
	"time"

	"github.com/HeitorMC/reporter/internal/config"
)

// offTally collects one worker's days off in a month: holidays one line each,
// and time off one line per entry, however many days it covers.
type offTally struct {
	holidays []offLine
	// entryDays counts the weekdays off under each time off entry, by index.
	entryDays map[int]int
	days      int
}

type offLine struct {
	from time.Time
	text string
}

func newOffTally() *offTally {
	return &offTally{entryDays: map[int]int{}}
}

// add records day if it's off for w, and reports whether it was.
func (t *offTally) add(rules dayOffRules, w config.Worker, day time.Time) bool {
	if i, ok := rules.timeOffEntry(w, day); ok {
		t.entryDays[i]++
		t.days++
		return true
	}
	if name, ok := rules.holidayName(w, day); ok {
		t.holidays = append(t.holidays, offLine{from: day, text: label(name, day)})
		t.days++
		return true
	}
	return false
}

// reasons returns the lines in date order. A time off entry's dates are
// clipped to the month and to the days w was on the team.
func (t *offTally) reasons(entries []config.TimeOffEntry, month time.Time, w config.Worker) []string {
	lines := slices.Clone(t.holidays)
	for i := range t.entryDays {
		from, to := clip(entries[i], month, w)
		lines = append(lines, offLine{from: from, text: periodLabel(entries[i].Label, from, to)})
	}
	slices.SortFunc(lines, func(a, b offLine) int {
		return cmp.Or(a.from.Compare(b.from), cmp.Compare(a.text, b.text))
	})
	reasons := make([]string, len(lines))
	for i, l := range lines {
		reasons[i] = l.text
	}
	return reasons
}

func clip(e config.TimeOffEntry, month time.Time, w config.Worker) (time.Time, time.Time) {
	from := latest(e.From, month, w.Start)
	to := earliest(e.To, month.AddDate(0, 1, -1), w.End)
	return from, to
}

// latest returns the latest of the dates, ignoring zero ones.
func latest(dates ...time.Time) time.Time {
	var out time.Time
	for _, d := range dates {
		if !d.IsZero() && d.After(out) {
			out = d
		}
	}
	return out
}

// earliest returns the earliest of the dates, ignoring zero ones.
func earliest(dates ...time.Time) time.Time {
	var out time.Time
	for _, d := range dates {
		if !d.IsZero() && (out.IsZero() || d.Before(out)) {
			out = d
		}
	}
	return out
}
