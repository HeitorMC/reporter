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

// Candidate is one holiday as the model submitted it, before any check.
type Candidate struct {
	Date      string `json:"date"`
	Name      string `json:"name"`
	Scope     string `json:"scope"`
	Kind      string `json:"kind"`
	SourceURL string `json:"source_url"`
}

// Accept checks what the model submitted against the same rules as the
// holidays file, and keeps what passes, sorted by date. Every dropped entry
// gets a note saying why, for the author to read.
func Accept(year int, national []calendar.Day, candidates []Candidate) ([]Holiday, []string) {
	var kept []Holiday
	var notes []string
	for _, c := range candidates {
		h, err := c.check(year, national, kept)
		if err != nil {
			notes = append(notes, fmt.Sprintf("dropped %s %q: %v", c.Date, cleanText(c.Name), err))
			continue
		}
		kept = append(kept, h)
	}
	slices.SortFunc(kept, func(a, b Holiday) int { return a.Date.Compare(b.Date) })
	return kept, notes
}

func (c Candidate) check(year int, national []calendar.Day, kept []Holiday) (Holiday, error) {
	raw := rawHoliday{Date: c.Date, Name: cleanText(c.Name), Scope: c.Scope, Kind: c.Kind, Source: c.SourceURL}
	h, err := raw.validate(year)
	if err != nil {
		return Holiday{}, err
	}
	if h.Kind == calendar.PontoFacultativo {
		return Holiday{}, errors.New("a decree ponto facultativo; only holidays set by law are kept (202612061441-fetch-only-holidays-set-by-law)")
	}
	// Only national holidays, not pontos facultativos: Corpus Christi is a
	// ponto facultativo nationally but a holiday by law in cities like Curitiba.
	if slices.ContainsFunc(national, func(d calendar.Day) bool { return d.Kind == calendar.Holiday && d.Date.Equal(h.Date) }) {
		return Holiday{}, fmt.Errorf("%s is a national holiday, which the report already counts", c.Date)
	}
	if slices.ContainsFunc(kept, func(o Holiday) bool { return o.Date.Equal(h.Date) }) {
		return Holiday{}, fmt.Errorf("%s was already submitted", c.Date)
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
