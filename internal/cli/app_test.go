package cli

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
)

func TestDryRunPrintsTheReportAndWritesNothing(t *testing.T) {
	r := newTestRun(t, true)
	if code := r.run("2026-09", "--dry-run"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	for _, want := range []string{"September 2026", "│ Diego Rocha  │          19 │          152 │", "Nossa Senhora da Graça (08/sep)"} {
		if !strings.Contains(r.stdout.String(), want) {
			t.Errorf("stdout is missing %q:\n%s", want, r.stdout)
		}
	}
	if len(r.prompter.asked) != 0 || len(r.pdf.paths) != 0 {
		t.Errorf("asked %q and wrote %q, want neither", r.prompter.asked, r.pdf.paths)
	}
}

func TestCurrentMonthIsReadInTheConfigTimeZone(t *testing.T) {
	r := newTestRun(t, false)
	// 02:00 UTC on 1 October is still 30 September in São Paulo.
	r.app.Now = fixedClock(time.Date(2026, time.October, 1, 2, 0, 0, 0, time.UTC))
	if code := r.run("--dry-run"); code != 0 || !strings.Contains(r.stdout.String(), "September 2026") {
		t.Errorf("exit %d, want September 2026 in:\n%s", code, r.stdout)
	}
}

func TestYesWritesWithoutAsking(t *testing.T) {
	r := newTestRun(t, false)
	if code := r.run("2026-09", "-y"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	want := filepath.Join(r.dir, "2026-09_Globex.pdf")
	if !slices.Equal(r.pdf.paths, []string{want}) || !strings.Contains(r.stdout.String(), "Wrote "+want+".") {
		t.Errorf("wrote %q, stdout %q; want %s", r.pdf.paths, r.stdout, want)
	}
}

func TestOpenShowsTheWrittenPDF(t *testing.T) {
	r := newTestRun(t, false)
	if code := r.run("2026-09", "-y", "--open"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	if want := []string{filepath.Join(r.dir, "2026-09_Globex.pdf")}; !slices.Equal(r.opener.opened, want) {
		t.Errorf("opened %q, want %q", r.opener.opened, want)
	}
}

func TestOpenIsSkippedWhenNothingIsWritten(t *testing.T) {
	r := newTestRun(t, false)
	if code := r.run("2026-09", "--dry-run", "--open"); code != 0 || len(r.opener.opened) != 0 {
		t.Errorf("exit %d, opened %q, want nothing opened", code, r.opener.opened)
	}
}

func TestNewOpenerReportsAFailedCommand(t *testing.T) {
	if err := NewOpener("true")("x.pdf"); err != nil {
		t.Errorf("true: error = %v", err)
	}
	if err := NewOpener("false")("x.pdf"); err == nil || !strings.HasPrefix(err.Error(), "false x.pdf: ") {
		t.Errorf("false: error = %v, want it to name the command and file", err)
	}
}

func TestConfirmPromptAnswers(t *testing.T) {
	tests := map[string]struct {
		answers []string
		writes  int
		output  string
	}{
		"enter writes":       {[]string{""}, 1, "Wrote "},
		"n writes nothing":   {[]string{"n"}, 0, "Nothing written."},
		"unknown asks again": {[]string{"maybe", "y"}, 1, "Answer y to write the PDF, n to quit, or e to edit the time off file."},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			r := newTestRun(t, true, tt.answers...)
			if code := r.run("2026-09"); code != 0 {
				t.Fatalf("exit %d, stderr %q", code, r.stderr)
			}
			if len(r.pdf.paths) != tt.writes || !strings.Contains(r.stdout.String(), tt.output) {
				t.Errorf("wrote %d, stdout missing %q:\n%s", len(r.pdf.paths), tt.output, r.stdout)
			}
		})
	}
}

func TestEditReloadsTimeOffBeforeWriting(t *testing.T) {
	r := newTestRun(t, true, "e", "y")
	r.editor.change = func(path string) {
		appendFile(t, path, "  - {worker: Ana Souza, date: 2026-09-10}\n")
	}
	if code := r.run("2026-09"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	if !slices.Equal(r.editor.opened, []string{r.path("time_off.yml")}) {
		t.Errorf("editor opened %q, want time_off.yml", r.editor.opened)
	}
	if ana := r.pdf.reports[0].Worked[0]; ana.Name != "Ana Souza" || ana.Days != 20 {
		t.Errorf("written report has %+v, want Ana Souza with 20 days after the edit", ana)
	}
}

func TestWithoutATerminalItNeedsYesOrDryRun(t *testing.T) {
	r := newTestRun(t, false)
	if code := r.run("2026-09"); code != 1 || !strings.Contains(r.stderr.String(), errNeedsTerminal.Error()) {
		t.Errorf("exit %d, stderr %q", code, r.stderr)
	}
}

func TestPontosAreAskedAndSaved(t *testing.T) {
	r := newTestRun(t, true, "y", "n", "y")
	if code := r.run("2026-12"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	wantQuestion := "Véspera de Natal (24/12/2026) is a ponto facultativo. Did the team take it off? [y/n] "
	if r.prompter.asked[0] != wantQuestion {
		t.Errorf("first question = %q, want %q", r.prompter.asked[0], wantQuestion)
	}
	saved := readFile(t, r.path("time_off.yml"))
	if !strings.Contains(saved, "2026-12-24: off") || !strings.Contains(saved, "2026-12-31: worked") ||
		!strings.HasPrefix(saved, "# Days off that no calendar can predict.") {
		t.Errorf("time_off.yml =\n%s\nwant both answers and the comment kept", saved)
	}
	if got := r.pdf.reports[0].Off[0].Reasons; !slices.Contains(got, "Véspera de Natal (24/dec)") {
		t.Errorf("Ana's reasons = %q, want 24/dec off", got)
	}
}

func TestPontosAreNotAskedWithoutATerminal(t *testing.T) {
	for _, args := range [][]string{{"2026-12", "--dry-run"}, {"2026-12", "-y"}} {
		r := newTestRun(t, true)
		r.app.Interactive = args[1] == "--dry-run"
		if code := r.run(args...); code != 1 || !strings.Contains(r.stderr.String(), "no answer yet for ponto facultativo Véspera de Natal (24/dec)") {
			t.Errorf("%v: exit %d, stderr %q", args, code, r.stderr)
		}
		if len(r.prompter.asked) != 0 {
			t.Errorf("%v: asked %q, want no questions", args, r.prompter.asked)
		}
	}
}

func TestMissingHolidaysFileIsAWarning(t *testing.T) {
	r := newTestRun(t, false)
	if err := os.RemoveAll(r.path("holidays")); err != nil {
		t.Fatal(err)
	}
	if code := r.run("2026-09", "--dry-run"); code != 0 || !strings.Contains(r.stdout.String(), "Warning: "+r.path("holidays/2026.yml")+" not found") {
		t.Errorf("exit %d, stdout:\n%s", code, r.stdout)
	}
}

func TestInputEndingStopsTheRun(t *testing.T) {
	r := newTestRun(t, true)
	if code := r.run("2026-09"); code != 1 || !strings.Contains(r.stderr.String(), errNoAnswer.Error()) {
		t.Errorf("exit %d, stderr %q", code, r.stderr)
	}
}

func TestHelpAndUsageErrors(t *testing.T) {
	r := newTestRun(t, false)
	if code := r.app.Run(t.Context(), []string{"-h"}); code != 0 || !strings.HasPrefix(r.stdout.String(), "Usage: report") {
		t.Errorf("-h: exit %d, stdout %q", code, r.stdout)
	}
	if code := r.app.Run(t.Context(), []string{"--nope"}); code != 2 || !strings.Contains(r.stderr.String(), "Run report -h for help.") {
		t.Errorf("--nope: exit %d, stderr %q", code, r.stderr)
	}
}

func TestParseArgs(t *testing.T) {
	o, err := parseArgs([]string{"--dry-run", "2026-09", "--out", "pdfs"})
	if err != nil || !o.dryRun || o.outDir != "pdfs" || !o.month.Equal(calendar.Date(2026, time.September, 1)) {
		t.Errorf("parseArgs = %+v, %v", o, err)
	}
	defaults, _ := parseArgs(nil)
	if defaults.configPath != "config.yml" || defaults.timeOffPath != "time_off.yml" || defaults.holidaysDir != "holidays" || defaults.outDir != "." {
		t.Errorf("defaults = %+v", defaults)
	}
	errorsWant := map[string][]string{
		`month "2026-9" is not YYYY-MM, like 2026-09`:                        {"2026-9"},
		`got 2 months ["2026-09" "2026-10"]; want at most one, like 2026-09`: {"2026-09", "2026-10"},
	}
	for want, args := range errorsWant {
		if _, err := parseArgs(args); err == nil || err.Error() != want {
			t.Errorf("parseArgs(%q) error = %v, want %q", args, err, want)
		}
	}
}

func TestLinePrompter(t *testing.T) {
	var out strings.Builder
	p := NewLinePrompter(strings.NewReader("yes\r\nlast"), &out)
	first, err1 := p.Ask("A? ")
	second, err2 := p.Ask("B? ")
	_, err3 := p.Ask("C? ")
	if first != "yes" || second != "last" || err1 != nil || err2 != nil || !errors.Is(err3, errNoAnswer) || out.String() != "A? B? C? " {
		t.Errorf("answers %q %q, errors %v %v %v, out %q", first, second, err1, err2, err3, out.String())
	}
}

func TestNewEditorRunsTheCommandWithItsArguments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "touched")
	if err := NewEditor("touch -c")(path); err != nil {
		t.Fatal(err)
	}
	if err := NewEditor("false")(path); err == nil || !strings.Contains(err.Error(), `editor "false"`) {
		t.Errorf("error = %v, want one naming the editor", err)
	}
}

func appendFile(t *testing.T, path, content string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(content); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}
