package cli

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/intake"
)

func TestIntakeAddsWorkersAndTheirTimeOff(t *testing.T) {
	r := newTestRun(t, true, "y", "y")
	if code := r.runData("intake", "Marina Costa from Salvador BA. Marina off 15 to 19 oct"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	if !strings.Contains(r.read("config.yml"), "name: Marina Costa") || !strings.Contains(r.read("time_off.yml"), "from: 2026-10-15") {
		t.Errorf("files:\n%s\n%s", r.read("config.yml"), r.read("time_off.yml"))
	}
	want := []string{"Write " + r.path("config.yml") + "? [y/N] ", "Write " + r.path("time_off.yml") + "? [y/N] "}
	if !slices.Equal(r.prompter.asked, want) {
		t.Errorf("asked %q, want %q", r.prompter.asked, want)
	}
	if len(r.reader.read) != 0 {
		t.Errorf("the model was asked %q; the grammar should have read it", r.reader.read)
	}
}

func TestIntakeStopsWhenTheNewWorkersArentSaved(t *testing.T) {
	r := newTestRun(t, true, "n")
	before := r.read("time_off.yml")
	if code := r.runData("intake", "Marina Costa from Salvador BA. Marina off 15 to 19 oct"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	if len(r.prompter.asked) != 1 || r.read("time_off.yml") != before {
		t.Errorf("asked %q; time off changed: %v", r.prompter.asked, r.read("time_off.yml") != before)
	}
}

func TestIntakeDryRunWritesNothing(t *testing.T) {
	r := newTestRun(t, false)
	before := r.read("time_off.yml")
	if code := r.runData("intake", "ana off 15 to 19 oct", "--dry-run"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	if !strings.Contains(r.stdout.String(), `add PTO for "Ana Souza": 15/10/2026 to 19/10/2026`) || r.read("time_off.yml") != before {
		t.Errorf("stdout:\n%s", r.stdout)
	}
}

func TestIntakeWithoutAKeyShowsWhatItCouldntRead(t *testing.T) {
	r := newTestRun(t, false)
	r.reader.noKey = true
	code := r.runData("intake", "blah blah", "-y")
	if code != 1 || !strings.Contains(r.stdout.String(), `"blah blah": not understood`) || !strings.Contains(r.stderr.String(), "set OLLAMA_API_KEY") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, r.stdout, r.stderr)
	}
}

func TestIntakeAsksTheModelWhenTheGrammarGetsStuck(t *testing.T) {
	r := newTestRun(t, false)
	r.reader.result = intake.Result{TimeOff: []config.TimeOffEntry{{Worker: "Ana Souza", From: calendar.Date(2026, time.October, 2), To: calendar.Date(2026, time.October, 2), Label: "PTO"}}}
	if code := r.runData("intake", "ana is out the friday after next", "-y", "--model", "test-model"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	out := r.stdout.String()
	for _, want := range []string{"The grammar couldn't read:", "Asking test-model to read it.", "Read by test-model. Check every line before saying yes.", "Saved "} {
		if !strings.Contains(out, want) {
			t.Errorf("stdout is missing %q:\n%s", want, out)
		}
	}
	if !strings.Contains(r.read("time_off.yml"), "date: 2026-10-02") {
		t.Errorf("time_off.yml:\n%s", r.read("time_off.yml"))
	}
}

func TestIntakeNeedsText(t *testing.T) {
	r := newTestRun(t, false)
	if code := r.runData("intake"); code != 2 || !strings.Contains(r.stderr.String(), "intake needs some text") {
		t.Errorf("exit %d, stderr %q", code, r.stderr)
	}
}
