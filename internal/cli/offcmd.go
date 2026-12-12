package cli

import (
	"fmt"
	"strconv"
	"text/tabwriter"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
)

const offUsage = `Usage: report off add NAME FROM [TO] [--label LABEL] [flags]
       report off list [flags]
       report off remove N [flags]

Adds a day or a range of days off for a worker to time_off.yml, lists the
entries with their numbers, or removes entry N. Dates are YYYY-MM-DD.
Weekends and holidays inside a range don't count.

Flags:
  --label LABEL     shown in the report, default PTO
  --config PATH     config file (default config.yml)
  --time-off PATH   time off file (default time_off.yml)
  -y                write without asking
`

func (a App) runOff(args []string) error {
	if len(args) == 0 {
		return usageError{fmt.Errorf("off needs add, list or remove")}
	}
	switch args[0] {
	case "add":
		return a.runOffAdd(args[1:])
	case "list":
		return a.runOffList(args[1:])
	case "remove":
		return a.runOffRemove(args[1:])
	case "-h", "--help", "help":
		fmt.Fprint(a.Stdout, offUsage)
		return nil
	}
	return usageError{fmt.Errorf("off %q is not add, list or remove", args[0])}
}

func (a App) runOffAdd(args []string) error {
	var o dataOptions
	var label string
	fs := newCommandFlags("off add")
	addDataFlags(fs, &o)
	fs.StringVar(&label, "label", config.DefaultTimeOffLabel, "")
	values, err := a.parseCommandRange(fs, args, offUsage, 2, 3, "a worker name and a date, or a first and last date")
	if err != nil || values == nil {
		return err
	}
	from, to, err := dateRange(values[1:])
	if err != nil {
		return usageError{err}
	}
	e := config.TimeOffEntry{Worker: values[0], From: from, To: to, Label: label}
	return a.propose(o.yes)(o.files().AddTimeOff(e))
}

func dateRange(values []string) (time.Time, time.Time, error) {
	from, err := calendar.ParseDate(values[0])
	if err != nil {
		return from, from, err
	}
	to, err := calendar.ParseDate(values[len(values)-1])
	return from, to, err
}

func (a App) runOffList(args []string) error {
	var o dataOptions
	fs := newCommandFlags("off list")
	addDataFlags(fs, &o)
	if values, err := a.parseCommand(fs, args, offUsage, 0, "nothing"); err != nil || values == nil {
		return err
	}
	timeOff, err := loadTimeOffFor(o)
	if err != nil {
		return err
	}
	tw := tabwriter.NewWriter(a.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "#\tName\tLabel\tDays")
	for i, e := range timeOff.Entries {
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\n", i+1, e.Worker, e.Label, daysText(e))
	}
	return tw.Flush()
}

func (a App) runOffRemove(args []string) error {
	var o dataOptions
	fs := newCommandFlags("off remove")
	addDataFlags(fs, &o)
	values, err := a.parseCommand(fs, args, offUsage, 1, "the entry number from report off list")
	if err != nil || values == nil {
		return err
	}
	n, err := strconv.Atoi(values[0])
	if err != nil {
		return usageError{fmt.Errorf("entry %q is not a number; see report off list", values[0])}
	}
	return a.propose(o.yes)(o.files().RemoveTimeOff(n))
}

func loadTimeOffFor(o dataOptions) (config.TimeOff, error) {
	cfg, err := config.LoadConfig(o.configPath)
	if err != nil {
		return config.TimeOff{}, err
	}
	return config.LoadTimeOff(o.timeOffPath, cfg.Workers)
}

func daysText(e config.TimeOffEntry) string {
	if e.From.Equal(e.To) {
		return e.From.Format(time.DateOnly)
	}
	return e.From.Format(time.DateOnly) + " to " + e.To.Format(time.DateOnly)
}
