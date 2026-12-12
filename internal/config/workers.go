package config

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

// Worker is someone billed to the client. A zero Start or End means the
// worker has no limit on that side.
type Worker struct {
	Name  string
	State string
	City  string
	Start time.Time
	End   time.Time
}

// Active reports whether the worker is on the team on day.
func (w Worker) Active(day time.Time) bool {
	if !w.Start.IsZero() && day.Before(w.Start) {
		return false
	}
	return w.End.IsZero() || !day.After(w.End)
}

type rawWorker struct {
	Name  string `yaml:"name"`
	State string `yaml:"state"`
	City  string `yaml:"city"`
	Start string `yaml:"start"`
	End   string `yaml:"end"`
}

var brazilianStates = []string{
	"AC", "AL", "AP", "AM", "BA", "CE", "DF", "ES", "GO", "MA", "MT", "MS", "MG", "PA",
	"PB", "PR", "PE", "PI", "RJ", "RN", "RS", "RO", "RR", "SC", "SP", "SE", "TO",
}

// IsBrazilianState reports whether code is one of the 27 state codes, like
// "SP". Codes are upper case.
func IsBrazilianState(code string) bool {
	return slices.Contains(brazilianStates, code)
}

func validateWorkers(raws []rawWorker) ([]Worker, error) {
	workers := make([]Worker, 0, len(raws))
	for i, raw := range raws {
		w, err := raw.validate()
		if err != nil {
			return nil, fmt.Errorf("worker %d: %w", i+1, err)
		}
		if j := slices.IndexFunc(workers, func(o Worker) bool { return o.Name == w.Name }); j >= 0 {
			return nil, fmt.Errorf("worker %d: name %q repeats worker %d", i+1, w.Name, j+1)
		}
		workers = append(workers, w)
	}
	return workers, nil
}

func (r rawWorker) validate() (Worker, error) {
	if strings.TrimSpace(r.Name) == "" {
		return Worker{}, errors.New("name is empty")
	}
	if err := r.validateLocation(); err != nil {
		return Worker{}, fmt.Errorf("%s: %w", r.Name, err)
	}
	start, end, err := r.parseDates()
	if err != nil {
		return Worker{}, fmt.Errorf("%s: %w", r.Name, err)
	}
	return Worker{Name: r.Name, State: r.State, City: r.City, Start: start, End: end}, nil
}

func (r rawWorker) validateLocation() error {
	if !IsBrazilianState(r.State) {
		return fmt.Errorf(`state %q is not a Brazilian state code like "SP"`, r.State)
	}
	if strings.TrimSpace(r.City) == "" {
		return errors.New("city is empty")
	}
	return nil
}

func (r rawWorker) parseDates() (start, end time.Time, err error) {
	if start, err = parseOptionalDate("start", r.Start); err != nil {
		return start, end, err
	}
	if end, err = parseOptionalDate("end", r.End); err != nil {
		return start, end, err
	}
	if !start.IsZero() && !end.IsZero() && end.Before(start) {
		return start, end, fmt.Errorf("end %s is before start %s", r.End, r.Start)
	}
	return start, end, nil
}

func parseOptionalDate(field, value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	return parseField(field, value)
}

// SortedByName returns workers sorted the way a Brazilian reader expects, so "Álvaro" comes
// before "Ana" instead of after "Zé".
func SortedByName(workers []Worker) []Worker {
	collator := collate.New(language.BrazilianPortuguese)
	sorted := slices.Clone(workers)
	slices.SortStableFunc(sorted, func(a, b Worker) int {
		return collator.CompareString(a.Name, b.Name)
	})
	return sorted
}
