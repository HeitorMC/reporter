package cli

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"

	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/holidays"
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
	file, err := holidays.LoadOrNew(o.holidaysDir, year)
	if err != nil {
		return err
	}
	todo := holidays.PlacesToFetch(cfg.Workers, file, o.force)
	if len(todo) == 0 {
		fmt.Fprintf(a.Stdout, "Every place is already in %s. Use --force to fetch them again.\n", holidays.Path(o.holidaysDir, year))
		return nil
	}
	fetcher, err := a.NewFetcher(o.model, a.Stdout)
	if err != nil {
		return err
	}
	return a.runUpdater(ctx, fetcher, file, todo, o)
}

func (a App) runUpdater(ctx context.Context, fetcher holidays.Fetcher, file holidays.File, todo []holidays.Place, o fetchOptions) error {
	u := holidays.Updater{Fetcher: fetcher, Dir: o.holidaysDir, Out: a.Stdout, Now: a.Now, Model: o.model, TraceDir: o.traceDir}
	saved, err := u.Run(ctx, file, todo)
	if err != nil {
		return err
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
