// Package calendar computes Brazilian national holidays and pontos
// facultativos in code, without a library (202611292321-compute-national-holidays-in-code).
package calendar

import (
	"fmt"
	"slices"
	"time"
)

// Kind tells a holiday, which every worker has off, from a ponto facultativo,
// which the team decides per date (202612011501-ask-about-each-ponto-facultativo).
type Kind string

const (
	// Holiday is a day off for everyone.
	Holiday Kind = "holiday"
	// PontoFacultativo is a day off only when the team says so.
	PontoFacultativo Kind = "ponto_facultativo"
)

// Day is one holiday or ponto facultativo. Date is midnight UTC.
type Day struct {
	Date time.Time
	Name string
	Kind Kind
}

// Date returns midnight UTC, the form every date in this repo uses, so dates
// compare with Equal and never shift with the machine's time zone.
func Date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// ParseDate reads a YYYY-MM-DD date as midnight UTC, like Date.
func ParseDate(s string) (time.Time, error) {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("%q is not a YYYY-MM-DD date", s)
	}
	return d, nil
}

// IsWeekday reports whether t falls Monday to Friday.
func IsWeekday(t time.Time) bool {
	return t.Weekday() != time.Saturday && t.Weekday() != time.Sunday
}

// Easter returns Easter Sunday of a Gregorian year (anonymous Gregorian algorithm).
func Easter(year int) time.Time {
	a := year % 19
	b, c := year/100, year%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	day := (h+l-7*m+114)%31 + 1
	return Date(year, time.Month(month), day)
}

// National returns a year's national holidays and pontos facultativos, sorted by date.
func National(year int) []Day {
	days := append(fixedDays(year), easterDays(year)...)
	slices.SortFunc(days, func(a, b Day) int { return a.Date.Compare(b.Date) })
	return days
}

func fixedDays(year int) []Day {
	days := []Day{
		{Date(year, time.January, 1), "Confraternização Universal", Holiday},
		{Date(year, time.April, 21), "Tiradentes", Holiday},
		{Date(year, time.May, 1), "Dia do Trabalho", Holiday},
		{Date(year, time.September, 7), "Dia da Independência", Holiday},
		{Date(year, time.October, 12), "Nossa Senhora Aparecida", Holiday},
		{Date(year, time.November, 2), "Finados", Holiday},
		{Date(year, time.November, 15), "Proclamação da República", Holiday},
		{Date(year, time.December, 24), "Véspera de Natal", PontoFacultativo},
		{Date(year, time.December, 25), "Natal", Holiday},
		{Date(year, time.December, 31), "Véspera de Ano Novo", PontoFacultativo},
	}
	// Federal law 14.759/2023 made 20/nov a national holiday from 2024 on.
	if year >= 2024 {
		days = append(days, Day{Date(year, time.November, 20), "Dia da Consciência Negra", Holiday})
	}
	return days
}

func easterDays(year int) []Day {
	easter := Easter(year)
	return []Day{
		{easter.AddDate(0, 0, -48), "Carnaval", PontoFacultativo},
		{easter.AddDate(0, 0, -47), "Carnaval", PontoFacultativo},
		{easter.AddDate(0, 0, -46), "Quarta-feira de Cinzas", PontoFacultativo},
		{easter.AddDate(0, 0, -2), "Sexta-feira Santa", Holiday},
		{easter.AddDate(0, 0, 60), "Corpus Christi", PontoFacultativo},
	}
}
