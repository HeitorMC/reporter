package intake

import (
	"fmt"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
)

// span is one day or one range of days as typed.
type span struct {
	from, to dateAtom
}

var rangeWords = []string{"to", "a", "ate", "until", "till", "through", "thru", "-"}

// dateSpans reads the dates in tokens. Dates joined by "to", "a", "até" or
// "-" are ranges; the others are separate days. used marks the tokens that
// belong to a date.
func dateSpans(tokens []token) (spans []span, used []bool) {
	used = make([]bool, len(tokens))
	for i := 0; i < len(tokens); i++ {
		from, ok := atomAt(tokens, i)
		if !ok {
			continue
		}
		s, end := span{from: from, to: from}, from.end
		if end+1 < len(tokens) && isAny(tokens[end], rangeWords...) {
			if to, ok := atomAt(tokens, end+1); ok {
				s.to, end = to, to.end
			}
		}
		markUsed(used, i, end)
		spans, i = append(spans, s), end-1
	}
	return spans, used
}

func markUsed(used []bool, from, to int) {
	for k := from; k < to; k++ {
		used[k] = true
	}
}

// fillMonths gives a bare day the month of the next date that has one, or
// else of the one before: "4 and 7 dec" and "dec 4 and 7" both mean
// December.
func fillMonths(spans []span) {
	atoms := make([]*dateAtom, 0, 2*len(spans))
	for i := range spans {
		atoms = append(atoms, &spans[i].from, &spans[i].to)
	}
	for i, a := range atoms {
		if a.month == 0 {
			a.month = neighborMonth(atoms, i)
		}
	}
}

func neighborMonth(atoms []*dateAtom, i int) time.Month {
	for _, a := range atoms[i+1:] {
		if a.month != 0 {
			return a.month
		}
	}
	for k := i - 1; k >= 0; k-- {
		if atoms[k].month != 0 {
			return atoms[k].month
		}
	}
	return 0
}

// resolve turns a span into dates. A missing month is today's; a missing
// year is the one that puts the date closest to today. A range that ends
// before it starts runs into the next year: "23 dec to 3 jan".
func resolve(s span, today time.Time) (from, to time.Time, err error) {
	if from, err = resolveAtom(s.from, today); err != nil {
		return from, to, err
	}
	if to, err = resolveAtom(s.to, today); err != nil {
		return from, to, err
	}
	if to.Before(from) && s.to.year == 0 {
		to = to.AddDate(1, 0, 0)
	}
	if to.Before(from) {
		return from, to, fmt.Errorf("%s is after %s", from.Format("02/01/2006"), to.Format("02/01/2006"))
	}
	return from, to, nil
}

func resolveAtom(a dateAtom, today time.Time) (time.Time, error) {
	if a.month == 0 {
		a.month = today.Month()
	}
	year := a.year
	if year == 0 {
		year = closestYear(a.month, a.day, today)
	}
	d := calendar.Date(year, a.month, a.day)
	if d.Day() != a.day {
		return time.Time{}, fmt.Errorf("%s %d has no day %d", a.month, year, a.day)
	}
	return d, nil
}

func closestYear(month time.Month, day int, today time.Time) int {
	best := today.Year()
	for _, year := range []int{today.Year() - 1, today.Year() + 1} {
		if distance(calendar.Date(year, month, day), today) < distance(calendar.Date(best, month, day), today) {
			best = year
		}
	}
	return best
}

func distance(a, b time.Time) time.Duration {
	return max(a.Sub(b), b.Sub(a))
}
