package holidays

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
)

const saoPaulo = `year: 2026
locations:
  - state: SP
    city: São Paulo
    holidays:
      - {date: 2026-01-25, name: Aniversário de São Paulo, scope: city, kind: holiday, source: "https://example.com/a"}
      - {date: 2026-07-09, name: Revolução Constitucionalista, scope: state, kind: holiday, source: "https://example.com/b"}
`

func TestLoadAndFor(t *testing.T) {
	f, err := Load(writeHolidays(t, 2026, saoPaulo), 2026)
	if err != nil {
		t.Fatal(err)
	}
	got := f.For("SP", "São Paulo")
	want := Holiday{Date: calendar.Date(2026, time.January, 25), Name: "Aniversário de São Paulo",
		Scope: ScopeCity, Kind: calendar.Holiday, Source: "https://example.com/a"}
	if len(got) != 2 || got[0] != want {
		t.Errorf("For(SP, São Paulo) = %+v, want first %+v", got, want)
	}
	if other := f.For("SP", "Campinas"); len(other) != 0 {
		t.Errorf("For(SP, Campinas) = %+v, want none", other)
	}
}

func TestLoadMissingFileMatchesErrNotExist(t *testing.T) {
	_, err := Load(t.TempDir(), 2026)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Load error = %v, want fs.ErrNotExist", err)
	}
}

func TestLoadErrors(t *testing.T) {
	loc := "year: 2026\nlocations:\n  - state: SP\n    city: São Paulo\n    holidays:\n"
	entry := func(fields string) string { return loc + "      - {" + fields + "}\n" }
	ok := `name: X, scope: city, kind: holiday, source: "https://example.com"`
	tests := map[string]struct{ yaml, want string }{
		"year":          {"year: 2025\nlocations: []\n", "year is 2025; want 2026 to match the file name"},
		"no locations":  {"year: 2026\n", "locations is empty; run report holidays fetch"},
		"no city":       {"year: 2026\nlocations:\n  - {state: SP}\n", `location "SP"/"" needs both state and city`},
		"twice":         {loc + "  - {state: SP, city: São Paulo}\n", "location SP/São Paulo is listed twice"},
		"bad date":      {entry("date: 25/01, " + ok), `SP/São Paulo holiday 1: date: "25/01" is not a YYYY-MM-DD date`},
		"other year":    {entry("date: 2025-01-25, " + ok), "SP/São Paulo holiday 1: date 2025-01-25 is not in 2026"},
		"no name":       {entry(`date: 2026-01-25, scope: city, kind: holiday, source: "https://example.com"`), "SP/São Paulo holiday 1: 2026-01-25: name is empty"},
		"scope":         {entry(`date: 2026-01-25, name: X, scope: town, kind: holiday, source: "https://example.com"`), `SP/São Paulo holiday 1: 2026-01-25 X: scope "town" must be state or city`},
		"kind":          {entry(`date: 2026-01-25, name: X, scope: city, kind: optional, source: "https://example.com"`), `SP/São Paulo holiday 1: 2026-01-25 X: kind "optional" must be holiday or ponto_facultativo`},
		"source":        {entry(`date: 2026-01-25, name: X, scope: city, kind: holiday, source: "a page"`), `SP/São Paulo holiday 1: 2026-01-25 X: source "a page" must be the http(s) URL the holiday was read from`},
		"repeated date": {entry("date: 2026-01-25, "+ok) + "      - {date: 2026-01-25, " + ok + "}\n", "SP/São Paulo: date 2026-01-25 is listed twice"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := writeHolidays(t, 2026, tt.yaml)
			_, err := Load(dir, 2026)
			got := "<nil>"
			if err != nil {
				got = strings.TrimPrefix(err.Error(), Path(dir, 2026)+": ")
			}
			if got != tt.want {
				t.Errorf("error = %q\nwant    %q", got, tt.want)
			}
		})
	}
}

func TestExampleFileLoads(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "holidays.example.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Load(writeHolidays(t, 2026, string(content)), 2026); err != nil {
		t.Fatal(err)
	}
}

func writeHolidays(t *testing.T, year int, content string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(Path(dir, year), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}
