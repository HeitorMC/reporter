package tui

import (
	"fmt"
	"path/filepath"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/month"
	"github.com/HeitorMC/reporter/internal/preview"
	"github.com/HeitorMC/reporter/internal/report"
	"github.com/HeitorMC/reporter/internal/store"
)

// monthView is one month's report, or the pontos facultativos it waits on.
type monthView struct {
	start    time.Time
	report   report.Report
	warnings []string
	pending  []calendar.Day
	err      error
}

// build reads the files and builds the report; until every ponto
// facultativo of the month has an answer, it only lists them
// (202612011501-ask-about-each-ponto-facultativo).
func (v monthView) build(files store.Files, cfg config.Config) monthView {
	v.report, v.pending, v.warnings, v.err = report.Report{}, nil, nil, nil
	local, warnings, err := month.Holidays(files.HolidaysDir, v.start.Year())
	if err != nil {
		v.err = err
		return v
	}
	in, err := month.Input(cfg, files.TimeOff, local, v.start)
	if err != nil {
		v.err = err
		return v
	}
	v.warnings, v.pending = warnings, report.Unanswered(in)
	if len(v.pending) == 0 && len(cfg.Workers) > 0 {
		v.report, v.err = report.Build(in)
	}
	return v
}

func (m Model) monthPage() string {
	v := m.month
	switch {
	case v.err != nil:
		return errorStyle.Render(v.err.Error())
	case len(m.cfg.Workers) == 0:
		return "Add the team first, on the Team tab."
	case len(v.pending) > 0:
		d := v.pending[0]
		return fmt.Sprintf("%s (%s) is a ponto facultativo. Did the team take it off?\n%s",
			d.Name, d.Date.Format("02/01/2006"), dimStyle.Render("y the team was off · n the team worked"))
	}
	return preview.String(v.report, m.cfg.Title, v.warnings)
}

func (m Model) monthKey(key string) (tea.Model, tea.Cmd) {
	if len(m.month.pending) > 0 && (key == "y" || key == "n") {
		return m, m.answerPonto(key == "y")
	}
	switch key {
	case "[", "]":
		m.month.start = m.month.start.AddDate(0, map[string]int{"[": -1, "]": 1}[key], 0)
		m.month = m.month.build(m.deps.Files, m.cfg)
	case "m":
		m.dialog = newMonthDialog()
	case "w", "o":
		return m, m.writePDF(key == "o")
	}
	return m, nil
}

// answerPonto saves the answer right away, like the command line's prompt:
// the person just gave it.
func (m Model) answerPonto(off bool) tea.Cmd {
	day, answer, files := m.month.pending[0].Date, config.PontoWorked, m.deps.Files
	if off {
		answer = config.PontoOff
	}
	return func() tea.Msg {
		c, err := files.AnswerPonto(day, answer)
		if err == nil {
			err = c.Apply()
		}
		if err != nil {
			return statusMsg{text: err.Error(), failed: true}
		}
		return savedMsg{path: c.Path}
	}
}

func (m Model) writePDF(open bool) tea.Cmd {
	if m.month.err != nil || len(m.month.pending) > 0 || len(m.cfg.Workers) == 0 {
		return status("Answer the pontos facultativos first.", true)
	}
	path := filepath.Join(filepath.Dir(m.deps.Files.Config), month.PDFName(m.month.start, m.cfg))
	deps, r, cfg := m.deps, m.month.report, m.cfg
	return func() tea.Msg {
		if err := deps.WritePDF(path, r, cfg); err != nil {
			return statusMsg{text: err.Error(), failed: true}
		}
		if open {
			if err := deps.Open(path); err != nil {
				return statusMsg{text: err.Error(), failed: true}
			}
		}
		return statusMsg{text: "Wrote " + path + "."}
	}
}

// monthDialog types a month to jump to, like 2026-09.
type monthDialog struct {
	input textinput.Model
	err   string
}

func newMonthDialog() monthDialog {
	input := textinput.New()
	input.Placeholder = "2026-09"
	input.Focus()
	return monthDialog{input: input}
}

// monthMsg asks the model to show a month.
type monthMsg struct {
	start time.Time
}

func (d monthDialog) update(msg tea.Msg) (dialog, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			return nil, nil
		case "enter":
			return d.take()
		}
	}
	var cmd tea.Cmd
	d.input, cmd = d.input.Update(msg)
	return d, cmd
}

func (d monthDialog) take() (dialog, tea.Cmd) {
	t, err := time.Parse("2006-01", d.input.Value())
	if err != nil {
		d.err = fmt.Sprintf("%q is not YYYY-MM, like 2026-09", d.input.Value())
		return d, nil
	}
	start := calendar.Date(t.Year(), t.Month(), 1)
	return nil, func() tea.Msg { return monthMsg{start: start} }
}

func (d monthDialog) view() string {
	text := "Which month?\n" + d.input.View() + "\n"
	if d.err != "" {
		text += errorStyle.Render(d.err) + "\n"
	}
	return text + dimStyle.Render("enter shows it · esc cancels")
}
