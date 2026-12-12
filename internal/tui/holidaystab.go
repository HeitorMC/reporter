package tui

import (
	"fmt"
	"io"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/holidays"
	"github.com/HeitorMC/reporter/internal/store"
)

// holidaysView is one year's state and city holidays, for the places the
// team lives in.
type holidaysView struct {
	year    int
	file    holidays.File
	places  []holidays.Place
	entries []placedHoliday
	err     error
}

// placedHoliday is one holiday with the place it belongs to, one row of
// the list.
type placedHoliday struct {
	place   holidays.Place
	holiday holidays.Holiday
}

func (v holidaysView) load(dir string, workers []config.Worker) holidaysView {
	v.file, v.err = holidays.LoadOrNew(dir, v.year)
	v.places = holidays.PlacesToFetch(workers, holidays.File{}, true)
	v.entries = nil
	for _, p := range v.places {
		for _, h := range v.file.For(p.State, p.City) {
			v.entries = append(v.entries, placedHoliday{place: p, holiday: h})
		}
	}
	return v
}

func (v holidaysView) missing() []holidays.Place {
	var todo []holidays.Place
	for _, p := range v.places {
		if !v.file.Has(p.State, p.City) {
			todo = append(todo, p)
		}
	}
	return todo
}

func (m Model) holidaysList() string {
	v := m.holidays
	if v.err != nil {
		return errorStyle.Render(v.err.Error())
	}
	var b strings.Builder
	fmt.Fprintf(&b, "State and city holidays in %d\n", v.year)
	row := 0
	for _, p := range v.places {
		fmt.Fprintf(&b, "\n%s, %s\n", p.City, p.State)
		if !v.file.Has(p.State, p.City) {
			b.WriteString("    not fetched yet\n")
		}
		for _, e := range v.entries {
			if e.place == p {
				fmt.Fprintf(&b, "%s%s  %s  %s\n", rowMarker(row == m.cursor), e.holiday.Date.Format("02/01"), e.holiday.Name, dimStyle.Render(e.holiday.Source))
				row++
			}
		}
	}
	return b.String()
}

func (m Model) holidaysKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "f":
		m.dialog = newFetchDialog(m.deps, m.holidays)
	case "[", "]":
		m.holidays.year += map[string]int{"[": -1, "]": 1}[key]
		m.holidays, m.cursor = m.holidays.load(m.deps.Files.HolidaysDir, m.cfg.Workers), 0
	case "d":
		return m, m.removeHoliday()
	case "o":
		return m, m.openSource()
	}
	return m, nil
}

func (m Model) selectedHoliday() (placedHoliday, bool) {
	if m.cursor >= len(m.holidays.entries) {
		return placedHoliday{}, false
	}
	return m.holidays.entries[m.cursor], true
}

func (m Model) removeHoliday() tea.Cmd {
	e, ok := m.selectedHoliday()
	if !ok {
		return nil
	}
	files := m.deps.Files
	return propose("", func() (store.Change, error) { return files.RemoveHoliday(e.place.State, e.place.City, e.holiday.Date) })
}

func (m Model) openSource() tea.Cmd {
	e, ok := m.selectedHoliday()
	if !ok {
		return nil
	}
	open := m.deps.Open
	return func() tea.Msg {
		if err := open(e.holiday.Source); err != nil {
			return statusMsg{text: err.Error(), failed: true}
		}
		return statusMsg{text: "Opened " + e.holiday.Source}
	}
}

// fetchDialog asks before spending the key, then runs the fetch for the
// places the year's file doesn't have yet.
type fetchDialog struct {
	deps    Deps
	year    int
	file    holidays.File
	todo    []holidays.Place
	running bool
	log     string
}

// fetchedMsg is the end of a fetch: what it printed and how it ended.
type fetchedMsg struct {
	log   string
	saved int
	err   error
}

func newFetchDialog(deps Deps, v holidaysView) fetchDialog {
	return fetchDialog{deps: deps, year: v.year, file: v.file, todo: v.missing()}
}

func (d fetchDialog) update(msg tea.Msg) (dialog, tea.Cmd) {
	switch msg := msg.(type) {
	case fetchedMsg:
		return d.finished(msg)
	case tea.KeyPressMsg:
		return d.key(msg.String())
	}
	return d, nil
}

func (d fetchDialog) key(key string) (dialog, tea.Cmd) {
	switch {
	case d.running:
		return d, nil
	case key == "y" && len(d.todo) > 0 && d.log == "":
		d.running = true
		return d, d.fetch()
	case key == "n", key == "esc", key == "enter":
		return nil, func() tea.Msg { return reloadMsg{} }
	}
	return d, nil
}

func (d fetchDialog) fetch() tea.Cmd {
	deps, file, todo := d.deps, d.file, d.todo
	return func() tea.Msg {
		// The agent's research lines would flood the screen; the summary per
		// place comes from the updater.
		var log strings.Builder
		fetcher, err := deps.NewFetcher(deps.Model, io.Discard)
		if err != nil {
			return fetchedMsg{err: err}
		}
		u := holidays.Updater{Fetcher: fetcher, Dir: deps.Files.HolidaysDir, Out: &log, Now: deps.Now, Model: deps.Model}
		saved, err := u.Run(deps.Context, file, todo)
		return fetchedMsg{log: log.String(), saved: saved, err: err}
	}
}

func (d fetchDialog) finished(msg fetchedMsg) (dialog, tea.Cmd) {
	d.running, d.log = false, msg.log
	switch {
	case msg.err != nil:
		d.log += errorStyle.Render(msg.err.Error()) + "\n"
	case msg.saved == 0:
		d.log += "Nothing saved.\n"
	default:
		d.log += fmt.Sprintf("Wrote %s. Check every entry against its source before building a report.\n", holidays.Path(d.deps.Files.HolidaysDir, d.year))
	}
	return d, nil
}

func (d fetchDialog) view() string {
	switch {
	case d.log != "":
		return d.log + dimStyle.Render("enter closes")
	case d.running:
		return fmt.Sprintf("Fetching with %s. It takes about a minute per place.", d.deps.Model)
	case len(d.todo) == 0:
		return fmt.Sprintf("Every place is already in %d's file. Remove a holiday with d, or edit the file to fetch a place again.\n", d.year) + dimStyle.Render("enter closes")
	}
	return fmt.Sprintf("Fetch the %d holidays of %s with %s?\nIt uses your Ollama key and takes about a minute per place.\n%s",
		d.year, placeNames(d.todo), d.deps.Model, dimStyle.Render("y fetches · n cancels"))
}

func placeNames(places []holidays.Place) string {
	names := make([]string, len(places))
	for i, p := range places {
		names[i] = p.City + " " + p.State
	}
	return strings.Join(names, ", ")
}

// reloadMsg asks the model to read the files again.
type reloadMsg struct{}
