package tui

import (
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
)

func TestPickerMarksARangeInEitherOrder(t *testing.T) {
	p := newPicker(today, nil, false)
	p = p.mark()
	p = p.moveTo(today.AddDate(0, 0, -3)).mark()
	p, took := p.take()
	if !took || !p.start.Equal(today.AddDate(0, 0, -3)) || !p.end.Equal(today) {
		t.Errorf("start %s end %s took %v", p.start, p.end, took)
	}
}

func TestPickerThirdMarkStartsOver(t *testing.T) {
	p := newPicker(today, nil, false).mark()
	p = p.moveTo(today.AddDate(0, 0, 2)).mark()
	p = p.moveTo(today.AddDate(0, 0, 5)).mark()
	if !p.start.Equal(today.AddDate(0, 0, 5)) || !p.end.IsZero() {
		t.Errorf("start %s end %s", p.start, p.end)
	}
}

func TestPickerTakesTheCursorWhenNothingIsMarked(t *testing.T) {
	p, took := newPicker(today, nil, true).take()
	if !took || !p.start.Equal(today) || !p.end.Equal(today) {
		t.Errorf("start %s end %s", p.start, p.end)
	}
}

func TestPickerMovesAcrossMonths(t *testing.T) {
	p := newPicker(calendar.Date(2026, time.October, 31), nil, false)
	p, _ = p.update(keyMsg("right"))
	if !p.month.Equal(calendar.Date(2026, time.November, 1)) {
		t.Errorf("month %s", p.month)
	}
	p, _ = p.update(keyMsg("pgup"))
	if !p.cursor.Equal(calendar.Date(2026, time.October, 1)) {
		t.Errorf("cursor %s", p.cursor)
	}
}

func TestDescribeRange(t *testing.T) {
	if got := describeRange(today, today); got != "Wed 07/10/2026" {
		t.Errorf("one day = %q", got)
	}
	if got := describeRange(calendar.Date(2026, time.December, 23), calendar.Date(2027, time.January, 3)); got != "Wed 23/12/2026 to Sun 03/01/2027, 8 weekdays" {
		t.Errorf("range = %q", got)
	}
}
