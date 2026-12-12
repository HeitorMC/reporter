package holidays

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
)

// Place is one state and city that workers live in.
type Place struct {
	State string
	City  string
}

// Updater fetches places one by one into a year's file and saves after
// every place, so a failure or Ctrl-C keeps the places already fetched.
type Updater struct {
	Fetcher Fetcher
	Dir     string
	// Out gets a line per place and per holiday, kept or dropped.
	Out   io.Writer
	Now   func() time.Time
	Model string
	// TraceDir is where a JSON trace per place goes; empty means no traces.
	TraceDir string
}

// Run fetches places into file and returns how many it saved. A place whose
// entries were all dropped isn't saved: saving it would record "no holidays"
// and the next fetch would skip it.
func (u Updater) Run(ctx context.Context, file File, places []Place) (int, error) {
	saved := 0
	for _, p := range places {
		result, err := u.fetchPlace(ctx, file.Year, p)
		if err != nil {
			return saved, err
		}
		if len(result.Kept) == 0 && len(result.Dropped) > 0 {
			fmt.Fprintf(u.Out, "  nothing usable came back, so %s/%s isn't saved; the next fetch tries it again\n", p.State, p.City)
			continue
		}
		file = file.WithLocation(Location{State: p.State, City: p.City, Holidays: result.Kept})
		if err := Save(u.Dir, file); err != nil {
			return saved, err
		}
		saved++
	}
	return saved, nil
}

func (u Updater) fetchPlace(ctx context.Context, year int, p Place) (Result, error) {
	fmt.Fprintf(u.Out, "%s/%s:\n", p.State, p.City)
	started := u.Now()
	answer, err := u.Fetcher.Fetch(ctx, year, p.State, p.City)
	if err != nil {
		return Result{}, err
	}
	result := Accept(year, calendar.National(year), answer.Entries)
	u.printFetched(result)
	if u.TraceDir == "" {
		return result, nil
	}
	trace := Trace{State: p.State, City: p.City, Year: year, Model: u.Model, StartedAt: started,
		DurationMS: u.Now().Sub(started).Milliseconds(), Answer: answer, Kept: result.KeptCandidates(), Dropped: result.Dropped}
	path, err := WriteTrace(u.TraceDir, trace)
	if err == nil {
		fmt.Fprintf(u.Out, "  trace: %s\n", path)
	}
	return result, err
}

func (u Updater) printFetched(result Result) {
	if len(result.Kept) == 0 {
		fmt.Fprintln(u.Out, "  no state or city holidays found")
	}
	for _, h := range result.Kept {
		fmt.Fprintf(u.Out, "  %s %s (%s %s) %s\n", h.Date.Format(time.DateOnly), h.Name, h.Scope, h.Kind, h.Source)
	}
	for _, d := range result.Dropped {
		fmt.Fprintf(u.Out, "  %s\n", d.Note())
	}
}

// LoadOrNew loads a year's file, or starts an empty one when the year has
// none yet.
func LoadOrNew(dir string, year int) (File, error) {
	f, err := Load(dir, year)
	if errors.Is(err, fs.ErrNotExist) {
		return File{Year: year}, nil
	}
	return f, err
}

// PlacesToFetch lists each state and city workers live in once, in config
// order, leaving out those the file already has unless force is set.
func PlacesToFetch(workers []config.Worker, file File, force bool) []Place {
	var todo []Place
	for _, w := range workers {
		p := Place{State: w.State, City: w.City}
		if !slices.Contains(todo, p) && (force || !file.Has(p.State, p.City)) {
			todo = append(todo, p)
		}
	}
	return todo
}
