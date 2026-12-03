// Package cli runs the report command. Every outside effect (clock, terminal,
// editor, PDF writer) comes in through App, so tests drive the whole flow with
// fakes.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"reporter/internal/config"
	"reporter/internal/report"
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
}

// Run runs the command with args (without the program name) and returns the
// exit code: 0 when done, 1 when something failed, 2 for a usage mistake.
func (a App) Run(args []string) int {
	opts, err := parseArgs(args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(a.Stdout, usage)
		return 0
	}
	if err != nil {
		fmt.Fprintf(a.Stderr, "report: %v\nRun report -h for help.\n", err)
		return 2
	}
	if err := a.runReport(opts); err != nil {
		fmt.Fprintf(a.Stderr, "report: %v\n", err)
		return 1
	}
	return 0
}
