package cli

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/holidays"
	"github.com/HeitorMC/reporter/internal/month"
	"github.com/HeitorMC/reporter/internal/preview"
	"github.com/HeitorMC/reporter/internal/report"
	"github.com/HeitorMC/reporter/internal/store"
)

var errNeedsTerminal = errors.New("can't ask before writing the PDF because stdin is not a terminal; use -y to write it, or --dry-run to only preview")

// monthRun is everything that stays fixed while the author previews a month.
// Only time_off.yml is read again, after each edit.
type monthRun struct {
	opts     options
	cfg      config.Config
	month    time.Time
	local    holidays.File
	warnings []string
}

type nextStep int

const (
	stepWrite nextStep = iota
	stepQuit
	stepEdit
)

func (a App) runReport(o options) error {
	cfg, err := config.LoadConfig(o.configPath)
	if err != nil {
		return err
	}
	if len(cfg.Workers) == 0 {
		return fmt.Errorf(`%s has no workers yet; add one with report worker add "<name>" --state <UF> --city <city>`, o.configPath)
	}
	monthStart := o.monthOr(a.Now().In(cfg.Location))
	local, warnings, err := month.Holidays(o.holidaysDir, monthStart.Year())
	if err != nil {
		return err
	}
	return a.previewUntilDone(monthRun{opts: o, cfg: cfg, month: monthStart, local: local, warnings: warnings})
}

func (a App) previewUntilDone(run monthRun) error {
	for {
		r, err := a.buildReport(run)
		if err != nil {
			return err
		}
		if err := preview.Render(a.Stdout, r, run.cfg.Title, run.warnings); err != nil {
			return err
		}
		step, err := a.chooseNextStep(run)
		if err != nil || step == stepQuit {
			return err
		}
		if step == stepWrite {
			return a.write(run, r)
		}
		if err := a.Edit(run.opts.timeOffPath); err != nil {
			return err
		}
	}
}

// buildReport asks for missing ponto facultativo answers when a person is
// there to answer and the run may write files. Otherwise report.Build refuses
// and its error lists the dates to add.
func (a App) buildReport(run monthRun) (report.Report, error) {
	in, err := run.input()
	if err != nil {
		return report.Report{}, err
	}
	missing := report.Unanswered(in)
	if len(missing) > 0 && a.Interactive && !run.opts.yes && !run.opts.dryRun {
		files := store.Files{Config: run.opts.configPath, TimeOff: run.opts.timeOffPath, HolidaysDir: run.opts.holidaysDir}
		if err := a.askPontos(files, missing); err != nil {
			return report.Report{}, err
		}
		if in, err = run.input(); err != nil {
			return report.Report{}, err
		}
	}
	return report.Build(in)
}

func (a App) chooseNextStep(run monthRun) (nextStep, error) {
	switch {
	case run.opts.dryRun:
		return stepQuit, nil
	case run.opts.yes:
		return stepWrite, nil
	case !a.Interactive:
		return stepQuit, errNeedsTerminal
	}
	return a.askWrite(run.pdfName())
}

func (a App) askWrite(name string) (nextStep, error) {
	for {
		answer, err := a.Prompter.Ask(fmt.Sprintf("Generate %s? [Y/n/e] ", name))
		if err != nil {
			return stepQuit, err
		}
		switch strings.ToLower(strings.TrimSpace(answer)) {
		case "", "y", "yes":
			return stepWrite, nil
		case "n", "no":
			fmt.Fprintln(a.Stdout, "Nothing written.")
			return stepQuit, nil
		case "e", "edit":
			return stepEdit, nil
		}
		fmt.Fprintln(a.Stdout, "Answer y to write the PDF, n to quit, or e to edit the time off file.")
	}
}

func (a App) write(run monthRun, r report.Report) error {
	path := filepath.Join(run.opts.outDir, run.pdfName())
	if err := a.WritePDF(path, r, run.cfg); err != nil {
		return err
	}
	fmt.Fprintf(a.Stdout, "Wrote %s.\n", path)
	if run.opts.open {
		return a.Open(path)
	}
	return nil
}

func (run monthRun) input() (report.Input, error) {
	return month.Input(run.cfg, run.opts.timeOffPath, run.local, run.month)
}

func (run monthRun) pdfName() string {
	return month.PDFName(run.month, run.cfg)
}
