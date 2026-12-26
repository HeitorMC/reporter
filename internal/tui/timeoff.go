package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/store"
)

// workerDialog picks who the new days off are for.
type workerDialog struct {
	workers []config.Worker
	cursor  int
}

func newWorkerDialog(workers []config.Worker) workerDialog {
	return workerDialog{workers: workers}
}

func (d workerDialog) update(msg tea.Msg) (dialog, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return d, nil
	}
	switch key.String() {
	case "up", "k":
		d.cursor = max(d.cursor-1, 0)
	case "down", "j":
		d.cursor = min(d.cursor+1, len(d.workers)-1)
	case "enter":
		return nil, openDates(d.workers[d.cursor])
	case "esc":
		return nil, nil
	}
	return d, nil
}

// openDatesMsg asks the model to open the date field for a worker, with the
// calendar marks only the model can build.
type openDatesMsg struct {
	worker config.Worker
}

func openDates(w config.Worker) tea.Cmd {
	return func() tea.Msg { return openDatesMsg{worker: w} }
}

func (d workerDialog) view() string {
	var b strings.Builder
	b.WriteString("Who is off?\n")
	for i, w := range d.workers {
		b.WriteString(rowMarker(i == d.cursor) + w.Name + "\n")
	}
	b.WriteString(dimStyle.Render("enter picks · esc cancels"))
	return b.String()
}

// datesDialog takes the days, then the label.
type datesDialog struct {
	worker config.Worker
	field  dateField
	files  store.Files
}

func (d datesDialog) update(msg tea.Msg) (dialog, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return d, nil
	}
	if key.String() == "esc" {
		return nil, nil
	}
	field, choice, cmd := d.field.update(key)
	d.field = field
	if choice == nil {
		return d, cmd
	}
	return newLabelDialog(d.files, d.worker, *choice), nil
}

func (d datesDialog) view() string {
	return d.field.view()
}

// labelDialog names the days off; PTO unless changed.
type labelDialog struct {
	files  store.Files
	worker config.Worker
	choice dateChoice
	input  textinput.Model
}

func newLabelDialog(files store.Files, w config.Worker, c dateChoice) labelDialog {
	input := textinput.New()
	input.SetValue(config.DefaultTimeOffLabel)
	input.Focus()
	return labelDialog{files: files, worker: w, choice: c, input: input}
}

func (d labelDialog) update(msg tea.Msg) (dialog, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			return nil, nil
		case "enter":
			return nil, d.propose()
		}
	}
	var cmd tea.Cmd
	d.input, cmd = d.input.Update(msg)
	return d, cmd
}

func (d labelDialog) propose() tea.Cmd {
	e := config.TimeOffEntry{Worker: d.worker.Name, From: d.choice.from, To: d.choice.to, Label: strings.TrimSpace(d.input.Value())}
	if e.Label == "" {
		e.Label = config.DefaultTimeOffLabel
	}
	return propose("", func() (store.Change, error) { return d.files.AddTimeOff(e) })
}

func (d labelDialog) view() string {
	return fmt.Sprintf("%s, %s\nLabel, as the report shows it\n%s\n%s", d.worker.Name, describeRange(d.choice.from, d.choice.to),
		d.input.View(), dimStyle.Render("enter goes on · esc cancels"))
}

// leaveDialog takes the last day of a worker who left the team.
type leaveDialog struct {
	worker config.Worker
	field  dateField
}

func newLeaveDialog(w config.Worker, today time.Time) leaveDialog {
	return leaveDialog{worker: w, field: newDateField("Last day "+w.Name+" worked on the team", today, nil, true)}
}

func (d leaveDialog) update(msg tea.Msg) (dialog, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return d, nil
	}
	if key.String() == "esc" {
		return nil, nil
	}
	field, choice, cmd := d.field.update(key)
	d.field = field
	if choice == nil {
		return d, cmd
	}
	name, end := d.worker.Name, choice.from
	return nil, func() tea.Msg { return leaveMsg{name: name, end: end} }
}

// leaveMsg asks the model to propose a worker's last day on the team.
type leaveMsg struct {
	name string
	end  time.Time
}

func (d leaveDialog) view() string {
	return d.field.view()
}
