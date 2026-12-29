// Package cli runs the report command. Every outside effect (clock, terminal,
// editor, PDF writer, holiday fetcher) comes in through App, so tests drive the
// whole flow with fakes.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/holidays"
	"github.com/HeitorMC/reporter/internal/intake"
	"github.com/HeitorMC/reporter/internal/report"
	"github.com/HeitorMC/reporter/internal/store"
	"github.com/HeitorMC/reporter/internal/tui"
)

// App is the report command with its dependencies. Every field must be set.
type App struct {
	Stdout io.Writer
	Stderr io.Writer
	Now    func() time.Time
	// Prompter asks questions; it's only used when Interactive is true.
	Prompter Prompter
	// Interactive is true when a person can answer prompts, that is when stdin
	// is a terminal.
	Interactive bool
	// Edit opens a file in the author's editor and waits for it to close.
	Edit func(path string) error
	// WritePDF writes the report to path.
	WritePDF func(path string, r report.Report, cfg config.Config) error
	// Open shows a written PDF to the author, for --open.
	Open func(path string) error
	// NewFetcher makes the holiday fetcher for a model. It fails when there's
	// no API key, before any request is made.
	NewFetcher func(model string, progress io.Writer) (holidays.Fetcher, error)
	// NewReader makes the model reader for text the grammar can't read. It
	// fails when there's no API key, before any request is made.
	NewReader func(model string) (intake.Reader, error)
	// TUI runs the full-screen interface until the person quits.
	TUI func(deps tui.Deps) error
	// MCP serves the client folder dir to an agent on stdin and stdout until
	// the agent disconnects.
	MCP func(ctx context.Context, dir string) error
}

// usageError is a mistake on the command line, which exits with code 2.
type usageError struct{ error }

// Run runs the command with args (without the program name) and returns the
// exit code: 0 when done, 1 when something failed, 2 for a usage mistake.
func (a App) Run(ctx context.Context, args []string) int {
	err := a.dispatch(ctx, args)
	if _, isUsage := errors.AsType[usageError](err); isUsage {
		fmt.Fprintf(a.Stderr, "report: %v\nRun report -h for help.\n", err)
		return 2
	}
	if err != nil {
		fmt.Fprintf(a.Stderr, "report: %v\n", err)
		return 1
	}
	return 0
}

func (a App) dispatch(ctx context.Context, args []string) error {
	if len(args) == 0 && a.Interactive {
		return a.runTUI(ctx)
	}
	if len(args) > 0 {
		if run, ok := a.subcommands(ctx)[args[0]]; ok {
			return run(args[1:])
		}
	}
	opts, err := parseArgs(args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(a.Stdout, usage)
		return nil
	}
	if err != nil {
		return usageError{err}
	}
	return a.runReport(opts)
}

func (a App) subcommands(ctx context.Context) map[string]func([]string) error {
	return map[string]func([]string) error{
		"holidays": func(args []string) error { return a.runHolidays(ctx, args) },
		"init":     a.runInit,
		"worker":   a.runWorker,
		"off":      a.runOff,
		"intake":   func(args []string) error { return a.runIntake(ctx, args) },
		"mcp":      func(args []string) error { return a.runMCP(ctx, args) },
	}
}

// runTUI opens the full-screen interface on the client folder in the current
// directory (202612111916-open-a-tui-when-report-runs-alone-in-a-terminal).
func (a App) runTUI(ctx context.Context) error {
	files := store.InDir(".")
	location := time.Local
	if cfg, err := config.LoadConfig(files.Config); err == nil {
		location = cfg.Location
	}
	now := a.Now().In(location)
	return a.TUI(tui.Deps{
		Context: ctx, Files: files, Today: calendar.Date(now.Year(), now.Month(), now.Day()),
		NewReader: a.NewReader, NewFetcher: a.NewFetcher, Model: DefaultModel,
		WritePDF: a.WritePDF, Open: a.Open, Now: a.Now,
	})
}
