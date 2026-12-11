// Package tui is the full-screen way to set up a client and keep its team
// and time off: type what you mean or pick dates on a calendar, see the change,
// and confirm it (202612111916-open-a-tui-when-report-runs-alone-in-a-terminal). Every
// write goes through internal/store.
package tui

import (
	"context"
	"errors"
	"io/fs"
	"time"

	tea "charm.land/bubbletea/v2"

	"reporter/internal/config"
	"reporter/internal/intake"
	"reporter/internal/store"
)

// Deps is what the TUI needs from outside. Every field must be set.
type Deps struct {
	Context context.Context
	Files   store.Files
	Today   time.Time
	// NewReader makes the model reader for text the grammar can't read; it
	// fails without an API key.
	NewReader func(model string) (intake.Reader, error)
	// ReaderModel is the model NewReader is asked for.
	ReaderModel string
}

type tab int

const (
	teamTab tab = iota
	timeOffTab
)

// Model is the whole screen.
type Model struct {
	deps    Deps
	tab     tab
	cfg     config.Config
	timeOff config.TimeOff
	cursor  int
	dialog  dialog
	status  string
	failed  bool
	// loaded is false until the folder has a config.yml.
	loaded bool
}

// dialog has the keyboard while it's open. Returning a nil dialog closes it.
type dialog interface {
	update(msg tea.Msg) (dialog, tea.Cmd)
	view() string
}

// New loads the client folder. A folder without config.yml opens on the
// questions that start a client.
func New(deps Deps) (Model, error) {
	m := Model{deps: deps}
	err := m.reload()
	if errors.Is(err, fs.ErrNotExist) {
		m.dialog = newInitDialog()
		return m, nil
	}
	return m, err
}

func (m *Model) reload() error {
	cfg, err := config.LoadConfig(m.deps.Files.Config)
	if err != nil {
		return err
	}
	timeOff, err := config.LoadTimeOff(m.deps.Files.TimeOff, cfg.Workers)
	if err != nil {
		return err
	}
	m.cfg, m.timeOff, m.loaded = cfg, timeOff, true
	m.cursor = min(m.cursor, max(m.rows()-1, 0))
	return nil
}

// Init starts nothing; the screen waits for keys.
func (m Model) Init() tea.Cmd {
	return nil
}

// Run shows the TUI until the person quits.
func Run(deps Deps) error {
	m, err := New(deps)
	if err != nil {
		return err
	}
	_, err = tea.NewProgram(m, tea.WithContext(deps.Context)).Run()
	return err
}
