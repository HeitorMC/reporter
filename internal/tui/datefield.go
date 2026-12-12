package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/intake"
)

// dateField takes one day or a range: typed, with the reading shown live
// under the input, or picked on the calendar after tab.
type dateField struct {
	prompt   string
	input    textinput.Model
	picker   picker
	calendar bool
	today    time.Time
	single   bool
}

func newDateField(prompt string, today time.Time, marks map[time.Time]dayMark, single bool) dateField {
	input := textinput.New()
	input.Placeholder = "15 to 19 feb, 23/12 a 03/01, 2027-02-15"
	if single {
		input.Placeholder = "31 mar, 31/03, 2027-03-31"
	}
	input.Focus()
	return dateField{prompt: prompt, input: input, picker: newPicker(today, marks, single), today: today, single: single}
}

// update handles a key and reports the days when enter takes a valid choice.
func (f dateField) update(msg tea.KeyPressMsg) (dateField, *dateChoice, tea.Cmd) {
	if msg.String() == "tab" {
		f.calendar = !f.calendar
		return f, nil, nil
	}
	if f.calendar {
		var took bool
		f.picker, took = f.picker.update(msg)
		return f, f.choiceIf(took, f.picker.start, f.picker.end), nil
	}
	if msg.String() == "enter" {
		from, to, err := f.read()
		return f, f.choiceIf(err == nil, from, to), nil
	}
	var cmd tea.Cmd
	f.input, cmd = f.input.Update(msg)
	return f, nil, cmd
}

// dateChoice is the day or days a field took.
type dateChoice struct {
	from, to time.Time
}

func (f dateField) choiceIf(ok bool, from, to time.Time) *dateChoice {
	if !ok {
		return nil
	}
	return &dateChoice{from: from, to: to}
}

// read reads the typed text; a single field refuses a range.
func (f dateField) read() (time.Time, time.Time, error) {
	from, to, err := intake.ReadRange(f.input.Value(), f.today)
	if err == nil && f.single && !from.Equal(to) {
		return from, to, fmt.Errorf("pick one day, not a range")
	}
	return from, to, err
}

func (f dateField) view() string {
	var b strings.Builder
	b.WriteString(f.prompt + "\n")
	if f.calendar {
		b.WriteString(f.picker.view() + "\n" + dimStyle.Render("arrows move · space marks first and last day · [ ] month · enter takes · tab types"))
		return b.String()
	}
	b.WriteString(f.input.View() + "\n" + f.reading() + "\n" + dimStyle.Render("enter takes · tab opens the calendar · esc cancels"))
	return b.String()
}

// reading says how the typed text reads, or why it doesn't, as it's typed.
func (f dateField) reading() string {
	if strings.TrimSpace(f.input.Value()) == "" {
		return ""
	}
	from, to, err := f.read()
	if err != nil {
		return errorStyle.Render(err.Error())
	}
	return describeRange(from, to)
}

// describeRange reads like "Mon 15/02/2027 to Fri 19/02/2027, 5 weekdays".
func describeRange(from, to time.Time) string {
	const layout = "Mon 02/01/2006"
	if from.Equal(to) {
		return from.Format(layout)
	}
	return fmt.Sprintf("%s to %s, %d weekdays", from.Format(layout), to.Format(layout), weekdays(from, to))
}

func weekdays(from, to time.Time) int {
	n := 0
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		if calendar.IsWeekday(day) {
			n++
		}
	}
	return n
}
