package cli

import (
	"fmt"
	"text/tabwriter"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
)

const workerUsage = `Usage: report worker add NAME --state UF --city CITY [--start DATE] [--end DATE] [flags]
       report worker leave NAME DATE [flags]
       report worker list [flags]

Adds a worker to config.yml, marks the last day of someone who left the
team (they stay in the months they worked), or lists the team. Dates are
YYYY-MM-DD.

Flags:
  --config PATH     config file (default config.yml)
  --time-off PATH   time off file (default time_off.yml)
  -y                write without asking
`

func (a App) runWorker(args []string) error {
	if len(args) == 0 {
		return usageError{fmt.Errorf("worker needs add, leave or list")}
	}
	switch args[0] {
	case "add":
		return a.runWorkerAdd(args[1:])
	case "leave":
		return a.runWorkerLeave(args[1:])
	case "list":
		return a.runWorkerList(args[1:])
	case "-h", "--help", "help":
		fmt.Fprint(a.Stdout, workerUsage)
		return nil
	}
	return usageError{fmt.Errorf("worker %q is not add, leave or list", args[0])}
}

func (a App) runWorkerAdd(args []string) error {
	var o dataOptions
	var w config.Worker
	var start, end string
	fs := newCommandFlags("worker add")
	addDataFlags(fs, &o)
	fs.StringVar(&w.State, "state", "", "")
	fs.StringVar(&w.City, "city", "", "")
	fs.StringVar(&start, "start", "", "")
	fs.StringVar(&end, "end", "", "")
	names, err := a.parseCommand(fs, args, workerUsage, 1, "a worker name")
	if err != nil || names == nil {
		return err
	}
	w.Name = names[0]
	if w.Start, w.End, err = optionalDates(start, end); err != nil {
		return usageError{err}
	}
	return a.propose(o.yes)(o.files().AddWorkers(w))
}

func (a App) runWorkerLeave(args []string) error {
	var o dataOptions
	fs := newCommandFlags("worker leave")
	addDataFlags(fs, &o)
	values, err := a.parseCommand(fs, args, workerUsage, 2, "a worker name and the last day, like 2027-03-31")
	if err != nil || values == nil {
		return err
	}
	end, err := calendar.ParseDate(values[1])
	if err != nil {
		return usageError{err}
	}
	return a.propose(o.yes)(o.files().LeaveTeam(values[0], end))
}

func (a App) runWorkerList(args []string) error {
	var o dataOptions
	fs := newCommandFlags("worker list")
	addDataFlags(fs, &o)
	if values, err := a.parseCommand(fs, args, workerUsage, 0, "nothing"); err != nil || values == nil {
		return err
	}
	cfg, err := config.LoadConfig(o.configPath)
	if err != nil {
		return err
	}
	tw := tabwriter.NewWriter(a.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "Name\tCity\tState\tStart\tEnd")
	for _, w := range config.SortedByName(cfg.Workers) {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", w.Name, w.City, w.State, optionalDate(w.Start), optionalDate(w.End))
	}
	return tw.Flush()
}

func optionalDates(start, end string) (time.Time, time.Time, error) {
	var s, e time.Time
	var err error
	if start != "" {
		if s, err = calendar.ParseDate(start); err != nil {
			return s, e, fmt.Errorf("--start: %w", err)
		}
	}
	if end != "" {
		if e, err = calendar.ParseDate(end); err != nil {
			return s, e, fmt.Errorf("--end: %w", err)
		}
	}
	return s, e, nil
}

func optionalDate(day time.Time) string {
	if day.IsZero() {
		return "-"
	}
	return day.Format(time.DateOnly)
}
