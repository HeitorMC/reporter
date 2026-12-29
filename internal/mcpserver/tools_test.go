package mcpserver

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestGetTeam(t *testing.T) {
	var team Team
	call(t, connect(t, clientFolder(t)), "get_team", nil, &team)
	var names []string
	for _, w := range team.Workers {
		names = append(names, w.Name)
	}
	if team.Title != "Acme Software - Globex LLC" || team.HoursPerDay != 8 || !slices.Equal(names, []string{"Ana Souza", "Bruno Lima", "Carla Mendes", "Diego Rocha"}) {
		t.Errorf("team = %+v", team)
	}
}

func TestGetTeamShowsWhoLeft(t *testing.T) {
	dir := clientFolder(t)
	writeFile(t, filepath.Join(dir, "config.yml"), "title: T\nfile_name: T\nworkers:\n  - {name: Ana, state: SP, city: X, start: 2026-03-02, end: 2026-11-30}\n")
	var team Team
	call(t, connect(t, dir), "get_team", nil, &team)
	if w := team.Workers[0]; w.Start != "2026-03-02" || w.End != "2026-11-30" {
		t.Errorf("worker = %+v", w)
	}
}

func TestListTimeOff(t *testing.T) {
	dir := clientFolder(t)
	writeFile(t, filepath.Join(dir, "time_off.yml"), "time_off:\n  - {worker: Diego Rocha, date: 2026-09-04}\n  - {worker: Ana Souza, from: 2026-10-13, to: 2026-10-16, label: Vacation}\npontos_facultativos:\n  2026-12-31: worked\n  2026-12-24: off\n")
	var got TimeOff
	call(t, connect(t, dir), "list_time_off", nil, &got)
	want := TimeOff{
		Entries: []TimeOffEntry{{1, "Diego Rocha", "2026-09-04", "2026-09-04", "PTO"}, {2, "Ana Souza", "2026-10-13", "2026-10-16", "Vacation"}},
		Pontos:  []PontoAnswer{{"2026-12-24", "off"}, {"2026-12-31", "worked"}},
	}
	if !slices.Equal(got.Entries, want.Entries) || !slices.Equal(got.Pontos, want.Pontos) {
		t.Errorf("time off = %+v\nwant %+v", got, want)
	}
}

func TestListHolidaysMarksPlacesNotFetched(t *testing.T) {
	var got Holidays
	call(t, connect(t, clientFolder(t)), "list_holidays", map[string]any{"year": 2026}, &got)
	if got.Year != 2026 || len(got.Places) != 4 {
		t.Fatalf("holidays = %+v", got)
	}
	var fetched []string
	for _, p := range got.Places {
		if p.Fetched {
			fetched = append(fetched, p.City+": "+p.Holidays[0].Name)
		}
	}
	if !slices.Equal(fetched, []string{"Cidade Exemplo: Nossa Senhora da Graça"}) {
		t.Errorf("fetched = %q", fetched)
	}
}

func TestListHolidaysDefaultsToTheCurrentYear(t *testing.T) {
	var got Holidays
	call(t, connect(t, clientFolder(t)), "list_holidays", nil, &got)
	if got.Year != 2026 {
		t.Errorf("year = %d", got.Year)
	}
}

func TestPreviewSeptember(t *testing.T) {
	var got MonthPreview
	call(t, connect(t, clientFolder(t)), "preview_month", map[string]any{"month": "2026-09"}, &got)
	want := []WorkedRow{{"Ana Souza", 21, 168}, {"Bruno Lima", 21, 168}, {"Carla Mendes", 21, 168}, {"Diego Rocha", 19, 152}}
	if !slices.Equal(got.Worked, want) {
		t.Errorf("worked = %+v", got.Worked)
	}
	diego := got.Off[len(got.Off)-1]
	if !slices.Equal(diego.Reasons, []string{"PTO (04/sep)", "Dia da Independência (07/sep)", "Nossa Senhora da Graça (08/sep)"}) {
		t.Errorf("Diego's hours off = %+v", diego)
	}
	if !strings.Contains(got.Preview, "│ Diego Rocha  │          19 │          152 │") || strings.Contains(got.Preview, "\x1b[") {
		t.Errorf("preview:\n%q", got.Preview)
	}
}

func TestPreviewWaitsForPontos(t *testing.T) {
	var got MonthPreview
	call(t, connect(t, clientFolder(t)), "preview_month", map[string]any{"month": "2026-12"}, &got)
	if len(got.Worked) != 0 || got.Preview != "" || !slices.Equal(got.UnansweredPontos, []PontoDay{{"2026-12-24", "Véspera de Natal"}, {"2026-12-31", "Véspera de Ano Novo"}}) {
		t.Errorf("preview = %+v", got)
	}
}

func TestPreviewDefaultsToTheCurrentMonth(t *testing.T) {
	var got MonthPreview
	call(t, connect(t, clientFolder(t)), "preview_month", nil, &got)
	if got.Month != "2026-09" {
		t.Errorf("month = %s", got.Month)
	}
}

func TestToolErrors(t *testing.T) {
	session := connect(t, clientFolder(t))
	if got := callError(t, session, "preview_month", map[string]any{"month": "09/2026"}); !strings.Contains(got, `month "09/2026" is not YYYY-MM, like 2026-09`) {
		t.Errorf("bad month: %s", got)
	}
	empty := connect(t, t.TempDir())
	if got := callError(t, empty, "get_team", nil); !strings.Contains(got, "config.yml") || !strings.Contains(got, "start a client with report init") {
		t.Errorf("no config: %s", got)
	}
}

func TestServeStdioChecksTheFolder(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.yml")
	writeFile(t, file, "")
	deps := Deps{Now: fixedNow, Version: "test"}
	if err := ServeStdio(t.Context(), file, deps); err == nil || !strings.Contains(err.Error(), "is a file; want the client folder") {
		t.Errorf("file: %v", err)
	}
	if err := ServeStdio(t.Context(), filepath.Join(t.TempDir(), "missing"), deps); err == nil || !strings.Contains(err.Error(), "no such file") {
		t.Errorf("missing: %v", err)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
