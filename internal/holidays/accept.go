package holidays

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"reporter/internal/calendar"
)

// Candidate is one holiday in the shape the checks expect, after Normalize.
type Candidate struct {
	Date      string `json:"date"`
	Name      string `json:"name"`
	Scope     string `json:"scope"`
	Kind      string `json:"kind"`
	SourceURL string `json:"source_url"`
}

// Result is what Accept kept from an answer, sorted by date, and what it
// dropped.
type Result struct {
	Kept    []Holiday `json:"kept"`
	Dropped []Drop    `json:"dropped"`
}

// Drop is an entry Accept rejected: a stable Reason for evals to count, and a
// Detail for people.
type Drop struct {
	Entry  Entry  `json:"entry"`
	Reason Reason `json:"reason"`
	Detail string `json:"detail"`
}

// Note is the line the CLI prints for a dropped entry.
func (d Drop) Note() string {
	return fmt.Sprintf("dropped %s %q: %s", d.Entry.Normalized.Date, d.Entry.Normalized.Name, d.Detail)
}

// Accept checks each normalized entry against the same rules as the holidays
// file, plus the fetch's own: no decree pontos facultativos, nothing on a
// national holiday, no repeated dates.
func Accept(year int, national []calendar.Day, entries []Entry) Result {
	var r Result
	for _, e := range entries {
		h, err := e.Normalized.check(year, national, r.Kept)
		if err != nil {
			r.Dropped = append(r.Dropped, Drop{Entry: e, Reason: reasonOf(err), Detail: err.Error()})
			continue
		}
		r.Kept = append(r.Kept, h)
	}
	slices.SortFunc(r.Kept, func(a, b Holiday) int { return a.Date.Compare(b.Date) })
	return r
}

func reasonOf(err error) Reason {
	if e, ok := errors.AsType[invalidEntry](err); ok {
		return e.reason
	}
	return Reason("invalid")
}

func (c Candidate) check(year int, national []calendar.Day, kept []Holiday) (Holiday, error) {
	raw := rawHoliday{Date: c.Date, Name: c.Name, Scope: c.Scope, Kind: c.Kind, Source: c.SourceURL}
	h, err := raw.validate(year)
	if err != nil {
		return Holiday{}, err
	}
	if h.Kind == calendar.PontoFacultativo {
		return Holiday{}, invalid(ReasonDecreePonto, "a decree ponto facultativo; only holidays set by law are kept (202612061441-fetch-only-holidays-set-by-law)")
	}
	// Only national holidays, not pontos facultativos: Corpus Christi is a
	// ponto facultativo nationally but a holiday by law in cities like Curitiba.
	if slices.ContainsFunc(national, func(d calendar.Day) bool { return d.Kind == calendar.Holiday && d.Date.Equal(h.Date) }) {
		return Holiday{}, invalid(ReasonNationalHoliday, "%s is a national holiday, which the report already counts", c.Date)
	}
	if slices.ContainsFunc(kept, func(o Holiday) bool { return o.Date.Equal(h.Date) }) {
		return Holiday{}, invalid(ReasonDuplicate, "%s was already submitted", c.Date)
	}
	return h, nil
}

var ansiEscape = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

// cleanText strips ANSI escapes and control characters from model output
// before it reaches the terminal or the YAML file, and collapses whitespace.
// The model reads web pages, so its text is untrusted.
func cleanText(s string) string {
	s = ansiEscape.ReplaceAllString(s, "")
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}
