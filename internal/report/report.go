// Package report turns validated input into the two tables of the monthly
// report: hours worked, and hours off with the reason for each day.
package report

import (
	"iter"
	"slices"
	"time"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"reporter/internal/calendar"
	"reporter/internal/config"
	"reporter/internal/holidays"
)

// Input is everything one month's report needs. The config and holidays
// packages have already validated all of it.
type Input struct {
	// Month is any day of the month to report; only its year and month are used.
	Month       time.Time
	HoursPerDay int
	Workers     []config.Worker
	TimeOff     config.TimeOff
	National    []calendar.Day
	Local       holidays.File
}

// Report is one month's two tables, rows sorted by worker name.
type Report struct {
	// Month is the first day of the reported month.
	Month  time.Time
	Worked []WorkedRow
	Off    []OffRow
}

// WorkedRow is one line of the Hours Worked table.
type WorkedRow struct {
	Name  string
	Days  int
	Hours int
}

// OffRow is one line of the Hours Off table. Reasons are in date order: one
// per holiday, like "Dia da Independência (07/sep)", and one per time off
// period, like "Vacation (01/dec to 18/dec)". Days counts every weekday off,
// so it can be larger than the number of reasons.
type OffRow struct {
	Name    string
	Reasons []string
	Days    int
	Hours   int
}

// Build makes the report. Workers who weren't on the team at all that month
// are left out, and workers with no days off get no Hours Off row. It returns
// UnansweredPontosError until every ponto facultativo in the month has an
// answer in time_off.yml.
func Build(in Input) (Report, error) {
	in.Month = calendar.Date(in.Month.Year(), in.Month.Month(), 1)
	if missing := Unanswered(in); len(missing) > 0 {
		return Report{}, UnansweredPontosError{Days: missing}
	}
	rules := newDayOffRules(in.National, in.Local, in.TimeOff)
	r := Report{Month: in.Month}
	for _, w := range sortedByName(in.Workers) {
		r.addWorker(w, in, rules)
	}
	return r, nil
}

func (r *Report) addWorker(w config.Worker, in Input, rules dayOffRules) {
	off, worked, active := newOffTally(), 0, false
	for day := range weekdays(in.Month) {
		if !w.Active(day) {
			continue
		}
		active = true
		if !off.add(rules, w, day) {
			worked++
		}
	}
	if !active {
		return
	}
	r.Worked = append(r.Worked, WorkedRow{Name: w.Name, Days: worked, Hours: worked * in.HoursPerDay})
	if off.days > 0 {
		reasons := off.reasons(in.TimeOff.Entries, in.Month, w)
		r.Off = append(r.Off, OffRow{Name: w.Name, Reasons: reasons, Days: off.days, Hours: off.days * in.HoursPerDay})
	}
}

// weekdays yields every Monday to Friday of the month that starts on first.
func weekdays(first time.Time) iter.Seq[time.Time] {
	return func(yield func(time.Time) bool) {
		for day := first; day.Month() == first.Month(); day = day.AddDate(0, 0, 1) {
			if calendar.IsWeekday(day) && !yield(day) {
				return
			}
		}
	}
}

// sortedByName sorts the way a Brazilian reader expects, so "Álvaro" comes
// before "Ana" instead of after "Zé".
func sortedByName(workers []config.Worker) []config.Worker {
	collator := collate.New(language.BrazilianPortuguese)
	sorted := slices.Clone(workers)
	slices.SortStableFunc(sorted, func(a, b config.Worker) int {
		return collator.CompareString(a.Name, b.Name)
	})
	return sorted
}
