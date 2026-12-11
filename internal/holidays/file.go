// Package holidays owns holidays/<year>.yml: the state and city holidays of the
// places workers live, fetched once a year and reviewed by the report author
// (202611292322-fetch-local-holidays-once-a-year-into-a-reviewed-file). The
// file stays out of git (202612011500-keep-worker-data-out-of-git).
package holidays

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/yamlfile"
)

// Scope says which law declared a holiday.
type Scope string

const (
	ScopeState Scope = "state"
	ScopeCity  Scope = "city"
)

// File is a validated holidays/<year>.yml.
type File struct {
	Year      int
	Locations []Location
}

// Location holds the state and city holidays that apply to workers who live in
// one city.
type Location struct {
	State    string
	City     string
	Holidays []Holiday
}

// Holiday is one state or city holiday or ponto facultativo, with the page the
// fetch read it from.
type Holiday struct {
	Date   time.Time
	Name   string
	Scope  Scope
	Kind   calendar.Kind
	Source string
}

// Path returns where the holidays file for year lives inside dir.
func Path(dir string, year int) string {
	return filepath.Join(dir, strconv.Itoa(year)+".yml")
}

// Load reads and validates the holidays file for year. A missing file returns
// an error that matches fs.ErrNotExist, which callers report as a warning.
func Load(dir string, year int) (File, error) {
	path := Path(dir, year)
	data, err := os.ReadFile(path)
	if err != nil {
		return File{}, err
	}
	return Parse(path, data, year)
}

// Parse validates data, the content of the holidays file called name, with the
// same rules as Load.
func Parse(name string, data []byte, year int) (File, error) {
	var raw rawFile
	if err := yamlfile.DecodeBytes(name, data, &raw); err != nil {
		return File{}, err
	}
	f, err := raw.validate(year)
	if err != nil {
		return File{}, fmt.Errorf("%s: %w", name, err)
	}
	return f, nil
}

// For returns the holidays that apply to someone living in state and city.
// A location the file doesn't list has none.
func (f File) For(state, city string) []Holiday {
	for _, loc := range f.Locations {
		if loc.State == state && loc.City == city {
			return loc.Holidays
		}
	}
	return nil
}
