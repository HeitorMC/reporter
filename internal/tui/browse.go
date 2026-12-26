package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/store"
)

const (
	teamPlaceholder    = "3 workers. João and Lucas from Natal RN, Marina from Salvador BA"
	timeOffPlaceholder = "alex off dec 4 and 7, everyone off from dec 23 to jan 3"
)

// browse handles keys on the lists.
func (m Model) browse(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "q":
		return m, tea.Quit
	case "tab", "1", "2", "3", "4":
		return m.switchTab(key.String()), nil
	case "up", "k":
		m.cursor = max(m.cursor-1, 0)
	case "down", "j":
		m.cursor = min(m.cursor+1, max(m.rows()-1, 0))
	case "a":
		if m.tab == teamTab || m.tab == timeOffTab {
			m.dialog, m.status = newSentenceDialog(m.deps, m.cfg.Workers, m.placeholder()), ""
		}
	default:
		return m.tabKey(key.String())
	}
	return m, nil
}

func (m Model) switchTab(key string) Model {
	next := (m.tab + 1) % tab(len(tabNames))
	if key != "tab" {
		next = tab(key[0] - '1')
	}
	if next != m.tab {
		m.tab, m.cursor = next, 0
	}
	return m
}

func (m Model) placeholder() string {
	if m.tab == teamTab {
		return teamPlaceholder
	}
	return timeOffPlaceholder
}

// tabKey handles the keys that act on the selected row.
func (m Model) tabKey(key string) (tea.Model, tea.Cmd) {
	switch m.tab {
	case teamTab:
		return m.teamKey(key)
	case timeOffTab:
		return m.timeOffKey(key)
	case holidaysTab:
		return m.holidaysKey(key)
	}
	return m.monthKey(key)
}

func (m Model) teamKey(key string) (tea.Model, tea.Cmd) {
	w, ok := m.selectedWorker()
	if !ok {
		return m, nil
	}
	files := m.deps.Files
	switch key {
	case "l":
		m.dialog = newLeaveDialog(w, m.deps.Today)
	case "d":
		return m, propose("", func() (store.Change, error) { return files.DeleteWorker(w.Name) })
	}
	return m, nil
}

func (m Model) timeOffKey(key string) (tea.Model, tea.Cmd) {
	files := m.deps.Files
	switch key {
	case "n":
		if len(m.cfg.Workers) > 0 {
			m.dialog = newWorkerDialog(m.sortedWorkers())
		}
	case "d":
		if n := m.cursor + 1; n <= len(m.timeOff.Entries) {
			return m, propose("", func() (store.Change, error) { return files.RemoveTimeOff(n) })
		}
	}
	return m, nil
}

func (m Model) sortedWorkers() []config.Worker {
	return config.SortedByName(m.cfg.Workers)
}

func (m Model) selectedWorker() (config.Worker, bool) {
	workers := m.sortedWorkers()
	if m.cursor >= len(workers) {
		return config.Worker{}, false
	}
	return workers[m.cursor], true
}

func (m Model) rows() int {
	switch m.tab {
	case teamTab:
		return len(m.cfg.Workers)
	case timeOffTab:
		return len(m.timeOff.Entries)
	case holidaysTab:
		return len(m.holidays.entries)
	}
	return 0
}
