package holidays

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/config"
)

// placeFetcher answers with canned candidates per "STATE/City" and fails on
// failOn.
type placeFetcher struct {
	byPlace map[string][]Candidate
	failOn  string
	asked   []string
}

func (f *placeFetcher) Fetch(_ context.Context, _ int, state, city string) (Answer, error) {
	key := state + "/" + city
	f.asked = append(f.asked, key)
	if key == f.failOn {
		return Answer{}, errors.New("the model didn't answer")
	}
	var a Answer
	for _, c := range f.byPlace[key] {
		a.Entries = append(a.Entries, Entry{Normalized: c})
	}
	return a, nil
}

func newUpdater(t *testing.T, f Fetcher) (Updater, *strings.Builder) {
	out := &strings.Builder{}
	now := func() time.Time { return time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC) }
	return Updater{Fetcher: f, Dir: t.TempDir(), Out: out, Now: now, Model: "m"}, out
}

var natal = Candidate{Date: "2026-01-06", Name: "Santos Reis", Scope: "city", Kind: "holiday", SourceURL: "https://example.org/lei"}

func TestUpdaterSavesEachPlace(t *testing.T) {
	f := &placeFetcher{byPlace: map[string][]Candidate{"RN/Natal": {natal}}}
	u, out := newUpdater(t, f)
	saved, err := u.Run(t.Context(), File{Year: 2026}, []Place{{"RN", "Natal"}, {"BA", "Salvador"}})
	if err != nil || saved != 2 {
		t.Fatalf("saved %d, err %v", saved, err)
	}
	file, err := Load(u.Dir, 2026)
	if err != nil {
		t.Fatal(err)
	}
	if got := file.For("RN", "Natal"); len(got) != 1 || got[0].Name != "Santos Reis" || !file.Has("BA", "Salvador") {
		t.Errorf("file = %+v", file)
	}
	if !strings.Contains(out.String(), "RN/Natal:\n  2026-01-06 Santos Reis") || !strings.Contains(out.String(), "BA/Salvador:\n  no state or city holidays found") {
		t.Errorf("out:\n%s", out)
	}
}

func TestUpdaterKeepsPlacesSavedBeforeAFailure(t *testing.T) {
	f := &placeFetcher{byPlace: map[string][]Candidate{"RN/Natal": {natal}}, failOn: "BA/Salvador"}
	u, _ := newUpdater(t, f)
	saved, err := u.Run(t.Context(), File{Year: 2026}, []Place{{"RN", "Natal"}, {"BA", "Salvador"}})
	if err == nil || saved != 1 {
		t.Fatalf("saved %d, err %v", saved, err)
	}
	if file, err := Load(u.Dir, 2026); err != nil || !file.Has("RN", "Natal") {
		t.Errorf("file %+v, err %v", file, err)
	}
}

func TestUpdaterSkipsAPlaceWhoseEntriesWereAllDropped(t *testing.T) {
	bad := Candidate{Date: "2026-13-01", Name: "x", Scope: "city", Kind: "holiday", SourceURL: "https://example.org"}
	u, out := newUpdater(t, &placeFetcher{byPlace: map[string][]Candidate{"RN/Natal": {bad}}})
	saved, err := u.Run(t.Context(), File{Year: 2026}, []Place{{"RN", "Natal"}})
	if err != nil || saved != 0 || !strings.Contains(out.String(), "isn't saved; the next fetch tries it again") {
		t.Errorf("saved %d, err %v, out:\n%s", saved, err, out)
	}
}

func TestPlacesToFetchListsEachPlaceOnce(t *testing.T) {
	workers := []config.Worker{{State: "RN", City: "Natal"}, {State: "BA", City: "Salvador"}, {State: "RN", City: "Natal"}}
	file := File{Year: 2026, Locations: []Location{{State: "BA", City: "Salvador"}}}
	if got := PlacesToFetch(workers, file, false); !slices.Equal(got, []Place{{"RN", "Natal"}}) {
		t.Errorf("without force = %v", got)
	}
	if got := PlacesToFetch(workers, file, true); !slices.Equal(got, []Place{{"RN", "Natal"}, {"BA", "Salvador"}}) {
		t.Errorf("with force = %v", got)
	}
}

func TestLoadOrNewStartsAnEmptyYear(t *testing.T) {
	f, err := LoadOrNew(t.TempDir(), 2027)
	if err != nil || f.Year != 2027 || len(f.Locations) != 0 {
		t.Errorf("file %+v, err %v", f, err)
	}
}
