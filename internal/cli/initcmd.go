package cli

import (
	"errors"
	"flag"
	"fmt"

	"reporter/internal/store"
)

const initUsage = `Usage: report init [DIR] --title TEXT --file-name NAME [flags]

Creates config.yml for a new client in DIR (the current folder by default).
Add the team next with report worker add.

Flags:
  --title TEXT          the report's first line, like "Acme Software - Globex LLC"
  --file-name NAME      the PDF is saved as YYYY-MM_<NAME>.pdf
  --hours-per-day N     default 8
  --timezone NAME       default America/Sao_Paulo
  -y                    write without asking
`

func (a App) runInit(args []string) error {
	var h store.Header
	var yes bool
	fs := newCommandFlags("init")
	fs.StringVar(&h.Title, "title", "", "")
	fs.StringVar(&h.FileName, "file-name", "", "")
	fs.IntVar(&h.HoursPerDay, "hours-per-day", 0, "")
	fs.StringVar(&h.Timezone, "timezone", "", "")
	fs.BoolVar(&yes, "y", false, "")
	positional, err := parseInterleaved(fs, args)
	if err != nil {
		return a.usageOr(err, initUsage)
	}
	if len(positional) > 1 {
		return usageError{fmt.Errorf("got %d folders %q; want at most one", len(positional), positional)}
	}
	dir := "."
	if len(positional) == 1 {
		dir = positional[0]
	}
	c, err := store.InDir(dir).Init(h)
	if err != nil {
		return err
	}
	return a.confirmAndApply(c, yes)
}

// usageOr prints help for -h, and turns any other flag error into a usage
// error.
func (a App) usageOr(err error, help string) error {
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(a.Stdout, help)
		return nil
	}
	return usageError{err}
}
