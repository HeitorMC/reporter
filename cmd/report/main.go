// Command report builds the monthly hours worked report. See README.md.
package main

import (
	"os"
	"time"

	"golang.org/x/term"

	"reporter/internal/cli"
	"reporter/internal/config"
	"reporter/internal/pdf"
	"reporter/internal/report"
)

func main() {
	fonts := pdf.ArialOrEmbedded()
	app := cli.App{
		Stdout:      os.Stdout,
		Stderr:      os.Stderr,
		Now:         time.Now,
		Prompter:    cli.NewLinePrompter(os.Stdin, os.Stdout),
		Interactive: term.IsTerminal(int(os.Stdin.Fd())),
		Edit:        cli.NewEditor(os.Getenv("EDITOR")),
		WritePDF: func(path string, r report.Report, cfg config.Config) error {
			return pdf.Write(path, r, cfg.Title, fonts)
		},
		Open: cli.NewOpener("xdg-open"),
	}
	os.Exit(app.Run(os.Args[1:]))
}
