package cli

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strconv"
	"time"

	"reporter/internal/calendar"
	"reporter/internal/config"
	"reporter/internal/holidays"
)

// DefaultModel is the Ollama Cloud model the fetch uses unless --model says
// otherwise (202612061440-use-glm-5-4-as-the-default-holiday-model).
const DefaultModel = "glm-5.4"

const holidaysUsage = `Usage: report holidays fetch [YYYY] [flags]

Asks an AI model (Ollama Cloud) for the state and city holidays of every
place in config.yml, for a year (the current one by default), and writes
holidays/<year>.yml. Places already in the file are skipped.

Needs OLLAMA_API_KEY, from the environment or a .env file (never commit it).

Flags:
  --force              fetch every place again
  --model NAME         Ollama model (default ` + DefaultModel + `)
  --config PATH        config file (default config.yml)
  --holidays-dir DIR   folder for <year>.yml (default holidays)
  --trace DIR          also write what the model did and answered, one JSON
                       file per place, for comparing models later
`

type fetchOptions struct {
	year        int
	force       bool
	model       string
	configPath  string
	holidaysDir string
	// traceDir is where --trace writes one JSON file per place; empty means
	// no traces.
	traceDir string
}

// place is one state and city that workers live in.
type place struct {
	State string
	City  string
}

func (a App) runHolidays(ctx context.Context, args []string) error {
	opts, err := parseFetchArgs(args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(a.Stdout, holidaysUsage)
		return nil
	}
	if err != nil {
		return usageError{err}
	}
	return a.fetchHolidays(ctx, opts)
}

func parseFetchArgs(args []string) (fetchOptions, error) {
	if len(args) == 0 || args[0] != "fetch" {
		return fetchOptions{}, errors.New(`the holidays command needs "fetch": report holidays fetch [YYYY]`)
	}
	var o fetchOptions
	fs := flag.NewFlagSet("report holidays fetch", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.BoolVar(&o.force, "force", false, "")
	fs.StringVar(&o.model, "model", DefaultModel, "")
	fs.StringVar(&o.configPath, "config", "config.yml", "")
	fs.StringVar(&o.holidaysDir, "holidays-dir", "holidays", "")
	fs.StringVar(&o.traceDir, "trace", "", "")
	positional, err := parseInterleaved(fs, args[1:])
	if err != nil || len(positional) == 0 {
		return o, err
	}
	if len(positional) > 1 {
		return o, fmt.Errorf("got %d years %q; want at most one, like 2026", len(positional), positional)
	}
	o.year, err = parseYear(positional[0])
	return o, err
}

func parseYear(s string) (int, error) {
	year, err := strconv.Atoi(s)
	if err != nil || year < 2000 || year > 2100 {
		return 0, fmt.Errorf("year %q is not a 4-digit year like 2026", s)
	}
	return year, nil
}

func (a App) fetchHolidays(ctx context.Context, o fetchOptions) error {
	cfg, err := config.LoadConfig(o.configPath)
	if err != nil {
		return err
	}
	year := cmp.Or(o.year, a.Now().In(cfg.Location).Year())
	file, err := loadForUpdate(o.holidaysDir, year)
	if err != nil {
		return err
	}
	todo := placesToFetch(cfg.Workers, file, o.force)
	if len(todo) == 0 {
		fmt.Fprintf(a.Stdout, "Every place is already in %s. Use --force to fetch them again.\n", holidays.Path(o.holidaysDir, year))
		return nil
	}
	fetcher, err := a.NewFetcher(o.model, a.Stdout)
	if err != nil {
		return err
	}
	return a.fetchPlaces(ctx, fetcher, file, todo, o)
}

// fetchPlaces saves after every place, so a failure or Ctrl-C keeps the
// places already fetched. A place whose entries were all dropped isn't saved:
// saving it would record "no holidays" and the next fetch would skip it.
func (a App) fetchPlaces(ctx context.Context, fetcher holidays.Fetcher, file holidays.File, todo []place, o fetchOptions) error {
	saved := 0
	for _, p := range todo {
		result, err := a.fetchPlace(ctx, fetcher, file.Year, p, o)
		if err != nil {
			return err
		}
		if len(result.Kept) == 0 && len(result.Dropped) > 0 {
			fmt.Fprintf(a.Stdout, "  nothing usable came back, so %s/%s isn't saved; the next fetch tries it again\n", p.State, p.City)
			continue
		}
		file = file.WithLocation(holidays.Location{State: p.State, City: p.City, Holidays: result.Kept})
		if err := holidays.Save(o.holidaysDir, file); err != nil {
			return err
		}
		saved++
	}
	a.printSaved(saved, holidays.Path(o.holidaysDir, file.Year))
	return nil
}

func (a App) printSaved(saved int, path string) {
	if saved == 0 {
		fmt.Fprintln(a.Stdout, "Nothing saved.")
		return
	}
	fmt.Fprintf(a.Stdout, "Wrote %s. Check every entry against its source before building a report.\n", path)
}

func (a App) fetchPlace(ctx context.Context, fetcher holidays.Fetcher, year int, p place, o fetchOptions) (holidays.Result, error) {
	fmt.Fprintf(a.Stdout, "%s/%s:\n", p.State, p.City)
	started := a.Now()
	answer, err := fetcher.Fetch(ctx, year, p.State, p.City)
	if err != nil {
		return holidays.Result{}, err
	}
	result := holidays.Accept(year, calendar.National(year), answer.Entries)
	a.printFetched(result)
	if o.traceDir == "" {
		return result, nil
	}
	trace := holidays.Trace{State: p.State, City: p.City, Year: year, Model: o.model, StartedAt: started,
		DurationMS: a.Now().Sub(started).Milliseconds(), Answer: answer, Kept: result.KeptCandidates(), Dropped: result.Dropped}
	path, err := holidays.WriteTrace(o.traceDir, trace)
	if err == nil {
		fmt.Fprintf(a.Stdout, "  trace: %s\n", path)
	}
	return result, err
}

func (a App) printFetched(result holidays.Result) {
	if len(result.Kept) == 0 {
		fmt.Fprintln(a.Stdout, "  no state or city holidays found")
	}
	for _, h := range result.Kept {
		fmt.Fprintf(a.Stdout, "  %s %s (%s %s) %s\n", h.Date.Format(time.DateOnly), h.Name, h.Scope, h.Kind, h.Source)
	}
	for _, d := range result.Dropped {
		fmt.Fprintf(a.Stdout, "  %s\n", d.Note())
	}
}

// loadForUpdate starts a new file when the year has none yet.
func loadForUpdate(dir string, year int) (holidays.File, error) {
	f, err := holidays.Load(dir, year)
	if errors.Is(err, fs.ErrNotExist) {
		return holidays.File{Year: year}, nil
	}
	return f, err
}

// placesToFetch lists each state and city workers live in once, in config
// order, leaving out those the file already has unless force is set.
func placesToFetch(workers []config.Worker, file holidays.File, force bool) []place {
	var todo []place
	for _, w := range workers {
		p := place{State: w.State, City: w.City}
		if !slices.Contains(todo, p) && (force || !file.Has(p.State, p.City)) {
			todo = append(todo, p)
		}
	}
	return todo
}
