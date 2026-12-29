// Command report builds the monthly hours worked report. See README.md.
package main

import (
	"context"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"time"

	"golang.org/x/term"

	"github.com/HeitorMC/reporter/internal/cli"
	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/mcpserver"
	"github.com/HeitorMC/reporter/internal/pdf"
	"github.com/HeitorMC/reporter/internal/report"
	"github.com/HeitorMC/reporter/internal/tui"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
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
		Open:       cli.NewOpener("xdg-open"),
		NewFetcher: cli.NewOllamaFetcher(os.Getenv, ".env"),
		NewReader:  cli.NewOllamaReader(os.Getenv, ".env"),
		TUI:        tui.Run,
		MCP: func(ctx context.Context, dir string) error {
			return mcpserver.ServeStdio(ctx, dir, mcpserver.Deps{
				Now: time.Now, Version: version(), Model: cli.DefaultModel,
				WritePDF: func(path string, r report.Report, cfg config.Config) error {
					return pdf.Write(path, r, cfg.Title, fonts)
				},
				// The key lives in the client folder's .env, like for the TUI.
				NewFetcher: cli.NewOllamaFetcher(os.Getenv, filepath.Join(dir, ".env")),
			})
		},
	}
	code := app.Run(ctx, os.Args[1:])
	stop()
	os.Exit(code)
}

// version is the module version go install recorded, or "dev" for a local
// build.
func version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return "dev"
	}
	return info.Main.Version
}
