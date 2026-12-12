package cli

import (
	"flag"
	"fmt"

	"github.com/HeitorMC/reporter/internal/store"
)

// parseCommand parses a subcommand's flags and checks it got exactly want
// positional values. It returns nil values, and no error, after printing help
// for -h.
func (a App) parseCommand(fs *flag.FlagSet, args []string, help string, want int, what string) ([]string, error) {
	return a.parseCommandRange(fs, args, help, want, want, what)
}

func (a App) parseCommandRange(fs *flag.FlagSet, args []string, help string, least, most int, what string) ([]string, error) {
	values, err := parseInterleaved(fs, args)
	if err != nil {
		return nil, a.usageOr(err, help)
	}
	if len(values) < least || len(values) > most {
		return nil, usageError{fmt.Errorf("%s needs %s; got %q", fs.Name(), what, values)}
	}
	if values == nil {
		values = []string{}
	}
	return values, nil
}

// propose takes an operation's proposed change and confirms and applies it:
// a.propose(yes)(files.AddWorkers(w)).
func (a App) propose(yes bool) func(store.Change, error) error {
	return func(c store.Change, err error) error {
		if err != nil {
			return err
		}
		return a.confirmAndApply(c, yes)
	}
}
