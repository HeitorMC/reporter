package tui

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/holidays"
	"github.com/HeitorMC/reporter/internal/intake"
	"github.com/HeitorMC/reporter/internal/report"
	"github.com/HeitorMC/reporter/internal/store"
)

// screen drives a Model the way the Bubble Tea program would, with every
// command run right away.
type screen struct {
	t       *testing.T
	model   tea.Model
	quit    bool
	reader  *scriptedReader
	fetcher *cannedFetcher
	written []string
	opened  []string
}

// cannedFetcher answers every place with the same holidays and records the
// places it was asked about.
type cannedFetcher struct {
	answer   holidays.Answer
	asked    []string
	noKey    bool
	progress io.Writer
}

// Fetch writes a research line to its progress writer, like the real agent.
func (f *cannedFetcher) Fetch(_ context.Context, _ int, state, city string) (holidays.Answer, error) {
	f.asked = append(f.asked, state+"/"+city)
	io.WriteString(f.progress, "  searching: feriados "+city+"\n")
	return f.answer, nil
}

// scriptedReader stands in for the model reader.
type scriptedReader struct {
	result intake.Result
	noKey  bool
	read   []string
}

func (r *scriptedReader) Read(_ context.Context, text string, _ []config.Worker, _ time.Time) (intake.Result, error) {
	r.read = append(r.read, text)
	return r.result, nil
}

var today = calendar.Date(2026, time.October, 7)

// newScreen opens the TUI in a temp folder holding files.
func newScreen(t *testing.T, files map[string]string) *screen {
	t.Helper()
	t.Chdir(t.TempDir())
	for name, content := range files {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := &screen{t: t, reader: &scriptedReader{}, fetcher: &cannedFetcher{}}
	m, err := New(Deps{Context: t.Context(), Files: store.InDir("."), Today: today, NewReader: s.newReader, NewFetcher: s.newFetcher,
		Model: "test-model", WritePDF: s.writePDF, Open: s.open, Now: func() time.Time { return today }})
	if err != nil {
		t.Fatal(err)
	}
	s.model = m
	return s
}

func (s *screen) newReader(model string) (intake.Reader, error) {
	if s.reader.noKey {
		return nil, errNoKey
	}
	s.reader.result.ReadBy = model
	return s.reader, nil
}

func (s *screen) newFetcher(_ string, progress io.Writer) (holidays.Fetcher, error) {
	if s.fetcher.noKey {
		return nil, errNoKey
	}
	s.fetcher.progress = progress
	return s.fetcher, nil
}

func (s *screen) writePDF(path string, _ report.Report, _ config.Config) error {
	s.written = append(s.written, path)
	return nil
}

func (s *screen) open(path string) error {
	s.opened = append(s.opened, path)
	return nil
}

type noKeyError struct{}

func (noKeyError) Error() string { return "OLLAMA_API_KEY is not set" }

var errNoKey = noKeyError{}

// press sends named keys ("enter", "tab", "space", "up") or single letters.
func (s *screen) press(keys ...string) *screen {
	for _, k := range keys {
		s.send(keyMsg(k))
	}
	return s
}

// typeText types text one character at a time.
func (s *screen) typeText(text string) *screen {
	for _, r := range text {
		s.send(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return s
}

var namedKeys = map[string]rune{"enter": tea.KeyEnter, "esc": tea.KeyEscape, "tab": tea.KeyTab, "space": tea.KeySpace,
	"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight, "pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown}

func keyMsg(k string) tea.KeyPressMsg {
	if code, ok := namedKeys[k]; ok {
		return tea.KeyPressMsg{Code: code}
	}
	return tea.KeyPressMsg{Code: []rune(k)[0], Text: k}
}

func (s *screen) send(msg tea.Msg) {
	if s.quit {
		s.t.Fatalf("sent %v after the TUI quit", msg)
	}
	var cmd tea.Cmd
	s.model, cmd = s.model.Update(msg)
	s.run(cmd)
}

// run runs cmd and sends its message back. A command that waits, like the
// cursor blink, is dropped.
func (s *screen) run(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	done := make(chan tea.Msg, 1)
	go func() { done <- cmd() }()
	select {
	case msg := <-done:
		s.handle(msg)
	case <-time.After(20 * time.Millisecond):
	}
}

func (s *screen) handle(msg tea.Msg) {
	switch msg := msg.(type) {
	case nil:
	case tea.QuitMsg:
		s.quit = true
	case tea.BatchMsg:
		for _, c := range msg {
			s.run(c)
		}
	default:
		s.send(msg)
	}
}

// view is the screen as text, without colors.
func (s *screen) view() string {
	return ansi.Strip(s.model.View().Content)
}

func (s *screen) sees(want ...string) {
	s.t.Helper()
	v := s.view()
	for _, w := range want {
		if !strings.Contains(v, w) {
			s.t.Errorf("screen is missing %q:\n%s", w, v)
		}
	}
}

func readFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

const kooickConfig = `title: Acme Software - Kooick
file_name: Kooick
workers:
  - name: Marina Costa
    state: BA
    city: Salvador
  - name: João Lima
    state: RN
    city: Natal
`
