package cli

import (
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
)

const usage = `Usage: report                    (in a terminal: the full-screen interface)
       report [YYYY-MM] [flags]
       report init [DIR] --title TEXT --file-name NAME
       report worker add|leave|list
       report off add|list|remove
       report intake TEXT
       report holidays fetch [YYYY] [flags]
       report mcp [--dir DIR]           (for AI agents)

Builds the hours worked report for a month (the current month by default),
shows it, and asks before writing the PDF. The other commands set up a
client, change the team and the time off, and fetch state and city
holidays; add -h to any of them for its help.

Flags:
  --dry-run            show the report and write nothing
  -y                   write the PDF without asking
  --open               open the PDF after writing it
  --config PATH        config file (default config.yml)
  --time-off PATH      time off file (default time_off.yml)
  --holidays-dir DIR   folder with <year>.yml holidays files (default holidays)
  --out DIR            folder to write the PDF in (default .)
`

// options is the command line after validation. A zero month means the
// current month.
type options struct {
	month       time.Time
	dryRun      bool
	yes         bool
	open        bool
	configPath  string
	timeOffPath string
	holidaysDir string
	outDir      string
}

func parseArgs(args []string) (options, error) {
	var o options
	fs := newFlagSet(&o)
	positional, err := parseInterleaved(fs, args)
	if err != nil {
		return options{}, err
	}
	if len(positional) > 1 {
		return options{}, fmt.Errorf("got %d months %q; want at most one, like 2026-09", len(positional), positional)
	}
	if len(positional) == 1 {
		o.month, err = parseMonth(positional[0])
	}
	return o, err
}

func newFlagSet(o *options) *flag.FlagSet {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.BoolVar(&o.dryRun, "dry-run", false, "")
	fs.BoolVar(&o.yes, "y", false, "")
	fs.BoolVar(&o.open, "open", false, "")
	fs.StringVar(&o.configPath, "config", "config.yml", "")
	fs.StringVar(&o.timeOffPath, "time-off", "time_off.yml", "")
	fs.StringVar(&o.holidaysDir, "holidays-dir", "holidays", "")
	fs.StringVar(&o.outDir, "out", ".", "")
	return fs
}

// parseInterleaved lets flags come before or after the month: the flag
// package alone stops at the first argument that isn't a flag.
func parseInterleaved(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		if fs.NArg() == 0 {
			return positional, nil
		}
		positional = append(positional, fs.Arg(0))
		args = fs.Args()[1:]
	}
}

func parseMonth(s string) (time.Time, error) {
	m, err := time.Parse("2006-01", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("month %q is not YYYY-MM, like 2026-09", s)
	}
	return calendar.Date(m.Year(), m.Month(), 1), nil
}

// monthOr returns the month from the command line, or the month that now
// falls in.
func (o options) monthOr(now time.Time) time.Time {
	if !o.month.IsZero() {
		return o.month
	}
	return calendar.Date(now.Year(), now.Month(), 1)
}
