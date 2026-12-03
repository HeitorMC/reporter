package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"reporter/internal/config"
	"reporter/internal/report"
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

func fixedClock(t time.Time) func() time.Time {
	return func() time.Time { return t }
}

// testRun holds an App wired to fakes, running in a copy of testdata.
type testRun struct {
	app      App
	dir      string
	stdout   *strings.Builder
	stderr   *strings.Builder
	prompter *scriptedPrompter
	editor   *recordingEditor
	pdf      *recordingPDFWriter
	opener   *recordingOpener
}

func newTestRun(t *testing.T, interactive bool, answers ...string) *testRun {
	t.Helper()
	r := &testRun{dir: copyTestdata(t), stdout: &strings.Builder{}, stderr: &strings.Builder{},
		prompter: &scriptedPrompter{answers: answers}, editor: &recordingEditor{}, pdf: &recordingPDFWriter{}, opener: &recordingOpener{}}
	r.app = App{Stdout: r.stdout, Stderr: r.stderr, Now: fixedClock(time.Date(2026, time.September, 30, 12, 0, 0, 0, time.UTC)),
		Prompter: r.prompter, Interactive: interactive, Edit: r.editor.edit, WritePDF: r.pdf.write, Open: r.opener.open}
	return r
}

// run runs the app with paths pointing into the copied testdata.
func (r *testRun) run(args ...string) int {
	paths := []string{"--config", r.path("config.yml"), "--time-off", r.path("time_off.yml"),
		"--holidays-dir", r.path("holidays"), "--out", r.dir}
	return r.app.Run(append(args, paths...))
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
