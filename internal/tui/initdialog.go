package tui

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/HeitorMC/reporter/internal/store"
)

// initDialog asks for what config.yml needs before any worker: the report's
// title and the PDF's file name.
type initDialog struct {
	title    textinput.Model
	fileName textinput.Model
}

func newInitDialog() initDialog {
	title, fileName := textinput.New(), textinput.New()
	title.Placeholder, fileName.Placeholder = "Acme Software - Globex LLC", "Globex"
	title.Focus()
	return initDialog{title: title, fileName: fileName}
}

func (d initDialog) update(msg tea.Msg) (dialog, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if ok && key.String() == "enter" {
		return d.next()
	}
	var cmd tea.Cmd
	if d.title.Focused() {
		d.title, cmd = d.title.Update(msg)
	} else {
		d.fileName, cmd = d.fileName.Update(msg)
	}
	return d, cmd
}

func (d initDialog) next() (dialog, tea.Cmd) {
	if d.title.Focused() {
		d.title.Blur()
		return d, d.fileName.Focus()
	}
	h := store.Header{Title: strings.TrimSpace(d.title.Value()), FileName: strings.TrimSpace(d.fileName.Value())}
	return d, func() tea.Msg { return initMsg{header: h} }
}

// initMsg asks the model to propose config.yml for a new client.
type initMsg struct {
	header store.Header
}

func (d initDialog) view() string {
	return "No config.yml in this folder yet. Start a client:\n\n" +
		"Report title (its first line)\n" + d.title.View() + "\n\n" +
		"PDF file name (saved as YYYY-MM_<name>.pdf)\n" + d.fileName.View() + "\n\n" +
		dimStyle.Render("enter goes on · ctrl+c quits")
}
