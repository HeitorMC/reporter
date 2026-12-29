package mcpserver

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/HeitorMC/reporter/internal/holidays"
)

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// proposeThenConfirm calls tool without confirm, checks file didn't change,
// then with confirm, and returns both results.
func proposeThenConfirm(t *testing.T, dir, tool, file string, args map[string]any) (WriteResult, WriteResult) {
	t.Helper()
	session := connect(t, dir)
	before := readOrEmpty(filepath.Join(dir, file))
	var proposed, written WriteResult
	call(t, session, tool, args, &proposed)
	if readOrEmpty(filepath.Join(dir, file)) != before || proposed.Applied || proposed.Next != nextShow {
		t.Fatalf("%s without confirm changed %s or claims it wrote: %+v", tool, file, proposed)
	}
	args["confirm"] = true
	call(t, session, tool, args, &written)
	if !written.Applied || written.Next != nextWritten {
		t.Fatalf("%s with confirm didn't write: %+v", tool, written)
	}
	return proposed, written
}

func readOrEmpty(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func TestAddWorkers(t *testing.T) {
	dir := clientFolder(t)
	proposed, _ := proposeThenConfirm(t, dir, "add_workers", "config.yml", map[string]any{
		"workers": []map[string]any{{"name": "João Lima", "state": "RN", "city": "Natal", "start": "2026-10-05"}}})
	c := proposed.Changes[0]
	if c.File != "config.yml" || c.Summary[0] != `add worker "João Lima" (Natal, RN)` || !strings.Contains(c.Diff, "+     start: 2026-10-05") {
		t.Errorf("proposed = %+v", c)
	}
	if !strings.Contains(read(t, filepath.Join(dir, "config.yml")), "name: João Lima") {
		t.Error("config.yml doesn't have the worker")
	}
}

func TestLeaveTeam(t *testing.T) {
	dir := clientFolder(t)
	proposed, _ := proposeThenConfirm(t, dir, "leave_team", "config.yml", map[string]any{"name": "Ana Souza", "last_day": "2026-11-30"})
	if proposed.Changes[0].Summary[0] != `"Ana Souza" leaves the team after 30/11/2026` || !strings.Contains(read(t, filepath.Join(dir, "config.yml")), "end: 2026-11-30") {
		t.Errorf("proposed = %+v", proposed)
	}
}

func TestAddAndRemoveTimeOff(t *testing.T) {
	dir := clientFolder(t)
	proposeThenConfirm(t, dir, "add_time_off", "time_off.yml", map[string]any{
		"entries": []map[string]any{{"worker": "Ana Souza", "from": "2026-10-13", "to": "2026-10-16", "label": "Vacation"}, {"worker": "Bruno Lima", "from": "2026-10-20"}}})
	got := read(t, filepath.Join(dir, "time_off.yml"))
	if !strings.Contains(got, "from: 2026-10-13\n    to: 2026-10-16\n    label: Vacation") || !strings.Contains(got, "worker: Bruno Lima\n    date: 2026-10-20\n    label: PTO") {
		t.Fatalf("time_off.yml:\n%s", got)
	}
	proposeThenConfirm(t, dir, "remove_time_off", "time_off.yml", map[string]any{"number": 2})
	if strings.Contains(read(t, filepath.Join(dir, "time_off.yml")), "Vacation") {
		t.Error("entry 2 is still there")
	}
}

func TestAnswerPonto(t *testing.T) {
	dir := clientFolder(t)
	proposeThenConfirm(t, dir, "answer_ponto", "time_off.yml", map[string]any{"date": "2026-12-24", "answer": "off"})
	if !strings.Contains(read(t, filepath.Join(dir, "time_off.yml")), "2026-12-24: off") {
		t.Error("answer not saved")
	}
}

func TestRemoveHoliday(t *testing.T) {
	dir := clientFolder(t)
	proposed, _ := proposeThenConfirm(t, dir, "remove_holiday", filepath.Join("holidays", "2026.yml"), map[string]any{"state": "RS", "city": "Cidade Exemplo", "date": "2026-09-08"})
	if proposed.Changes[0].File != filepath.Join("holidays", "2026.yml") || strings.Contains(read(t, filepath.Join(dir, "holidays", "2026.yml")), "Graça") {
		t.Errorf("proposed = %+v", proposed)
	}
}

func TestWriteErrorsCarryTheBadValue(t *testing.T) {
	session := connect(t, clientFolder(t))
	tests := []struct {
		tool string
		args map[string]any
		want string
	}{
		{"leave_team", map[string]any{"name": "Ana Souza", "last_day": "30/11/2026"}, `last_day: "30/11/2026" is not a YYYY-MM-DD date`},
		{"leave_team", map[string]any{"name": "Nobody", "last_day": "2026-11-30"}, `worker "Nobody" not in config.yml`},
		{"answer_ponto", map[string]any{"date": "2026-12-24", "answer": "maybe"}, `answer "maybe" must be off or worked`},
		{"add_time_off", map[string]any{"entries": []map[string]any{{"worker": "Nobody", "from": "2026-10-13"}}}, `worker "Nobody" not in config.yml`},
		{"remove_time_off", map[string]any{"number": 9}, "time off entry 9 doesn't exist; want 1 to 1"},
		{"add_workers", map[string]any{"workers": []map[string]any{{"name": "X", "state": "XX", "city": "Y"}}}, `state "XX" is not a Brazilian state code`},
	}
	for _, tt := range tests {
		if got := callError(t, session, tt.tool, tt.args); !strings.Contains(got, tt.want) {
			t.Errorf("%s(%v) = %s, want %q", tt.tool, tt.args, got, tt.want)
		}
	}
}

func TestIntakeProposesWorkersBeforeTheirTimeOff(t *testing.T) {
	dir := clientFolder(t)
	session := connect(t, dir)
	text := "Marina Costa from Salvador BA. Marina off 2026-10-13 to 2026-10-16"
	var proposed IntakeResult
	call(t, session, "intake", map[string]any{"text": text}, &proposed)
	if len(proposed.Changes) != 1 || proposed.Changes[0].File != "config.yml" || !strings.Contains(proposed.Next, "proposed once they're saved") {
		t.Fatalf("proposed = %+v", proposed)
	}
	var written IntakeResult
	call(t, session, "intake", map[string]any{"text": text, "confirm": true}, &written)
	if len(written.Changes) != 2 || !written.Applied || !strings.Contains(read(t, filepath.Join(dir, "time_off.yml")), "worker: Marina Costa\n    from: 2026-10-13") {
		t.Errorf("written = %+v", written)
	}
}

func TestIntakeSaysWhatItCouldntRead(t *testing.T) {
	var got IntakeResult
	call(t, connect(t, clientFolder(t)), "intake", map[string]any{"text": "ana is out the friday after next", "confirm": true}, &got)
	if got.Applied || len(got.Changes) != 0 || len(got.Problems) != 1 || !strings.Contains(got.Problems[0], "not understood") {
		t.Errorf("got = %+v", got)
	}
}

func TestWritePDF(t *testing.T) {
	dir := clientFolder(t)
	f := &fakes{}
	session := connectWith(t, dir, f)
	var proposed, written WriteResult
	call(t, session, "write_pdf", map[string]any{"month": "2026-09"}, &proposed)
	if len(f.pdfs) != 0 || proposed.Changes[0].File != "2026-09_Globex.pdf" || proposed.Changes[0].Summary[0] != "write the September 2026 report" {
		t.Fatalf("proposed = %+v, wrote %q", proposed, f.pdfs)
	}
	call(t, session, "write_pdf", map[string]any{"month": "2026-09", "confirm": true}, &written)
	if !slices.Equal(f.pdfs, []string{filepath.Join(dir, "2026-09_Globex.pdf")}) || !written.Applied {
		t.Errorf("wrote %q, result %+v", f.pdfs, written)
	}
}

func TestWritePDFWaitsForPontos(t *testing.T) {
	got := callError(t, connect(t, clientFolder(t)), "write_pdf", map[string]any{"month": "2026-12", "confirm": true})
	if !strings.Contains(got, "answer the pontos facultativos first (answer_ponto): 2026-12-24 Véspera de Natal") {
		t.Errorf("error = %s", got)
	}
}

func TestWritePDFStaysInTheClientFolder(t *testing.T) {
	dir := clientFolder(t)
	writeFile(t, filepath.Join(dir, "config.yml"), "title: T\nfile_name: ../outside\nworkers:\n  - {name: Ana, state: SP, city: X}\n")
	f := &fakes{}
	got := callError(t, connectWith(t, dir, f), "write_pdf", map[string]any{"month": "2026-09", "confirm": true})
	if len(f.pdfs) != 0 || !strings.Contains(got, `file_name "../outside" must be a plain name`) {
		t.Errorf("wrote %q, error %s", f.pdfs, got)
	}
}

func TestFetchHolidaysAsksFirst(t *testing.T) {
	dir := clientFolder(t)
	f := &fakes{fetcher: &cannedFetcher{candidates: []holidays.Candidate{{Date: "2027-07-02", Name: "Independência", Scope: "state", Kind: "holiday", SourceURL: "https://example.org/lei"}}}}
	session := connectWith(t, dir, f)
	var plan FetchResult
	call(t, session, "fetch_holidays", map[string]any{"year": 2027}, &plan)
	if len(f.fetcher.asked) != 0 || !strings.Contains(plan.Changes[0].Summary[0], "fetch the 2027 holidays of Cidade Exemplo RS, Curitiba PR, São Paulo SP, Florianópolis SC with test-model") || !strings.Contains(plan.Next, "spends the person's Ollama key") {
		t.Fatalf("plan = %+v, asked %q", plan, f.fetcher.asked)
	}
	var done FetchResult
	call(t, session, "fetch_holidays", map[string]any{"year": 2027, "confirm": true}, &done)
	if len(f.fetcher.asked) != 4 || !done.Applied || !strings.Contains(done.Log, "2027-07-02 Independência") {
		t.Errorf("done = %+v, asked %q", done, f.fetcher.asked)
	}
	if !strings.Contains(read(t, filepath.Join(dir, "holidays", "2027.yml")), "Independência") {
		t.Error("holidays/2027.yml not written")
	}
}

func TestFetchHolidaysWithoutAKey(t *testing.T) {
	got := callError(t, connect(t, clientFolder(t)), "fetch_holidays", map[string]any{"year": 2027, "confirm": true})
	if !strings.Contains(got, "OLLAMA_API_KEY is not set") {
		t.Errorf("error = %s", got)
	}
}
