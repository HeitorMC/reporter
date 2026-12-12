// Package config loads config.yml and time_off.yml. It is the boundary for
// both files: everything is validated here once, and the values it returns are
// trusted by the rest of the code.
package config

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/HeitorMC/reporter/internal/yamlfile"
)

// DefaultHoursPerDay is used when config.yml leaves hours_per_day out.
const DefaultHoursPerDay = 8

// DefaultTimezone is used when config.yml leaves timezone out.
const DefaultTimezone = "America/Sao_Paulo"

// Config is a validated config.yml.
type Config struct {
	// Title is the report's first line, like "Acme Software - Globex LLC".
	Title string
	// FileName names the PDF: YYYY-MM_<FileName>.pdf.
	FileName    string
	HoursPerDay int
	// Location is where "the current month" is read from the clock.
	Location *time.Location
	Workers  []Worker
}

type rawConfig struct {
	Title       string      `yaml:"title"`
	FileName    string      `yaml:"file_name"`
	HoursPerDay int         `yaml:"hours_per_day"`
	Timezone    string      `yaml:"timezone"`
	Workers     []rawWorker `yaml:"workers"`
}

// LoadConfig reads and validates config.yml. A config with no workers is
// valid: a new client starts that way, and building a report is what needs one.
func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	return ParseConfig(path, data)
}

// ParseConfig validates data, the content of the config file called name, with
// the same rules as LoadConfig.
func ParseConfig(name string, data []byte) (Config, error) {
	var raw rawConfig
	if err := yamlfile.DecodeBytes(name, data, &raw); err != nil {
		return Config{}, err
	}
	cfg, err := raw.validate()
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", name, err)
	}
	return cfg, nil
}

func (r rawConfig) validate() (Config, error) {
	if err := r.validateHeader(); err != nil {
		return Config{}, err
	}
	loc, err := loadLocation(r.Timezone)
	if err != nil {
		return Config{}, err
	}
	workers, err := validateWorkers(r.Workers)
	if err != nil {
		return Config{}, err
	}
	hours := cmp.Or(r.HoursPerDay, DefaultHoursPerDay)
	return Config{Title: r.Title, FileName: r.FileName, HoursPerDay: hours, Location: loc, Workers: workers}, nil
}

func (r rawConfig) validateHeader() error {
	if strings.TrimSpace(r.Title) == "" {
		return errors.New(`title is empty; set the report's first line, like "Acme Software - Globex LLC"`)
	}
	if strings.TrimSpace(r.FileName) == "" || strings.ContainsAny(r.FileName, `/\`) {
		return fmt.Errorf(`file_name %q must be a plain name like "Globex"; the PDF is saved as YYYY-MM_<file_name>.pdf`, r.FileName)
	}
	if r.HoursPerDay < 0 || r.HoursPerDay > 24 {
		return fmt.Errorf("hours_per_day is %d; want 1 to 24, or leave it out for %d", r.HoursPerDay, DefaultHoursPerDay)
	}
	return nil
}

func loadLocation(name string) (*time.Location, error) {
	name = cmp.Or(name, DefaultTimezone)
	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("timezone %q is unknown; want an IANA name like %q", name, DefaultTimezone)
	}
	return loc, nil
}
