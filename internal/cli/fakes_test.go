package cli

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/holidays"
	"github.com/HeitorMC/reporter/internal/intake"
	"github.com/HeitorMC/reporter/internal/report"
	"github.com/HeitorMC/reporter/internal/tui"
)

// scriptedPrompter answers questions from a list, in order, and records them.
type scriptedPrompter struct {
	answers []string
	asked   []string
}

func (p *scriptedPrompter) Ask(question string) (string, error) {
	p.asked = append(p.asked, question)
	if len(p.answers) == 0 {
		return "", errNoAnswer
	}
	answer := p.answers[0]
	p.answers = p.answers[1:]
	return answer, nil
}

// recordingEditor records each file it was asked to open and can change it,
// like a person editing it would.
type recordingEditor struct {
	opened []string
	change func(path string)
}

func (e *recordingEditor) edit(path string) error {
	e.opened = append(e.opened, path)
	if e.change != nil {
		e.change(path)
	}
	return nil
}

// recordingPDFWriter records the reports it was asked to write.
type recordingPDFWriter struct {
	paths   []string
	reports []report.Report
}

func (w *recordingPDFWriter) write(path string, r report.Report, _ config.Config) error {
	w.paths = append(w.paths, path)
	w.reports = append(w.reports, r)
	return nil
}

// recordingOpener records the files it was asked to show.
type recordingOpener struct {
	opened []string
}

func (o *recordingOpener) open(path string) error {
	o.opened = append(o.opened, path)
	return nil
}

// scriptedFetcher returns canned candidates per "STATE/City" and records the
// places it was asked about. failOn makes one place fail.
type scriptedFetcher struct {
	byPlace map[string][]holidays.Candidate
	asked   []string
	failOn  string
	model   string
}

func (f *scriptedFetcher) Fetch(_ context.Context, _ int, state, city string) (holidays.Answer, error) {
	key := state + "/" + city
	f.asked = append(f.asked, key)
	if key == f.failOn {
		return holidays.Answer{}, errors.New("the model didn't answer")
	}
	var answer holidays.Answer
	for _, c := range f.byPlace[key] {
		answer.Entries = append(answer.Entries, holidays.Entry{Normalized: c})
	}
	return answer, nil
}

// scriptedReader stands in for the model reader: it returns result and
// records the texts it was asked to read. noKey makes NewReader fail the way
// it does without OLLAMA_API_KEY.
type scriptedReader struct {
	result intake.Result
	read   []string
	noKey  bool
}

func (r *scriptedReader) Read(_ context.Context, text string, _ []config.Worker, _ time.Time) (intake.Result, error) {
	r.read = append(r.read, text)
	return r.result, nil
}

func fixedClock(t time.Time) func() time.Time {
	return func() time.Time { return t }
}

// testRun holds an App wired to fakes, running in a copy of testdata.
type testRun struct {
	t        *testing.T
	app      App
	dir      string
	stdout   *strings.Builder
	stderr   *strings.Builder
	prompter *scriptedPrompter
	editor   *recordingEditor
	pdf      *recordingPDFWriter
	opener   *recordingOpener
	fetcher  *scriptedFetcher
	reader   *scriptedReader
	tuiRuns  []tui.Deps
	mcpDirs  []string
}

func newTestRun(t *testing.T, interactive bool, answers ...string) *testRun {
	t.Helper()
	r := &testRun{t: t, dir: copyTestdata(t), stdout: &strings.Builder{}, stderr: &strings.Builder{},
		prompter: &scriptedPrompter{answers: answers}, editor: &recordingEditor{}, pdf: &recordingPDFWriter{}, opener: &recordingOpener{}, fetcher: &scriptedFetcher{}, reader: &scriptedReader{}}
	r.app = App{Stdout: r.stdout, Stderr: r.stderr, Now: fixedClock(time.Date(2026, time.September, 30, 12, 0, 0, 0, time.UTC)),
		Prompter: r.prompter, Interactive: interactive, Edit: r.editor.edit, WritePDF: r.pdf.write, Open: r.opener.open, NewFetcher: r.newFetcher, NewReader: r.newReader, TUI: r.runTUI, MCP: r.runMCP}
	return r
}

func (r *testRun) newFetcher(model string, _ io.Writer) (holidays.Fetcher, error) {
	r.fetcher.model = model
	return r.fetcher, nil
}

func (r *testRun) newReader(model string) (intake.Reader, error) {
	if r.reader.noKey {
		return nil, errNoAPIKey
	}
	r.reader.result.ReadBy = model
	return r.reader, nil
}

// runTUI records how the TUI would have been opened.
func (r *testRun) runTUI(deps tui.Deps) error {
	r.tuiRuns = append(r.tuiRuns, deps)
	return nil
}

// runMCP records which folder the server would have served.
func (r *testRun) runMCP(_ context.Context, dir string) error {
	r.mcpDirs = append(r.mcpDirs, dir)
	return nil
}

// run runs the app with paths pointing into the copied testdata.
func (r *testRun) run(args ...string) int {
	paths := []string{"--config", r.path("config.yml"), "--time-off", r.path("time_off.yml"),
		"--holidays-dir", r.path("holidays"), "--out", r.dir}
	return r.app.Run(r.t.Context(), append(args, paths...))
}

func (r *testRun) path(name string) string {
	return filepath.Join(r.dir, name)
}

func copyTestdata(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata")); err != nil {
		t.Fatal(err)
	}
	return dir
}
