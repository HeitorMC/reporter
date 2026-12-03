// Command report builds the monthly hours worked report. See README.md.
package main

import (
	"errors"
	"os"
	"time"

	"golang.org/x/term"

	"reporter/internal/cli"
	"reporter/internal/config"
	"reporter/internal/report"
)

func main() {
	app := cli.App{
		Stdout:      os.Stdout,
		Stderr:      os.Stderr,
		Now:         time.Now,
		Prompter:    cli.NewLinePrompter(os.Stdin, os.Stdout),
		Interactive: term.IsTerminal(int(os.Stdin.Fd())),
		Edit:        cli.NewEditor(os.Getenv("EDITOR")),
		WritePDF:    writePDFNotBuilt,
	}
	os.Exit(app.Run(os.Args[1:]))
}

func writePDFNotBuilt(string, report.Report, config.Config) error {
	return errors.New("writing the PDF isn't built yet; use --dry-run to preview the report")
}
