package holidays

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/HeitorMC/reporter/internal/calendar"
)

type rawFile struct {
	Year      int           `yaml:"year"`
	Locations []rawLocation `yaml:"locations"`
}

type rawLocation struct {
	State    string       `yaml:"state"`
	City     string       `yaml:"city"`
	Holidays []rawHoliday `yaml:"holidays"`
}

type rawHoliday struct {
	Date   string `yaml:"date"`
	Name   string `yaml:"name"`
	Scope  string `yaml:"scope"`
	Kind   string `yaml:"kind"`
	Source string `yaml:"source"`
}

func (r rawFile) validate(year int) (File, error) {
	if r.Year != year {
		return File{}, fmt.Errorf("year is %d; want %d to match the file name", r.Year, year)
	}
	if len(r.Locations) == 0 {
		return File{}, errNoLocations
	}
	locations := make([]Location, 0, len(r.Locations))
	for _, raw := range r.Locations {
		loc, err := raw.validate(year)
		if err != nil {
			return File{}, err
		}
		if slices.ContainsFunc(locations, func(o Location) bool { return o.State == loc.State && o.City == loc.City }) {
			return File{}, fmt.Errorf("location %s/%s is listed twice", loc.State, loc.City)
		}
		locations = append(locations, loc)
	}
	return File{Year: year, Locations: locations}, nil
}

func (r rawLocation) validate(year int) (Location, error) {
	if strings.TrimSpace(r.State) == "" || strings.TrimSpace(r.City) == "" {
		return Location{}, fmt.Errorf("location %q/%q needs both state and city", r.State, r.City)
	}
	holidays := make([]Holiday, 0, len(r.Holidays))
	for i, raw := range r.Holidays {
		h, err := raw.validate(year)
		if err != nil {
			return Location{}, fmt.Errorf("%s/%s holiday %d: %w", r.State, r.City, i+1, err)
		}
		if slices.ContainsFunc(holidays, func(o Holiday) bool { return o.Date.Equal(h.Date) }) {
			return Location{}, fmt.Errorf("%s/%s: date %s is listed twice", r.State, r.City, raw.Date)
		}
		holidays = append(holidays, h)
	}
	return Location{State: r.State, City: r.City, Holidays: holidays}, nil
}

func (r rawHoliday) validate(year int) (Holiday, error) {
	date, err := calendar.ParseDate(r.Date)
	if err != nil {
		return Holiday{}, invalid(ReasonBadDate, "date: %v", err)
	}
	if date.Year() != year {
		return Holiday{}, invalid(ReasonWrongYear, "date %s is not in %d", r.Date, year)
	}
	if strings.TrimSpace(r.Name) == "" {
		return Holiday{}, invalid(ReasonMissingName, "%s: name is empty", r.Date)
	}
	if err := r.validateLabels(); err != nil {
		return Holiday{}, fmt.Errorf("%s %s: %w", r.Date, r.Name, err)
	}
	return Holiday{Date: date, Name: r.Name, Scope: Scope(r.Scope), Kind: calendar.Kind(r.Kind), Source: r.Source}, nil
}

func (r rawHoliday) validateLabels() error {
	if r.Scope != string(ScopeState) && r.Scope != string(ScopeCity) {
		return invalid(ReasonBadScope, "scope %q must be state or city", r.Scope)
	}
	if r.Kind != string(calendar.Holiday) && r.Kind != string(calendar.PontoFacultativo) {
		return invalid(ReasonBadKind, "kind %q must be holiday or ponto_facultativo", r.Kind)
	}
	return validateSource(r.Source)
}

func validateSource(source string) error {
	u, err := url.Parse(source)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return invalid(ReasonBadSource, "source %q must be the http(s) URL the holiday was read from", source)
	}
	return nil
}

// Reason says why an entry was rejected, as a stable code that evals can
// count. The error text around it is for people.
type Reason string

const (
	ReasonBadDate         Reason = "bad_date"
	ReasonWrongYear       Reason = "wrong_year"
	ReasonMissingName     Reason = "missing_name"
	ReasonBadScope        Reason = "bad_scope"
	ReasonBadKind         Reason = "bad_kind"
	ReasonBadSource       Reason = "bad_source"
	ReasonDecreePonto     Reason = "decree_ponto"
	ReasonNationalHoliday Reason = "national_holiday"
	ReasonDuplicate       Reason = "duplicate"
)

// invalidEntry is a validation error that carries its Reason.
type invalidEntry struct {
	reason  Reason
	message string
}

func (e invalidEntry) Error() string { return e.message }

func invalid(reason Reason, format string, args ...any) error {
	return invalidEntry{reason: reason, message: fmt.Sprintf(format, args...)}
}

var errNoLocations = errors.New("locations is empty; run report holidays fetch")
