package tui

import (
	tea "charm.land/bubbletea/v2"

	"reporter/internal/config"
	"reporter/internal/store"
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
	case "tab", "1", "2":
		return m.switchTab(key.String()), nil
	case "up", "k":
		m.cursor = max(m.cursor-1, 0)
	case "down", "j":
		m.cursor = min(m.cursor+1, max(m.rows()-1, 0))
	case "a":
		m.dialog, m.status = newSentenceDialog(m.deps, m.cfg.Workers, m.placeholder()), ""
	default:
		return m.tabKey(key.String())
	}
	return m, nil
}

func (m Model) switchTab(key string) Model {
	next := map[string]tab{"1": teamTab, "2": timeOffTab, "tab": 1 - m.tab}[key]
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
	if m.tab == teamTab {
		return m.teamKey(key)
	}
	return m.timeOffKey(key)
}

func (m Model) teamKey(key string) (tea.Model, tea.Cmd) {
	w, ok := m.selectedWorker()
	if !ok {
		return m, nil
	}
	files := m.deps.Files
	switch key {
	case "e":
		m.dialog = newEndDialog(w, m.deps.Today)
	case "d":
		return m, propose("", func() (store.Change, error) { return files.RemoveWorker(w.Name) })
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
	if m.tab == teamTab {
		return len(m.cfg.Workers)
	}
	return len(m.timeOff.Entries)
}
