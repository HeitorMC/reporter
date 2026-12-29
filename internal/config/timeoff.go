package config

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/yamlfile"
)

// DefaultTimeOffLabel is used when a time_off.yml entry has no label.
const DefaultTimeOffLabel = "PTO"

// PontoAnswer is the team's answer for one ponto facultativo
// (202612011501-ask-about-each-ponto-facultativo).
type PontoAnswer string

const (
	PontoOff    PontoAnswer = "off"
	PontoWorked PontoAnswer = "worked"
)

// TimeOff is a validated time_off.yml.
type TimeOff struct {
	Entries []TimeOffEntry
	// pontos maps YYYY-MM-DD to the team's answer.
	pontos map[string]PontoAnswer
}

// TimeOffEntry is one day, or one range of days, a worker took off.
// From and To are equal for a single day.
type TimeOffEntry struct {
	Worker string
	From   time.Time
	To     time.Time
	Label  string
}

// Covers reports whether day falls inside the entry.
func (e TimeOffEntry) Covers(day time.Time) bool {
	return !day.Before(e.From) && !day.After(e.To)
}

// PontoAnswer returns the team's answer for the ponto facultativo on day, and
// false when time_off.yml has none yet.
func (t TimeOff) PontoAnswer(day time.Time) (PontoAnswer, bool) {
	answer, ok := t.pontos[day.Format(time.DateOnly)]
	return answer, ok
}

// PontoAnswers returns every answer, keyed by YYYY-MM-DD. The map is a copy.
func (t TimeOff) PontoAnswers() map[string]PontoAnswer {
	return maps.Clone(t.pontos)
}

type rawTimeOff struct {
	TimeOff []rawTimeOffEntry `yaml:"time_off"`
	Pontos  map[string]string `yaml:"pontos_facultativos"`
}

type rawTimeOffEntry struct {
	Worker string `yaml:"worker"`
	Date   string `yaml:"date"`
	From   string `yaml:"from"`
	To     string `yaml:"to"`
	Label  string `yaml:"label"`
}

// LoadTimeOff reads and validates time_off.yml against the workers in
// config.yml. A missing file means no time off and no answers yet.
func LoadTimeOff(path string, workers []Worker) (TimeOff, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return TimeOff{}, nil
	}
	if err != nil {
		return TimeOff{}, err
	}
	return ParseTimeOff(path, data, workers)
}

// ParseTimeOff validates data, the content of the time off file called name,
// with the same rules as LoadTimeOff.
func ParseTimeOff(name string, data []byte, workers []Worker) (TimeOff, error) {
	var raw rawTimeOff
	if err := yamlfile.DecodeBytes(name, data, &raw); err != nil {
		return TimeOff{}, err
	}
	timeOff, err := raw.validate(workers)
	if err != nil {
		return TimeOff{}, fmt.Errorf("%s: %w", name, err)
	}
	return timeOff, nil
}

func (r rawTimeOff) validate(workers []Worker) (TimeOff, error) {
	entries := make([]TimeOffEntry, 0, len(r.TimeOff))
	for i, raw := range r.TimeOff {
		e, err := raw.validate(workers)
		if err != nil {
			return TimeOff{}, fmt.Errorf("entry %d: %w", i+1, err)
		}
		entries = append(entries, e)
	}
	pontos, err := validatePontos(r.Pontos)
	if err != nil {
		return TimeOff{}, err
	}
	return TimeOff{Entries: entries, pontos: pontos}, nil
}

func (r rawTimeOffEntry) validate(workers []Worker) (TimeOffEntry, error) {
	if !slices.ContainsFunc(workers, func(w Worker) bool { return w.Name == r.Worker }) {
		return TimeOffEntry{}, fmt.Errorf("worker %q not in config.yml", r.Worker)
	}
	from, to, err := r.parseRange()
	if err != nil {
		return TimeOffEntry{}, fmt.Errorf("%s: %w", r.Worker, err)
	}
	label := r.Label
	if label == "" {
		label = DefaultTimeOffLabel
	}
	return TimeOffEntry{Worker: r.Worker, From: from, To: to, Label: label}, nil
}

func (r rawTimeOffEntry) parseRange() (from, to time.Time, err error) {
	switch {
	case r.Date != "" && (r.From != "" || r.To != ""):
		return from, to, errors.New("set either date, or from and to, not both")
	case r.Date != "":
		from, err = parseField("date", r.Date)
		return from, from, err
	case r.From == "" || r.To == "":
		return from, to, errors.New("needs a date, or both from and to")
	}
	return r.parseFromTo()
}

func (r rawTimeOffEntry) parseFromTo() (from, to time.Time, err error) {
	if from, err = parseField("from", r.From); err != nil {
		return from, to, err
	}
	if to, err = parseField("to", r.To); err != nil {
		return from, to, err
	}
	if to.Before(from) {
		return from, to, fmt.Errorf("from %s is after to %s", r.From, r.To)
	}
	return from, to, nil
}

func validatePontos(raw map[string]string) (map[string]PontoAnswer, error) {
	pontos := make(map[string]PontoAnswer, len(raw))
	for day, answer := range raw {
		if _, err := calendar.ParseDate(day); err != nil {
			return nil, fmt.Errorf("pontos_facultativos: %w", err)
		}
		if answer != string(PontoOff) && answer != string(PontoWorked) {
			return nil, fmt.Errorf("pontos_facultativos: %s: answer %q must be off or worked", day, answer)
		}
		pontos[day] = PontoAnswer(answer)
	}
	return pontos, nil
}

func parseField(field, value string) (time.Time, error) {
	d, err := calendar.ParseDate(value)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s: %w", field, err)
	}
	return d, nil
}
