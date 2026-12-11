package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/HeitorMC/reporter/internal/store"
)

// dataOptions are the flags every command that changes the data files takes.
type dataOptions struct {
	configPath  string
	timeOffPath string
	yes         bool
}

func addDataFlags(fs *flag.FlagSet, o *dataOptions) {
	fs.StringVar(&o.configPath, "config", "config.yml", "")
	fs.StringVar(&o.timeOffPath, "time-off", "time_off.yml", "")
	fs.BoolVar(&o.yes, "y", false, "")
}

func (o dataOptions) files() store.Files {
	return store.Files{Config: o.configPath, TimeOff: o.timeOffPath, HolidaysDir: "holidays"}
}

func newCommandFlags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

// confirmAndApply shows a proposed change, asks before writing it unless yes
// is set, and writes it (202612111628-write-data-files-through-one-store-proposing-before-applying).
func (a App) confirmAndApply(c store.Change, yes bool) error {
	_, err := a.confirmAndApplied(c, yes)
	return err
}

// confirmAndApplied is confirmAndApply that also says whether the change was
// written.
func (a App) confirmAndApplied(c store.Change, yes bool) (bool, error) {
	a.showChange(c)
	if !yes {
		write, err := a.askApply(c.Path)
		if err != nil || !write {
			return false, err
		}
	}
	if err := c.Apply(); err != nil {
		return false, err
	}
	fmt.Fprintf(a.Stdout, "Saved %s.\n", c.Path)
	return true, nil
}

func (a App) showChange(c store.Change) {
	for _, line := range c.Summary {
		fmt.Fprintln(a.Stdout, line)
	}
	fmt.Fprintf(a.Stdout, "\n%s:\n%s\n", c.Path, c.Diff())
}

func (a App) askApply(path string) (bool, error) {
	if !a.Interactive {
		return false, fmt.Errorf("can't ask before writing %s because stdin is not a terminal; use -y to write it", path)
	}
	for {
		answer, err := a.Prompter.Ask(fmt.Sprintf("Write %s? [y/N] ", path))
		if err != nil {
			return false, err
		}
		switch strings.ToLower(strings.TrimSpace(answer)) {
		case "y", "yes":
			return true, nil
		case "", "n", "no":
			fmt.Fprintln(a.Stdout, "Nothing written.")
			return false, nil
		}
		fmt.Fprintln(a.Stdout, "Answer y to write the change, or n to leave the file as it is.")
	}
}
