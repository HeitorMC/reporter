package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
)

// runData runs a command that changes the data files, with paths into the
// copied testdata.
func (r *testRun) runData(args ...string) int {
	return r.app.Run(r.t.Context(), append(args, "--config", r.path("config.yml"), "--time-off", r.path("time_off.yml")))
}

func (r *testRun) read(name string) string {
	r.t.Helper()
	data, err := os.ReadFile(r.path(name))
	if err != nil {
		r.t.Fatal(err)
	}
	return string(data)
}

func TestInitCreatesAClientAndAsksFirst(t *testing.T) {
	r := newTestRun(t, true, "y")
	dir := filepath.Join(r.dir, "kooick")
	if code := r.app.Run(t.Context(), []string{"init", dir, "--title", "Acme Software - Kooick", "--file-name", "Kooick"}); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	cfgPath := filepath.Join(dir, "config.yml")
	if want := "Write " + cfgPath + "? [y/N] "; len(r.prompter.asked) != 1 || r.prompter.asked[0] != want {
		t.Errorf("asked %q, want %q", r.prompter.asked, want)
	}
	for _, want := range []string{`create ` + cfgPath + ` for "Acme Software - Kooick"`, "+ title: Acme Software - Kooick", "Saved " + cfgPath + "."} {
		if !strings.Contains(r.stdout.String(), want) {
			t.Errorf("stdout is missing %q:\n%s", want, r.stdout)
		}
	}
}

func TestNoLeavesTheFileAsItWas(t *testing.T) {
	r := newTestRun(t, true, "n")
	before := r.read("config.yml")
	if code := r.runData("worker", "add", "João Lima", "--state", "RN", "--city", "Natal"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	if got := r.read("config.yml"); got != before || !strings.Contains(r.stdout.String(), "Nothing written.") {
		t.Errorf("config.yml changed or no notice; stdout:\n%s", r.stdout)
	}
}

func TestWorkerAddEndAndList(t *testing.T) {
	r := newTestRun(t, false)
	if code := r.runData("worker", "add", "João Lima", "--state", "RN", "--city", "Natal", "--start", "2026-10-05", "-y"); code != 0 {
		t.Fatalf("add: exit %d, stderr %q", code, r.stderr)
	}
	if code := r.runData("worker", "leave", "João Lima", "2027-03-31", "-y"); code != 0 {
		t.Fatalf("end: exit %d, stderr %q", code, r.stderr)
	}
	r.stdout.Reset()
	if code := r.runData("worker", "list"); code != 0 {
		t.Fatalf("list: exit %d, stderr %q", code, r.stderr)
	}
	if want := "Diego Rocha   Cidade Exemplo  RS     -           -\nJoão Lima     Natal           RN     2026-10-05  2027-03-31\n"; !strings.Contains(r.stdout.String(), want) {
		t.Errorf("list is missing %q:\n%s", want, r.stdout)
	}
}

func TestOffAddListAndRemove(t *testing.T) {
	r := newTestRun(t, false)
	if code := r.runData("off", "add", "Ana Souza", "2026-10-13", "2026-10-16", "--label", "Vacation", "-y"); code != 0 {
		t.Fatalf("add: exit %d, stderr %q", code, r.stderr)
	}
	r.stdout.Reset()
	r.runData("off", "list")
	if want := "2  Ana Souza    Vacation  2026-10-13 to 2026-10-16"; !strings.Contains(r.stdout.String(), want) {
		t.Errorf("list is missing %q:\n%s", want, r.stdout)
	}
	if code := r.runData("off", "remove", "2", "-y"); code != 0 {
		t.Fatalf("remove: exit %d, stderr %q", code, r.stderr)
	}
	if strings.Contains(r.read("time_off.yml"), "Vacation") {
		t.Errorf("time_off.yml still has the removed entry:\n%s", r.read("time_off.yml"))
	}
}

func TestDataCommandErrors(t *testing.T) {
	tests := map[string]struct {
		args []string
		code int
		want string
	}{
		"no terminal":    {[]string{"worker", "add", "João", "--state", "RN", "--city", "Natal"}, 1, "can't ask before writing"},
		"unknown worker": {[]string{"off", "add", "Nobody", "2026-10-13", "-y"}, 1, `entry 2: worker "Nobody" not in config.yml`},
		"bad date":       {[]string{"off", "add", "Ana Souza", "13/10/2026", "-y"}, 2, `"13/10/2026" is not a YYYY-MM-DD date`},
		"bad number":     {[]string{"off", "remove", "two", "-y"}, 2, `entry "two" is not a number; see report off list`},
		"missing name":   {[]string{"worker", "leave", "-y"}, 2, "worker leave needs a worker name and the last day"},
		"bad verb":       {[]string{"worker", "fire", "Ana Souza"}, 2, `worker "fire" is not add, leave or list`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			r := newTestRun(t, false)
			if code := r.runData(tt.args...); code != tt.code || !strings.Contains(r.stderr.String(), tt.want) {
				t.Errorf("exit %d, stderr %q; want exit %d and %q", code, r.stderr, tt.code, tt.want)
			}
		})
	}
}

func TestReportNeedsAWorker(t *testing.T) {
	r := newTestRun(t, false)
	if err := os.WriteFile(r.path("config.yml"), []byte("title: T\nfile_name: T\nworkers: []\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.run("2026-09", "--dry-run")
	if want := `has no workers yet; add one with report worker add "<name>" --state <UF> --city <city>`; !strings.Contains(r.stderr.String(), want) {
		t.Errorf("stderr %q, want %q", r.stderr, want)
	}
}

func TestSubcommandHelp(t *testing.T) {
	for _, args := range [][]string{{"init", "-h"}, {"worker", "add", "-h"}, {"off", "list", "-h"}, {"worker", "help"}} {
		r := newTestRun(t, false)
		if code := r.app.Run(t.Context(), args); code != 0 || !strings.HasPrefix(r.stdout.String(), "Usage: report ") {
			t.Errorf("%q: exit %d, stdout %q", args, code, r.stdout)
		}
	}
}

func TestNoArgumentsInATerminalOpensTheTUI(t *testing.T) {
	r := newTestRun(t, true)
	t.Chdir(r.dir)
	// 02:00 UTC on 1 October is still 30 September in São Paulo.
	r.app.Now = fixedClock(time.Date(2026, time.October, 1, 2, 0, 0, 0, time.UTC))
	if code := r.app.Run(t.Context(), nil); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	if len(r.tuiRuns) != 1 {
		t.Fatalf("TUI opened %d times", len(r.tuiRuns))
	}
	deps := r.tuiRuns[0]
	if deps.Files.Config != "config.yml" || !deps.Today.Equal(calendar.Date(2026, time.September, 30)) || deps.Model != DefaultModel {
		t.Errorf("deps = %+v", deps)
	}
}

func TestNoArgumentsWithoutATerminalKeepsTheReport(t *testing.T) {
	r := newTestRun(t, false)
	t.Chdir(r.dir)
	r.app.Run(t.Context(), nil)
	if len(r.tuiRuns) != 0 || !strings.Contains(r.stderr.String(), "stdin is not a terminal") {
		t.Errorf("TUI runs %d, stderr %q", len(r.tuiRuns), r.stderr)
	}
}

func TestMCPServesTheGivenFolder(t *testing.T) {
	r := newTestRun(t, false)
	if code := r.app.Run(t.Context(), []string{"mcp", "--dir", r.dir}); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, r.stderr)
	}
	r.app.Run(t.Context(), []string{"mcp"})
	if len(r.mcpDirs) != 2 || r.mcpDirs[0] != r.dir || r.mcpDirs[1] != "." {
		t.Errorf("served %q", r.mcpDirs)
	}
	if code := r.app.Run(t.Context(), []string{"mcp", "extra"}); code != 2 || !strings.Contains(r.stderr.String(), "mcp needs only --dir") {
		t.Errorf("exit %d, stderr %q", code, r.stderr)
	}
}
