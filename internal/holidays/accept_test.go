package holidays

import (
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"reporter/internal/calendar"
)

func TestAcceptKeepsValidEntriesSortedAndExplainsTheRest(t *testing.T) {
	ok := func(date, name string) Candidate {
		return Candidate{Date: date, Name: name, Scope: "city", Kind: "holiday", SourceURL: "https://example.com/lei"}
	}
	candidates := []Candidate{
		ok("2026-09-08", "Nossa Senhora \x1b[31mda Graça\x1b[0m"),
		ok("2026-02-02", "Nossa Senhora dos Navegantes"),
		ok("2026-09-07", "Independência"),
		ok("2026-09-08", "Again"),
		ok("2025-02-02", "Last year"),
		{Date: "2026-03-01", Name: "No source", Scope: "city", Kind: "holiday", SourceURL: "a blog"},
		{Date: "2026-12-21", Name: "Ponto facultativo", Scope: "state", Kind: "ponto_facultativo", SourceURL: "https://example.com/decreto"},
		ok("2026-06-04", "Corpus Christi"),
	}
	kept, notes := Accept(2026, calendar.National(2026), candidates)
	names := []string{}
	for _, h := range kept {
		names = append(names, h.Name)
	}
	if want := []string{"Nossa Senhora dos Navegantes", "Corpus Christi", "Nossa Senhora da Graça"}; !reflect.DeepEqual(names, want) {
		t.Errorf("kept %q, want %q (Corpus Christi is a ponto facultativo nationally, so a city may make it a holiday)", names, want)
	}
	want := []string{
		`dropped 2026-09-07 "Independência": 2026-09-07 is a national holiday, which the report already counts`,
		`dropped 2026-09-08 "Again": 2026-09-08 was already submitted`,
		`dropped 2025-02-02 "Last year": date 2025-02-02 is not in 2026`,
		`dropped 2026-03-01 "No source": 2026-03-01 No source: source "a blog" must be the http(s) URL the holiday was read from`,
		`dropped 2026-12-21 "Ponto facultativo": a decree ponto facultativo; only holidays set by law are kept (202612061441-fetch-only-holidays-set-by-law)`,
	}
	if !reflect.DeepEqual(notes, want) {
		t.Errorf("notes =\n%s\nwant\n%s", strings.Join(notes, "\n"), strings.Join(want, "\n"))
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
