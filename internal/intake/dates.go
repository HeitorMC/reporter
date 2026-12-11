package intake

import (
	"strconv"
	"strings"
	"time"
)

// dateAtom is one date as typed. A zero month or year is filled in from the
// dates around it, or from today.
type dateAtom struct {
	day   int
	month time.Month
	year  int
	// end is the index of the token after the atom.
	end int
}

var monthWords = map[string]time.Month{
	"jan": 1, "january": 1, "janeiro": 1,
	"feb": 2, "february": 2, "fev": 2, "fevereiro": 2,
	"mar": 3, "march": 3, "marco": 3,
	"apr": 4, "april": 4, "abr": 4, "abril": 4,
	"may": 5, "mai": 5, "maio": 5,
	"jun": 6, "june": 6, "junho": 6,
	"jul": 7, "july": 7, "julho": 7,
	"aug": 8, "august": 8, "ago": 8, "agosto": 8,
	"sep": 9, "sept": 9, "september": 9, "set": 9, "setembro": 9,
	"oct": 10, "october": 10, "out": 10, "outubro": 10,
	"nov": 11, "november": 11, "novembro": 11,
	"dec": 12, "december": 12, "dez": 12, "dezembro": 12,
}

// atomAt reads the date that starts at token i, if any.
func atomAt(tokens []token, i int) (dateAtom, bool) {
	if a, ok := numericDate(tokens[i].norm); ok {
		a.end = i + 1
		return a, true
	}
	if month, ok := monthWords[tokens[i].norm]; ok {
		return monthThenDay(tokens, i, month)
	}
	day, ok := dayNumber(tokens[i].norm)
	if !ok {
		return dateAtom{}, false
	}
	return dayThenMonth(tokens, i, day), true
}

// monthThenDay reads "dec 4". A month word alone is not a date.
func monthThenDay(tokens []token, i int, month time.Month) (dateAtom, bool) {
	if i+1 >= len(tokens) {
		return dateAtom{}, false
	}
	day, ok := dayNumber(tokens[i+1].norm)
	if !ok {
		return dateAtom{}, false
	}
	return dateAtom{day: day, month: month, end: i + 2}, true
}

// dayThenMonth reads "4 dec", "4 de dezembro" and "4th of december", or a
// bare "4".
func dayThenMonth(tokens []token, i, day int) dateAtom {
	j := i + 1
	if j+1 < len(tokens) && isAny(tokens[j], "de", "of") {
		if _, ok := monthWords[tokens[j+1].norm]; ok {
			j++
		}
	}
	if j < len(tokens) {
		if month, ok := monthWords[tokens[j].norm]; ok {
			return dateAtom{day: day, month: month, end: j + 1}
		}
	}
	return dateAtom{day: day, end: i + 1}
}

// numericDate reads 2027-02-15, 15/02 and 15/02/2027.
func numericDate(text string) (dateAtom, bool) {
	if d, err := time.Parse(time.DateOnly, text); err == nil {
		return dateAtom{day: d.Day(), month: d.Month(), year: d.Year()}, true
	}
	parts := strings.Split(text, "/")
	if len(parts) < 2 {
		return dateAtom{}, false
	}
	day, _ := strconv.Atoi(parts[0])
	month, _ := strconv.Atoi(parts[1])
	a := dateAtom{day: day, month: time.Month(month)}
	if len(parts) == 3 {
		a.year, _ = strconv.Atoi(parts[2])
		if a.year < 100 {
			a.year += 2000
		}
	}
	return a, day >= 1 && month >= 1 && month <= 12
}

// dayNumber reads "8", "8th" and "8º" as a day of the month.
func dayNumber(text string) (int, bool) {
	digits := strings.TrimRight(text, "stndrhºª")
	day, err := strconv.Atoi(digits)
	return day, err == nil && day >= 1 && day <= 31
}
