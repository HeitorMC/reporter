package store

import (
	"fmt"
	"path/filepath"
	"slices"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/yamlfile"
)

// Files are the data files of one client folder.
type Files struct {
	Config      string
	TimeOff     string
	HolidaysDir string
}

// InDir returns the usual file names inside a client folder.
func InDir(dir string) Files {
	return Files{
		Config:      filepath.Join(dir, "config.yml"),
		TimeOff:     filepath.Join(dir, "time_off.yml"),
		HolidaysDir: filepath.Join(dir, "holidays"),
	}
}

func checkConfig(name string, data []byte) error {
	_, err := config.ParseConfig(name, data)
	return err
}

// itemIndex returns the position in seq of the mapping whose key holds value,
// or -1.
func itemIndex(seq *yaml.Node, key, value string) int {
	return slices.IndexFunc(seq.Content, func(item *yaml.Node) bool {
		v := yamlfile.Lookup(item, key)
		return v != nil && v.Value == value
	})
}

func dateNode(day time.Time) *yaml.Node {
	if day.IsZero() {
		return nil
	}
	return yamlfile.Plain(day.Format(time.DateOnly))
}

func dayMonth(day time.Time) string {
	return day.Format("02/01/2006")
}

func notFound(what, value, file string) error {
	return fmt.Errorf("%s %q not in %s", what, value, filepath.Base(file))
}
