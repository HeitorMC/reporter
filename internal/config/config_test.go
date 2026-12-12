package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
)

func TestLoadConfigReadsEveryField(t *testing.T) {
	cfg, err := LoadConfig(filepath.Join("testdata", "config.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Title != "Acme Software - Globex LLC" || cfg.FileName != "Globex" || cfg.HoursPerDay != 6 {
		t.Errorf("header = %q, %q, %d", cfg.Title, cfg.FileName, cfg.HoursPerDay)
	}
	if cfg.Location.String() != "America/Manaus" {
		t.Errorf("Location = %s, want America/Manaus", cfg.Location)
	}
	want := Worker{Name: "Bruno Lima", State: "SC", City: "Florianópolis",
		Start: calendar.Date(2026, time.November, 10), End: calendar.Date(2027, time.March, 31)}
	if len(cfg.Workers) != 2 || cfg.Workers[1] != want {
		t.Errorf("Workers = %+v, want second to be %+v", cfg.Workers, want)
	}
}

func TestLoadConfigDefaults(t *testing.T) {
	cfg, err := LoadConfig(writeYAML(t, validHeader+ana))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HoursPerDay != DefaultHoursPerDay || cfg.Location.String() != DefaultTimezone {
		t.Errorf("defaults = %d, %s", cfg.HoursPerDay, cfg.Location)
	}
	if !cfg.Workers[0].Start.IsZero() || !cfg.Workers[0].End.IsZero() {
		t.Errorf("Start and End = %s, %s, want zero", cfg.Workers[0].Start, cfg.Workers[0].End)
	}
}

const validHeader = "title: Acme Software - Globex LLC\nfile_name: Globex\n"
const ana = "workers:\n  - {name: Ana Souza, state: SP, city: São Paulo}\n"

func TestLoadConfigErrors(t *testing.T) {
	tests := map[string]struct{ yaml, want string }{
		"no title":         {"file_name: Globex\n" + ana, `title is empty; set the report's first line, like "Acme Software - Globex LLC"`},
		"no file name":     {"title: T\n" + ana, `file_name "" must be a plain name like "Globex"; the PDF is saved as YYYY-MM_<file_name>.pdf`},
		"path file name":   {"title: T\nfile_name: a/b\n" + ana, `file_name "a/b" must be a plain name like "Globex"; the PDF is saved as YYYY-MM_<file_name>.pdf`},
		"hours":            {validHeader + "hours_per_day: 25\n" + ana, "hours_per_day is 25; want 1 to 24, or leave it out for 8"},
		"timezone":         {validHeader + "timezone: Brazil/Nowhere\n" + ana, `timezone "Brazil/Nowhere" is unknown; want an IANA name like "America/Sao_Paulo"`},
		"no name":          {validHeader + "workers:\n  - {state: SP, city: São Paulo}\n", "worker 1: name is empty"},
		"bad state":        {validHeader + "workers:\n  - {name: Ana Souza, state: sp, city: São Paulo}\n", `worker 1: Ana Souza: state "sp" is not a Brazilian state code like "SP"`},
		"no city":          {validHeader + "workers:\n  - {name: Ana Souza, state: SP}\n", "worker 1: Ana Souza: city is empty"},
		"bad start":        {validHeader + "workers:\n  - {name: Ana Souza, state: SP, city: X, start: 2026-13-01}\n", `worker 1: Ana Souza: start: "2026-13-01" is not a YYYY-MM-DD date`},
		"end before start": {validHeader + "workers:\n  - {name: Ana Souza, state: SP, city: X, start: 2026-05-01, end: 2026-04-30}\n", "worker 1: Ana Souza: end 2026-04-30 is before start 2026-05-01"},
		"repeated name":    {validHeader + ana + "  - {name: Ana Souza, state: RJ, city: Niterói}\n", `worker 2: name "Ana Souza" repeats worker 1`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			path := writeYAML(t, tt.yaml)
			_, err := LoadConfig(path)
			if got := errorWithoutPath(err, path); got != tt.want {
				t.Errorf("error = %q\nwant    %q", got, tt.want)
			}
		})
	}
}

func TestLoadConfigRejectsUnknownKeys(t *testing.T) {
	_, err := LoadConfig(writeYAML(t, validHeader+"workers:\n  - {name: Ana Souza, state: SP, city: X, start_date: 2026-01-01}\n"))
	if err == nil || !strings.Contains(err.Error(), "start_date") {
		t.Fatalf("error = %v, want one naming start_date", err)
	}
}

func TestWorkerActive(t *testing.T) {
	w := Worker{Start: calendar.Date(2026, time.November, 10), End: calendar.Date(2026, time.November, 20)}
	tests := map[int]bool{9: false, 10: true, 15: true, 20: true, 21: false}
	for day, want := range tests {
		if got := w.Active(calendar.Date(2026, time.November, day)); got != want {
			t.Errorf("Active(%d/nov) = %v, want %v", day, got, want)
		}
	}
	if !(Worker{}).Active(calendar.Date(2026, time.January, 1)) {
		t.Error("a worker with no start or end must always be active")
	}
}

func TestExampleFilesLoad(t *testing.T) {
	cfg, err := LoadConfig(filepath.Join("..", "..", "config.example.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTimeOff(filepath.Join("..", "..", "time_off.example.yml"), cfg.Workers); err != nil {
		t.Fatal(err)
	}
}

func writeYAML(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "file.yml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func errorWithoutPath(err error, path string) string {
	if err == nil {
		return "<nil>"
	}
	return strings.TrimPrefix(err.Error(), path+": ")
}

func TestParseConfigAcceptsANewClientWithNoWorkers(t *testing.T) {
	cfg, err := ParseConfig("config.yml", []byte(validHeader))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Workers) != 0 {
		t.Errorf("Workers = %+v, want none", cfg.Workers)
	}
}

func TestSortedByNameReadsAccentsTheBrazilianWay(t *testing.T) {
	workers := []Worker{{Name: "Zé"}, {Name: "Ana"}, {Name: "Álvaro"}}
	var got []string
	for _, w := range SortedByName(workers) {
		got = append(got, w.Name)
	}
	if want := []string{"Álvaro", "Ana", "Zé"}; !slices.Equal(got, want) {
		t.Errorf("SortedByName = %q, want %q", got, want)
	}
	if workers[0].Name != "Zé" {
		t.Error("SortedByName changed its argument")
	}
}
