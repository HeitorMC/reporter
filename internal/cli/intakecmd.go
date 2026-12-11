package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/intake"
)

const intakeUsage = `Usage: report intake TEXT [flags]

Reads what you type about the team and its time off, shows what it
understood, and asks before writing config.yml and time_off.yml.

  report intake "3 workers. João and Lucas from Natal RN, Marina from Salvador BA"
  report intake "alex off dec 4 and 7, everyone off from dec 23 to jan 3"

A small grammar reads the text. What it can't read goes to an AI model
(Ollama Cloud) when OLLAMA_API_KEY is set; otherwise you get the parts it
couldn't read, and nothing is written.

Flags:
  --dry-run         show the changes and write nothing
  -y                write without asking
  --model NAME      model for text the grammar can't read (default ` + DefaultModel + `)
  --config PATH     config file (default config.yml)
  --time-off PATH   time off file (default time_off.yml)
`

type intakeOptions struct {
	data   dataOptions
	dryRun bool
	model  string
	text   string
}

func (a App) runIntake(ctx context.Context, args []string) error {
	o, ok, err := a.parseIntakeArgs(args)
	if err != nil || !ok {
		return err
	}
	cfg, err := config.LoadConfig(o.data.configPath)
	if err != nil {
		return err
	}
	today := a.today(cfg)
	r := intake.Parse(o.text, cfg.Workers, today)
	if !r.Understood() {
		if r, err = a.readWithModel(ctx, o, r, cfg.Workers, today); err != nil {
			return err
		}
	}
	return a.applyIntake(o, r)
}

func (a App) parseIntakeArgs(args []string) (intakeOptions, bool, error) {
	var o intakeOptions
	fs := newCommandFlags("intake")
	addDataFlags(fs, &o.data)
	fs.BoolVar(&o.dryRun, "dry-run", false, "")
	fs.StringVar(&o.model, "model", DefaultModel, "")
	words, err := parseInterleaved(fs, args)
	if err != nil {
		return o, false, a.usageOr(err, intakeUsage)
	}
	o.text = strings.TrimSpace(strings.Join(words, " "))
	if o.text == "" {
		return o, false, usageError{errors.New(`intake needs some text, like "Marina off 15 to 19 feb"`)}
	}
	return o, true, nil
}

func (a App) today(cfg config.Config) time.Time {
	now := a.Now().In(cfg.Location)
	return calendar.Date(now.Year(), now.Month(), now.Day())
}

// readWithModel hands the text to the model when the grammar got stuck
// (202612111709-read-typed-text-with-a-grammar-first-a-model-only-as-fallback).
func (a App) readWithModel(ctx context.Context, o intakeOptions, grammar intake.Result, team []config.Worker, today time.Time) (intake.Result, error) {
	a.printProblems("The grammar couldn't read:", grammar.Problems)
	reader, err := a.NewReader(o.model)
	if errors.Is(err, errNoAPIKey) {
		return grammar, errors.New("nothing written; rewrite those parts, or set OLLAMA_API_KEY so a model can read the text")
	}
	if err != nil {
		return grammar, err
	}
	fmt.Fprintf(a.Stdout, "Asking %s to read it.\n", o.model)
	r, err := reader.Read(ctx, o.text, team, today)
	if err != nil {
		return r, err
	}
	if !r.Understood() {
		a.printProblems(o.model+" couldn't read:", r.Problems)
		return r, errors.New("nothing written; rewrite those parts and run it again")
	}
	return r, nil
}

func (a App) printProblems(title string, problems []intake.Problem) {
	fmt.Fprintln(a.Stdout, title)
	for _, p := range problems {
		fmt.Fprintf(a.Stdout, "  %s\n", p)
	}
}
