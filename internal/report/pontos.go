package report

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"reporter/internal/calendar"
	"reporter/internal/config"
	"reporter/internal/holidays"
)

// UnansweredPontosError lists the pontos facultativos in the month that
// time_off.yml has no off or worked answer for
// (202612011501-ask-about-each-ponto-facultativo).
type UnansweredPontosError struct {
	Days []calendar.Day
}

func (e UnansweredPontosError) Error() string {
	labels := make([]string, len(e.Days))
	for i, d := range e.Days {
		labels[i] = label(d.Name, d.Date)
	}
	return fmt.Sprintf("no answer yet for ponto facultativo %s; add off or worked for each date under pontos_facultativos in time_off.yml",
		strings.Join(labels, ", "))
}

// Unanswered returns the pontos facultativos on weekdays of in.Month, national
// or local to a worker on the team that month, that have no answer yet. Each
// date appears once, in date order.
func Unanswered(in Input) []calendar.Day {
	first := calendar.Date(in.Month.Year(), in.Month.Month(), 1)
	var missing []calendar.Day
	for _, d := range pontosInMonth(in, first) {
		_, answered := in.TimeOff.PontoAnswer(d.Date)
		listed := slices.ContainsFunc(missing, func(m calendar.Day) bool { return m.Date.Equal(d.Date) })
		if !answered && !listed {
			missing = append(missing, d)
		}
	}
	return missing
}

func pontosInMonth(in Input, first time.Time) []calendar.Day {
	var pontos []calendar.Day
	for _, d := range in.National {
		if isPontoIn(d, first) {
			pontos = append(pontos, d)
		}
	}
	for _, w := range in.Workers {
		pontos = append(pontos, localPontos(in.Local, w, first)...)
	}
	slices.SortStableFunc(pontos, func(a, b calendar.Day) int { return a.Date.Compare(b.Date) })
	return pontos
}

func localPontos(local holidays.File, w config.Worker, first time.Time) []calendar.Day {
	var pontos []calendar.Day
	for _, h := range local.For(w.State, w.City) {
		d := calendar.Day{Date: h.Date, Name: h.Name, Kind: h.Kind}
		if isPontoIn(d, first) && w.Active(d.Date) {
			pontos = append(pontos, d)
		}
	}
	return pontos
}

func isPontoIn(d calendar.Day, first time.Time) bool {
	sameMonth := d.Date.Year() == first.Year() && d.Date.Month() == first.Month()
	return d.Kind == calendar.PontoFacultativo && sameMonth && calendar.IsWeekday(d.Date)
}
