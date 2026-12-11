package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"reporter/internal/config"
)

// View draws the tabs, the list and either the open dialog or the keys.
func (m Model) View() tea.View {
	var b strings.Builder
	if m.loaded {
		b.WriteString(titleStyle.Render(m.cfg.Title) + "\n" + m.tabs() + "\n\n" + m.list() + "\n")
	}
	if m.dialog != nil {
		b.WriteString(m.dialog.view() + "\n")
	} else {
		b.WriteString(dimStyle.Render(m.help()) + "\n")
	}
	if m.status != "" {
		style := dimStyle
		if m.failed {
			style = errorStyle
		}
		b.WriteString("\n" + style.Render(m.status) + "\n")
	}
	v := tea.NewView(b.String())
	v.AltScreen = true
	return v
}

func (m Model) tabs() string {
	names := []string{"Team", "Time off"}
	for i := range names {
		style := tabStyle
		if tab(i) == m.tab {
			style = activeTab
		}
		names[i] = style.Render(names[i])
	}
	return strings.Join(names, " ")
}

func (m Model) help() string {
	if m.tab == teamTab {
		return "a type to add · e end the selected worker · d remove · tab time off · q quit"
	}
	return "a type it · n pick days on a calendar · d remove · tab team · q quit"
}

func (m Model) list() string {
	if m.tab == teamTab {
		return m.teamList()
	}
	return m.timeOffList()
}

func (m Model) teamList() string {
	if len(m.cfg.Workers) == 0 {
		return "No workers yet. Press a and type them, like:\n  " + teamPlaceholder
	}
	var b strings.Builder
	for i, w := range m.sortedWorkers() {
		fmt.Fprintf(&b, "%s%-22s %-18s %s  %s\n", rowMarker(i == m.cursor), w.Name, w.City, w.State, period(w))
	}
	return b.String()
}

func period(w config.Worker) string {
	switch {
	case !w.Start.IsZero() && !w.End.IsZero():
		return fmt.Sprintf("%s to %s", w.Start.Format("02/01/2006"), w.End.Format("02/01/2006"))
	case !w.Start.IsZero():
		return "since " + w.Start.Format("02/01/2006")
	case !w.End.IsZero():
		return "until " + w.End.Format("02/01/2006")
	}
	return ""
}

func (m Model) timeOffList() string {
	if len(m.timeOff.Entries) == 0 {
		return "No time off yet. Press a and type it, like:\n  " + timeOffPlaceholder
	}
	var b strings.Builder
	for i, e := range m.timeOff.Entries {
		fmt.Fprintf(&b, "%s%2d  %-22s %-10s %s\n", rowMarker(i == m.cursor), i+1, e.Worker, e.Label, describeRange(e.From, e.To))
	}
	return b.String()
}

func rowMarker(selected bool) string {
	if selected {
		return "> "
	}
	return "  "
}
