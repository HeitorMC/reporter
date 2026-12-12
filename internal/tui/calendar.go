package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/HeitorMC/reporter/internal/calendar"
)

// dayMark is what the calendar knows about a day besides its date.
type dayMark struct {
	name string
	kind markKind
}

type markKind int

const (
	markHoliday markKind = iota + 1
	markPonto
	markTimeOff
)

// markSymbols follow the day number, so a mark shows without color too.
var markSymbols = map[markKind]string{markHoliday: "*", markPonto: "°", markTimeOff: "•"}

// picker is the month grid: arrows move, space marks the first and the last
// day, enter takes them. single pickers take one day.
type picker struct {
	month  time.Time
	cursor time.Time
	start  time.Time
	end    time.Time
	marks  map[time.Time]dayMark
	single bool
}

func newPicker(around time.Time, marks map[time.Time]dayMark, single bool) picker {
	return picker{month: firstOfMonth(around), cursor: around, marks: marks, single: single}
}

func firstOfMonth(day time.Time) time.Time {
	return calendar.Date(day.Year(), day.Month(), 1)
}

// pickerKeys are the moves the grid knows, in days.
var pickerKeys = map[string]int{"left": -1, "right": 1, "up": -7, "down": 7}

// update moves or marks, and reports whether enter took a choice.
func (p picker) update(msg tea.KeyPressMsg) (picker, bool) {
	if days, ok := pickerKeys[msg.String()]; ok {
		return p.moveTo(p.cursor.AddDate(0, 0, days)), false
	}
	switch msg.String() {
	case "pgup", "[":
		return p.moveTo(p.cursor.AddDate(0, -1, 0)), false
	case "pgdown", "]":
		return p.moveTo(p.cursor.AddDate(0, 1, 0)), false
	case "space":
		return p.mark(), false
	case "enter":
		return p.take()
	}
	return p, false
}

func (p picker) moveTo(day time.Time) picker {
	p.cursor, p.month = day, firstOfMonth(day)
	return p
}

// mark sets the first day, then the last; a third press starts over.
func (p picker) mark() picker {
	switch {
	case p.single || p.start.IsZero() || !p.end.IsZero():
		p.start, p.end = p.cursor, time.Time{}
	case p.cursor.Before(p.start):
		p.start, p.end = p.cursor, p.start
	default:
		p.end = p.cursor
	}
	return p
}

// take returns the marked days, or the day under the cursor when nothing is
// marked.
func (p picker) take() (picker, bool) {
	if p.start.IsZero() {
		p.start = p.cursor
	}
	if p.end.IsZero() {
		p.end = p.start
	}
	return p, true
}

func (p picker) selected(day time.Time) bool {
	end := p.end
	if end.IsZero() {
		end = p.start
	}
	return !p.start.IsZero() && !day.Before(p.start) && !day.After(end)
}

func (p picker) view() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n%s\n", titleStyle.Render(p.month.Format("January 2006")), " Mo  Tu  We  Th  Fr  Sa  Su")
	day := p.month.AddDate(0, 0, -mondayOffset(p.month))
	for range 6 {
		for range 7 {
			b.WriteString(p.cell(day))
			day = day.AddDate(0, 0, 1)
		}
		b.WriteString("\n")
		if day.Month() != p.month.Month() {
			break
		}
	}
	b.WriteString(p.legend())
	return b.String()
}

func mondayOffset(day time.Time) int {
	return (int(day.Weekday()) + 6) % 7
}

// cell is four columns: a space, the day, and its mark. The cursor puts
// brackets around the day instead, so it reads without color.
func (p picker) cell(day time.Time) string {
	if day.Month() != p.month.Month() {
		return "    "
	}
	left, right := " ", symbolFor(p.marks[day])
	if day.Equal(p.cursor) {
		left, right = "[", "]"
	}
	return styleFor(p, day).Render(fmt.Sprintf("%s%2d%s", left, day.Day(), right))
}

func symbolFor(m dayMark) string {
	if s, ok := markSymbols[m.kind]; ok {
		return s
	}
	return " "
}

func styleFor(p picker, day time.Time) lipgloss.Style {
	switch {
	case p.selected(day):
		return selectedStyle
	case p.marks[day].kind == markHoliday:
		return holidayStyle
	case p.marks[day].kind == markPonto:
		return pontoStyle
	case !calendar.IsWeekday(day):
		return dimStyle
	}
	return lipgloss.NewStyle()
}

// legend names the mark under the cursor, and says what the symbols mean.
func (p picker) legend() string {
	under := ""
	if m, ok := p.marks[p.cursor]; ok {
		under = fmt.Sprintf("%s %s\n", p.cursor.Format("02/01"), m.name)
	}
	return under + dimStyle.Render("* holiday  ° ponto facultativo  • already off")
}
