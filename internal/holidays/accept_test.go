package holidays

import (
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
)

func entry(date, name, scope, kind, source string) Entry {
	return Entry{Normalized: Candidate{Date: date, Name: name, Scope: scope, Kind: kind, SourceURL: source}}
}

func cityHoliday(date, name string) Entry {
	return entry(date, name, "city", "holiday", "https://example.com/lei")
}

func TestAcceptKeepsValidEntriesSorted(t *testing.T) {
	result := Accept(2026, calendar.National(2026), []Entry{
		cityHoliday("2026-09-08", "Nossa Senhora da Graça"),
		cityHoliday("2026-02-02", "Nossa Senhora dos Navegantes"),
		cityHoliday("2026-06-04", "Corpus Christi"),
	})
	var names []string
	for _, h := range result.Kept {
		names = append(names, h.Name)
	}
	// Corpus Christi is a ponto facultativo nationally, so a city may make it a holiday.
	if want := []string{"Nossa Senhora dos Navegantes", "Corpus Christi", "Nossa Senhora da Graça"}; !reflect.DeepEqual(names, want) || len(result.Dropped) != 0 {
		t.Errorf("kept %q, dropped %+v; want %q", names, result.Dropped, want)
	}
}

func TestAcceptDropsWithAReason(t *testing.T) {
	tests := []struct {
		entry  Entry
		reason Reason
		note   string
	}{
		{cityHoliday("08/09", "X"), ReasonBadDate, `dropped 08/09 "X": date: "08/09" is not a YYYY-MM-DD date`},
		{cityHoliday("2025-02-02", "Last year"), ReasonWrongYear, `dropped 2025-02-02 "Last year": date 2025-02-02 is not in 2026`},
		{cityHoliday("2026-09-08", ""), ReasonMissingName, `dropped 2026-09-08 "": 2026-09-08: name is empty`},
		{entry("2026-03-01", "X", "country", "holiday", "https://example.com"), ReasonBadScope, `dropped 2026-03-01 "X": 2026-03-01 X: scope "country" must be state or city`},
		{entry("2026-03-01", "X", "city", "", "https://example.com"), ReasonBadKind, `dropped 2026-03-01 "X": 2026-03-01 X: kind "" must be holiday or ponto_facultativo`},
		{entry("2026-03-01", "X", "city", "holiday", "a blog"), ReasonBadSource, `dropped 2026-03-01 "X": 2026-03-01 X: source "a blog" must be the http(s) URL the holiday was read from`},
		{entry("2026-12-21", "Ponto facultativo", "state", "ponto_facultativo", "https://example.com"), ReasonDecreePonto,
			`dropped 2026-12-21 "Ponto facultativo": a decree ponto facultativo; only holidays set by law are kept (202612061441-fetch-only-holidays-set-by-law)`},
		{cityHoliday("2026-09-07", "Independência"), ReasonNationalHoliday, `dropped 2026-09-07 "Independência": 2026-09-07 is a national holiday, which the report already counts`},
	}
	for _, tt := range tests {
		result := Accept(2026, calendar.National(2026), []Entry{tt.entry})
		if len(result.Dropped) != 1 || result.Dropped[0].Reason != tt.reason || result.Dropped[0].Note() != tt.note {
			t.Errorf("Accept(%+v).Dropped = %+v\nwant reason %s, note %q", tt.entry.Normalized, result.Dropped, tt.reason, tt.note)
		}
	}
}

func TestAcceptDropsARepeatedDate(t *testing.T) {
	result := Accept(2026, calendar.National(2026), []Entry{cityHoliday("2026-09-08", "First"), cityHoliday("2026-09-08", "Again")})
	if len(result.Kept) != 1 || len(result.Dropped) != 1 || result.Dropped[0].Reason != ReasonDuplicate {
		t.Errorf("result = %+v", result)
	}
}

func TestAcceptKeepsTheWholeEntryInADrop(t *testing.T) {
	e := cityHoliday("2026-09-07", "Independência")
	e.Raw = []byte(`{"data":"07/09/2026"}`)
	e.Changes = []string{`date "07/09/2026" → "2026-09-07"`}
	if dropped := Accept(2026, calendar.National(2026), []Entry{e}).Dropped[0].Entry; !reflect.DeepEqual(dropped, e) {
		t.Errorf("dropped entry = %+v, want %+v", dropped, e)
	}
}

func TestCleanText(t *testing.T) {
	tests := map[string]string{
		"Nossa Senhora \x1b[1;31mda Graça\x1b[0m": "Nossa Senhora da Graça",
		"  Aniversário\nda\tcidade\x07 ":          "Aniversário da cidade",
	}
	for in, want := range tests {
		if got := cleanText(in); got != want {
			t.Errorf("cleanText(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSaveWritesAFileThatLoadsBack(t *testing.T) {
	graça := Holiday{Date: calendar.Date(2026, time.September, 8), Name: "Nossa Senhora da Graça",
		Scope: ScopeCity, Kind: calendar.Holiday, Source: "https://example.com/lei"}
	f := File{Year: 2026}.
		WithLocation(Location{State: "SP", City: "São Paulo", Holidays: []Holiday{}}).
		WithLocation(Location{State: "RS", City: "Cidade Exemplo", Holidays: []Holiday{graça}})
	dir := t.TempDir() + "/holidays"
	if err := Save(dir, f); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(dir, 2026)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded, f) || loaded.Locations[0].State != "RS" {
		t.Errorf("loaded =\n%+v\nwant\n%+v (sorted by state)", loaded, f)
	}
	content, _ := os.ReadFile(Path(dir, 2026))
	if !strings.HasPrefix(string(content), "# Written by report holidays fetch.") {
		t.Errorf("file starts with %q, want the review header", string(content)[:40])
	}
}

func TestWithLocationReplacesTheSamePlace(t *testing.T) {
	f := File{Year: 2026}.WithLocation(Location{State: "SP", City: "São Paulo", Holidays: []Holiday{{Name: "old"}}})
	f = f.WithLocation(Location{State: "SP", City: "São Paulo", Holidays: []Holiday{{Name: "new"}}})
	if len(f.Locations) != 1 || f.Locations[0].Holidays[0].Name != "new" || !f.Has("SP", "São Paulo") || f.Has("SP", "Campinas") {
		t.Errorf("locations = %+v", f.Locations)
	}
}
