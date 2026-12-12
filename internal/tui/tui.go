// Package tui is the full-screen way to set up a client and keep its team
// and time off: type what you mean or pick dates on a calendar, see the change,
// and confirm it (202612111916-open-a-tui-when-report-runs-alone-in-a-terminal). Every
// write goes through internal/store.
package tui

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/holidays"
	"github.com/HeitorMC/reporter/internal/intake"
	"github.com/HeitorMC/reporter/internal/report"
	"github.com/HeitorMC/reporter/internal/store"
)

// Deps is what the TUI needs from outside. Every field must be set.
type Deps struct {
	Context context.Context
	Files   store.Files
	Today   time.Time
	// NewReader makes the model reader for text the grammar can't read; it
	// fails without an API key.
	NewReader func(model string) (intake.Reader, error)
	// NewFetcher makes the holiday fetcher; it fails without an API key.
	NewFetcher func(model string, progress io.Writer) (holidays.Fetcher, error)
	// Model is the Ollama model both of them use.
	Model string
	// WritePDF writes a month's report.
	WritePDF func(path string, r report.Report, cfg config.Config) error
	// Open shows a written PDF or a holiday's source page.
	Open func(path string) error
	Now  func() time.Time
}

type tab int

const (
	teamTab tab = iota
	timeOffTab
	holidaysTab
	monthTab
)

var tabNames = []string{"Team", "Time off", "Holidays", "Month"}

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
	loaded   bool
	holidays holidaysView
	month    monthView
}

// dialog has the keyboard while it's open. Returning a nil dialog closes it.
type dialog interface {
	update(msg tea.Msg) (dialog, tea.Cmd)
	view() string
}

// New loads the client folder. A folder without config.yml opens on the
// questions that start a client.
func New(deps Deps) (Model, error) {
	m := Model{deps: deps, holidays: holidaysView{year: deps.Today.Year()}, month: monthView{start: firstOfMonth(deps.Today)}}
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
	m.holidays = m.holidays.load(m.deps.Files.HolidaysDir, cfg.Workers)
	m.month = m.month.build(m.deps.Files, cfg)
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
