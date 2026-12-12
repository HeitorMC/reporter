package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/HeitorMC/reporter/internal/store"
)

// confirmDialog shows one proposed change and writes it on y. The proposals
// after it are made only once it's saved.
type confirmDialog struct {
	change store.Change
	rest   []proposal
	readBy string
}

func (d confirmDialog) update(msg tea.Msg) (dialog, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return d, nil
	}
	switch key.String() {
	case "y":
		if err := d.change.Apply(); err != nil {
			return nil, status(err.Error(), true)
		}
		saved := savedMsg{path: d.change.Path, next: proposeMsg{proposals: d.rest, readBy: d.readBy}}
		return nil, func() tea.Msg { return saved }
	case "n", "esc":
		return nil, status("Nothing written.", false)
	}
	return d, nil
}

func (d confirmDialog) view() string {
	var b strings.Builder
	if d.readBy != "" && d.readBy != "grammar" {
		fmt.Fprintf(&b, "%s\n", errorStyle.Render("Read by "+d.readBy+". Check every line before saying yes."))
	}
	for _, line := range d.change.Summary {
		b.WriteString(line + "\n")
	}
	fmt.Fprintf(&b, "\n%s:\n%s\n", d.change.Path, d.change.Diff())
	fmt.Fprintf(&b, "Write %s? y writes · n leaves it as it is", d.change.Path)
	return b.String()
}
