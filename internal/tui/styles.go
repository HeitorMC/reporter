package tui

import "charm.land/lipgloss/v2"

var (
	titleStyle    = lipgloss.NewStyle().Bold(true)
	dimStyle      = lipgloss.NewStyle().Faint(true)
	selectedStyle = lipgloss.NewStyle().Reverse(true)
	holidayStyle  = lipgloss.NewStyle().Foreground(lipgloss.Red)
	pontoStyle    = lipgloss.NewStyle().Foreground(lipgloss.Yellow)
	errorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Red)
	tabStyle      = lipgloss.NewStyle().Padding(0, 1)
	activeTab     = tabStyle.Reverse(true)
)
