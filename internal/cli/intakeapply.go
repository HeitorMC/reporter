package cli

import (
	"errors"
	"fmt"
	"slices"

	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/intake"
	"github.com/HeitorMC/reporter/internal/store"
)

// applyIntake proposes the new workers, then the time off, one file at a
// time, so time off for a worker added in the same text is checked against
// the saved team.
func (a App) applyIntake(o intakeOptions, r intake.Result) error {
	if len(r.Workers) == 0 && len(r.TimeOff) == 0 {
		return errors.New("found no workers and no time off in that text")
	}
	if r.ReadBy != "grammar" {
		fmt.Fprintf(a.Stdout, "Read by %s. Check every line before saying yes.\n\n", r.ReadBy)
	}
	files := o.data.files()
	if len(r.Workers) > 0 {
		saved, err := a.offer(o, func() (store.Change, error) { return files.AddWorkers(r.Workers...) })
		if err != nil || (!saved && needsNewWorkers(r)) {
			return a.timeOffWaits(o, r, err)
		}
	}
	if len(r.TimeOff) == 0 {
		return nil
	}
	_, err := a.offer(o, func() (store.Change, error) { return files.AddTimeOff(r.TimeOff...) })
	return err
}

// timeOffWaits explains why time off for workers that weren't saved isn't
// proposed: --dry-run saves nothing, and a "no" to the workers stops there.
func (a App) timeOffWaits(o intakeOptions, r intake.Result, err error) error {
	if err == nil && o.dryRun {
		fmt.Fprintln(a.Stdout, "The time off for the new workers is checked once they're saved.")
	}
	return err
}

// offer shows a change for --dry-run, or confirms and applies it, and says
// whether it was written.
func (a App) offer(o intakeOptions, propose func() (store.Change, error)) (bool, error) {
	c, err := propose()
	if err != nil {
		return false, err
	}
	if o.dryRun {
		a.showChange(c)
		return false, nil
	}
	return a.confirmAndApplied(c, o.data.yes)
}

// needsNewWorkers reports whether some time off is for a worker the same text
// adds.
func needsNewWorkers(r intake.Result) bool {
	return slices.ContainsFunc(r.TimeOff, func(e config.TimeOffEntry) bool {
		return slices.ContainsFunc(r.Workers, func(w config.Worker) bool { return w.Name == e.Worker })
	})
}
