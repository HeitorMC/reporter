package holidays

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
)

func TestWriteTraceRoundTrips(t *testing.T) {
	answer, err := Normalize(`[{"data":"08/09/2026","nome":"Nossa Senhora da Luz","esfera":"municipal","tipo":"feriado","fonte":"https://example.com/lei"},
		{"date":"2026-09-07","name":"Independência","scope":"state","kind":"holiday","source_url":"https://example.com/lei"}]`, 2026)
	if err != nil {
		t.Fatal(err)
	}
	answer.Research = Research{Rounds: 3, Searches: []string{"feriados Curitiba"}, PagesRead: []string{"https://example.com/lei"}}
	result := Accept(2026, calendar.National(2026), answer.Entries)
	trace := Trace{State: "PR", City: "Curitiba", Year: 2026, Model: "glm-5.4",
		StartedAt: time.Date(2026, time.December, 6, 17, 30, 0, 0, time.UTC), DurationMS: 59000,
		Answer: answer, Kept: result.KeptCandidates(), Dropped: result.Dropped}

	path, err := WriteTrace(filepath.Join(t.TempDir(), "traces"), trace)
	if err != nil {
		t.Fatal(err)
	}
	if want := "2026-PR-curitiba-20261206T173000Z.json"; filepath.Base(path) != want {
		t.Errorf("file name = %s, want %s", filepath.Base(path), want)
	}
	content, _ := os.ReadFile(path)
	var back Trace
	if err := json.Unmarshal(content, &back); err != nil {
		t.Fatal(err)
	}
	// Indenting the trace re-formats each raw entry; compare them compacted.
	if !reflect.DeepEqual(compactRaw(back), compactRaw(trace)) {
		t.Errorf("read back\n%+v\nwant\n%+v", back, trace)
	}
	wantKept := Candidate{Date: "2026-09-08", Name: "Nossa Senhora da Luz", Scope: "city", Kind: "holiday", SourceURL: "https://example.com/lei"}
	if len(back.Kept) != 1 || back.Kept[0] != wantKept || back.Dropped[0].Reason != ReasonNationalHoliday {
		t.Errorf("kept %+v, dropped %+v", back.Kept, back.Dropped)
	}
}

func TestSlug(t *testing.T) {
	tests := map[string]string{"São Paulo": "são-paulo", "Curitiba": "curitiba", "Rio de Janeiro / RJ": "rio-de-janeiro-rj"}
	for in, want := range tests {
		if got := slug(in); got != want {
			t.Errorf("slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func compactRaw(t Trace) Trace {
	compact := func(e Entry) Entry {
		e.Raw = slices.Clone(e.Raw)
		e.Raw.Compact()
		return e
	}
	t.Answer.Entries = slices.Clone(t.Answer.Entries)
	for i, e := range t.Answer.Entries {
		t.Answer.Entries[i] = compact(e)
	}
	t.Dropped = slices.Clone(t.Dropped)
	for i, d := range t.Dropped {
		t.Dropped[i].Entry = compact(d.Entry)
	}
	return t
}
