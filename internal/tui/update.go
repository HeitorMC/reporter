package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/store"
)

// proposal is one store operation, run only when its turn comes, so a change
// to time_off.yml is checked against a config.yml saved just before it.
type proposal func() (store.Change, error)

// proposeMsg asks for confirmation of each proposal, in order.
type proposeMsg struct {
	proposals []proposal
	readBy    string
}

// savedMsg says a change was written, and carries the proposals that wait
// for it.
type savedMsg struct {
	path string
	next proposeMsg
}

// statusMsg sets the line at the bottom.
type statusMsg struct {
	text   string
	failed bool
}

func propose(readBy string, proposals ...proposal) tea.Cmd {
	return func() tea.Msg { return proposeMsg{proposals: proposals, readBy: readBy} }
}

func status(text string, failed bool) tea.Cmd {
	return func() tea.Msg { return statusMsg{text: text, failed: failed} }
}

// Update handles a key or a message from a finished step.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if next, cmd, ok := m.handleStep(msg); ok {
		return next, cmd
	}
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "ctrl+c" {
		return m, tea.Quit
	}
	if m.dialog != nil {
		var cmd tea.Cmd
		m.dialog, cmd = m.dialog.update(msg)
		return m, cmd
	}
	if key, ok := msg.(tea.KeyPressMsg); ok {
		return m.browse(key)
	}
	return m, nil
}

// handleStep handles the messages finished steps send, and reports whether
// msg was one of them.
func (m Model) handleStep(msg tea.Msg) (tea.Model, tea.Cmd, bool) {
	switch msg := msg.(type) {
	case proposeMsg:
		next, cmd := m.nextProposal(msg)
		return next, cmd, true
	case savedMsg:
		next, cmd := m.saved(msg)
		return next, cmd, true
	case initMsg:
		next, cmd := m.proposeInit(msg.header)
		return next, cmd, true
	case leaveMsg:
		next, cmd := m.proposeLeave(msg)
		return next, cmd, true
	}
	next, ok := m.handleState(msg)
	return next, nil, ok
}

// handleState handles the messages that only change what the screen shows.
func (m Model) handleState(msg tea.Msg) (Model, bool) {
	switch msg := msg.(type) {
	case statusMsg:
		m.status, m.failed = msg.text, msg.failed
		return m.reopenInit(), true
	case openDatesMsg:
		return m.openDates(msg.worker), true
	case reloadMsg:
		return m.reloaded(), true
	case monthMsg:
		m.month.start = msg.start
		m.month = m.month.build(m.deps.Files, m.cfg)
		return m, true
	}
	return m, false
}

func (m Model) openDates(w config.Worker) Model {
	field := newDateField("Days "+w.Name+" is off", m.deps.Today, m.marksFor(w), false)
	m.dialog = datesDialog{worker: w, field: field, files: m.deps.Files}
	return m
}

func (m Model) nextProposal(msg proposeMsg) (tea.Model, tea.Cmd) {
	if len(msg.proposals) == 0 {
		return m, nil
	}
	c, err := msg.proposals[0]()
	if err != nil {
		m.dialog, m.status, m.failed = nil, err.Error(), true
		return m, nil
	}
	m.dialog = confirmDialog{change: c, rest: msg.proposals[1:], readBy: msg.readBy}
	return m, nil
}

func (m Model) saved(msg savedMsg) (tea.Model, tea.Cmd) {
	m.status, m.failed = fmt.Sprintf("Saved %s.", msg.path), false
	if err := m.reload(); err != nil {
		m.status, m.failed = err.Error(), true
		return m, nil
	}
	return m.nextProposal(msg.next)
}

// proposeInit keeps the questions open when the answers don't make a valid
// config.yml, so the person can fix them.
func (m Model) proposeInit(h store.Header) (tea.Model, tea.Cmd) {
	c, err := m.deps.Files.Init(h)
	if err != nil {
		m.status, m.failed = err.Error(), true
		return m, nil
	}
	m.dialog, m.status = confirmDialog{change: c}, ""
	return m, nil
}

// reopenInit brings the start questions back while there's no config.yml:
// there's nothing to browse without one.
func (m Model) reopenInit() Model {
	if !m.loaded && m.dialog == nil {
		m.dialog = newInitDialog()
	}
	return m
}

func (m Model) proposeLeave(msg leaveMsg) (tea.Model, tea.Cmd) {
	files := m.deps.Files
	return m, propose("", func() (store.Change, error) { return files.LeaveTeam(msg.name, msg.end) })
}

func (m Model) reloaded() Model {
	if err := m.reload(); err != nil {
		m.status, m.failed = err.Error(), true
	}
	return m
}
