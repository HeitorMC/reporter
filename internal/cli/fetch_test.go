package cli

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/HeitorMC/reporter/internal/holidays"
)

func city(date, name string) holidays.Candidate {
	return holidays.Candidate{Date: date, Name: name, Scope: "city", Kind: "holiday", SourceURL: "https://example.com/lei"}
}

// fetch runs report holidays fetch with paths pointing into the copied testdata.
func (r *testRun) fetch(args ...string) int {
	paths := []string{"--config", r.path("config.yml"), "--holidays-dir", r.path("holidays")}
	return r.app.Run(r.t.Context(), append(append([]string{"holidays", "fetch"}, args...), paths...))
}

func TestFetchSkipsPlacesAlreadyInTheFile(t *testing.T) {
	r := newTestRun(t, false)
	r.fetcher.byPlace = map[string][]holidays.Candidate{"SP/São Paulo": {city("2026-01-25", "Aniversário de São Paulo")}}
	if code := r.fetch("2026"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	if want := []string{"PR/Curitiba", "SP/São Paulo", "SC/Florianópolis"}; !slices.Equal(r.fetcher.asked, want) {
		t.Errorf("asked %q, want %q (RS/Cidade Exemplo is already in the file)", r.fetcher.asked, want)
	}
	f := loadHolidays(t, r, 2026)
	if len(f.Locations) != 4 || len(f.For("RS", "Cidade Exemplo")) != 1 || f.For("SP", "São Paulo")[0].Name != "Aniversário de São Paulo" {
		t.Errorf("file = %+v", f)
	}
	for _, want := range []string{"SP/São Paulo:\n  2026-01-25 Aniversário de São Paulo (city holiday) https://example.com/lei\n",
		"PR/Curitiba:\n  no state or city holidays found\n", "Check every entry against its source"} {
		if !strings.Contains(r.stdout.String(), want) {
			t.Errorf("stdout is missing %q:\n%s", want, r.stdout)
		}
	}
	if r.fetcher.model != DefaultModel {
		t.Errorf("model = %q, want %q", r.fetcher.model, DefaultModel)
	}
}

func TestFetchForceAsksAgainAndUsesTheModelFlag(t *testing.T) {
	r := newTestRun(t, false)
	if code := r.fetch("2026", "--force", "--model", "qwen3:32b"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	if len(r.fetcher.asked) != 4 || r.fetcher.model != "qwen3:32b" {
		t.Errorf("asked %q with %q, want all 4 places with qwen3:32b", r.fetcher.asked, r.fetcher.model)
	}
	if got := loadHolidays(t, r, 2026).For("RS", "Cidade Exemplo"); len(got) != 0 {
		t.Errorf("RS/Cidade Exemplo = %+v, want the new empty answer to replace the old one", got)
	}
}

func TestFetchDropsBadEntriesWithANote(t *testing.T) {
	r := newTestRun(t, false)
	r.fetcher.byPlace = map[string][]holidays.Candidate{"SP/São Paulo": {city("2026-09-07", "Independência")}}
	if code := r.fetch("2026"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	if !strings.Contains(r.stdout.String(), `dropped 2026-09-07 "Independência": 2026-09-07 is a national holiday`) {
		t.Errorf("stdout is missing the note:\n%s", r.stdout)
	}
	if got := loadHolidays(t, r, 2026).For("SP", "São Paulo"); len(got) != 0 {
		t.Errorf("SP/São Paulo = %+v, want the national date dropped", got)
	}
}

func TestFetchTraceWritesOneFilePerPlace(t *testing.T) {
	r := newTestRun(t, false)
	r.fetcher.byPlace = map[string][]holidays.Candidate{"SP/São Paulo": {city("2026-01-25", "Aniversário de São Paulo"), city("2026-09-07", "Independência")}}
	traces := filepath.Join(r.dir, "traces")
	if code := r.fetch("2026", "--trace", traces); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	files, _ := filepath.Glob(filepath.Join(traces, "*.json"))
	if len(files) != 3 {
		t.Fatalf("trace files = %q, want one per place fetched", files)
	}
	content, err := os.ReadFile(filepath.Join(traces, "2026-SP-são-paulo-20260930T120000Z.json"))
	if err != nil {
		t.Fatal(err)
	}
	var trace holidays.Trace
	if err := json.Unmarshal(content, &trace); err != nil {
		t.Fatal(err)
	}
	if trace.Model != DefaultModel || trace.Year != 2026 || len(trace.Kept) != 1 || trace.Dropped[0].Reason != holidays.ReasonNationalHoliday {
		t.Errorf("trace = %+v", trace)
	}
	if !strings.Contains(r.stdout.String(), "  trace: "+traces) {
		t.Errorf("stdout doesn't name the trace files:\n%s", r.stdout)
	}
}

func TestFetchWithoutTraceWritesNone(t *testing.T) {
	r := newTestRun(t, false)
	if code := r.fetch("2026"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	if strings.Contains(r.stdout.String(), "trace:") {
		t.Errorf("stdout mentions a trace without --trace:\n%s", r.stdout)
	}
}

func TestFetchDoesNotSaveAPlaceWhoseEntriesWereAllDropped(t *testing.T) {
	// Regression: saving it recorded "no holidays", and the next fetch skipped
	// the place for good. A live glm-5.4 answer with no names did this.
	r := newTestRun(t, false)
	noName := holidays.Candidate{Date: "2026-07-09", Scope: "state", Kind: "holiday", SourceURL: "https://example.com/lei"}
	r.fetcher.byPlace = map[string][]holidays.Candidate{"SP/São Paulo": {noName}}
	if code := r.fetch("2026"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	if !strings.Contains(r.stdout.String(), "nothing usable came back, so SP/São Paulo isn't saved; the next fetch tries it again") {
		t.Errorf("stdout doesn't explain the skip:\n%s", r.stdout)
	}
	if loadHolidays(t, r, 2026).Has("SP", "São Paulo") {
		t.Error("SP/São Paulo was saved with no holidays")
	}
	r.fetcher.asked = nil
	r.fetch("2026")
	if !slices.Equal(r.fetcher.asked, []string{"SP/São Paulo"}) {
		t.Errorf("second fetch asked %q, want São Paulo again", r.fetcher.asked)
	}
}

func TestFetchSavesAPlaceThatHasNoHolidays(t *testing.T) {
	r := newTestRun(t, false)
	if code := r.fetch("2026"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	if !loadHolidays(t, r, 2026).Has("SP", "São Paulo") {
		t.Error("an empty answer with nothing dropped means no holidays, and must be saved")
	}
}

func TestFetchSaysWhenNothingWasSaved(t *testing.T) {
	r := newTestRun(t, false)
	noName := holidays.Candidate{Date: "2026-07-09", Scope: "state", Kind: "holiday", SourceURL: "https://example.com/lei"}
	r.fetcher.byPlace = map[string][]holidays.Candidate{"PR/Curitiba": {noName}, "SP/São Paulo": {noName}, "SC/Florianópolis": {noName}}
	if code := r.fetch("2026"); code != 0 || !strings.HasSuffix(r.stdout.String(), "Nothing saved.\n") {
		t.Errorf("exit %d, stdout:\n%s", code, r.stdout)
	}
}

func TestFetchKeepsWhatItFetchedBeforeAFailure(t *testing.T) {
	r := newTestRun(t, false)
	r.fetcher.failOn = "SP/São Paulo"
	if code := r.fetch("2026"); code != 1 || !strings.Contains(r.stderr.String(), "the model didn't answer") {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	f := loadHolidays(t, r, 2026)
	if !f.Has("PR", "Curitiba") || f.Has("SP", "São Paulo") {
		t.Errorf("file = %+v, want Curitiba saved and São Paulo missing", f.Locations)
	}
}

func TestFetchDefaultsToTheCurrentYear(t *testing.T) {
	r := newTestRun(t, false)
	if code := r.fetch(); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	if want := "Wrote " + filepath.Join(r.dir, "holidays", "2026.yml"); !strings.Contains(r.stdout.String(), want) {
		t.Errorf("stdout is missing %q:\n%s", want, r.stdout)
	}
}

func TestFetchWithNothingToDoNeverAsksForAKey(t *testing.T) {
	r := newTestRun(t, false)
	r.app.NewFetcher = func(string, io.Writer) (holidays.Fetcher, error) { return nil, errNoAPIKey }
	for _, p := range []string{"PR/Curitiba", "SP/São Paulo", "SC/Florianópolis"} {
		state, name, _ := strings.Cut(p, "/")
		f := loadHolidays(t, r, 2026).WithLocation(holidays.Location{State: state, City: name, Holidays: []holidays.Holiday{}})
		if err := holidays.Save(r.path("holidays"), f); err != nil {
			t.Fatal(err)
		}
	}
	if code := r.fetch("2026"); code != 0 || !strings.Contains(r.stdout.String(), "Every place is already in") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, r.stdout, r.stderr)
	}
}

func TestFetchWithoutAKeyFails(t *testing.T) {
	r := newTestRun(t, false)
	r.app.NewFetcher = func(string, io.Writer) (holidays.Fetcher, error) { return nil, errNoAPIKey }
	if code := r.fetch("2026"); code != 1 || !strings.Contains(r.stderr.String(), "OLLAMA_API_KEY is not set") {
		t.Errorf("exit %d, stderr %q", code, r.stderr)
	}
}

func TestFetchUsageErrors(t *testing.T) {
	tests := map[string][]string{
		`the holidays command needs "fetch": report holidays fetch [YYYY]`: {"holidays"},
		`year "26" is not a 4-digit year like 2026`:                        {"holidays", "fetch", "26"},
		`got 2 years ["2026" "2027"]; want at most one, like 2026`:         {"holidays", "fetch", "2026", "2027"},
	}
	for want, args := range tests {
		r := newTestRun(t, false)
		if code := r.app.Run(t.Context(), args); code != 2 || !strings.HasPrefix(r.stderr.String(), "report: "+want+"\n") {
			t.Errorf("%q: exit %d, stderr %q", args, code, r.stderr)
		}
	}
	r := newTestRun(t, false)
	if code := r.app.Run(t.Context(), []string{"holidays", "fetch", "-h"}); code != 0 || !strings.HasPrefix(r.stdout.String(), "Usage: report holidays fetch") {
		t.Errorf("-h: exit %d, stdout %q", code, r.stdout)
	}
}

func TestNewOllamaFetcherReadsTheKeyAndURLFromDotEnv(t *testing.T) {
	var auth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		auth = req.Header.Get("Authorization")
		// No tool calls, so research ends at once; the same content answers the JSON step.
		fmt.Fprint(w, `{"message":{"role":"assistant","content":"{\"holidays\":[]}"}}`)
	}))
	defer server.Close()
	dotenv := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(dotenv, []byte("OLLAMA_API_KEY=from-dotenv\nREPORT_OLLAMA_URL="+server.URL+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fetcher, err := NewOllamaFetcher(func(string) string { return "" }, dotenv)("m", io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fetcher.Fetch(t.Context(), 2026, "SP", "São Paulo"); err != nil || auth != "Bearer from-dotenv" {
		t.Errorf("Fetch error %v, Authorization %q", err, auth)
	}
}

func TestNewOllamaFetcherNeedsAKey(t *testing.T) {
	_, err := NewOllamaFetcher(func(string) string { return "" }, filepath.Join(t.TempDir(), ".env"))("m", io.Discard)
	if !errors.Is(err, errNoAPIKey) {
		t.Errorf("error = %v, want errNoAPIKey", err)
	}
}

func loadHolidays(t *testing.T, r *testRun, year int) holidays.File {
	t.Helper()
	f, err := holidays.Load(r.path("holidays"), year)
	if err != nil {
		t.Fatal(err)
	}
	return f
}
