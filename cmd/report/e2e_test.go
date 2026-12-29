//go:build e2e

// End-to-end tests: they build the real binary and run it in a temporary copy
// of the CLI fixtures, with made-up workers. Run them with make e2e.
package main

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var binary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "report-e2e")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	binary = filepath.Join(dir, "report")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "go build: %v\n%s", err, out)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func TestE2EDryRunMatchesSeptember(t *testing.T) {
	got := runReport(t, workspace(t), "", "2026-09", "--dry-run")
	want, err := os.ReadFile(filepath.Join("testdata", "september-dry-run.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if got.code != 0 || got.stdout != string(want) {
		t.Errorf("exit %d, stderr %q, stdout:\n%s\nwant:\n%s", got.code, got.stderr, got.stdout, want)
	}
}

func TestE2EWritesTheSeptemberPDF(t *testing.T) {
	dir := workspace(t)
	got := runReport(t, dir, "", "2026-09", "-y")
	if got.code != 0 || !strings.HasSuffix(got.stdout, "Wrote 2026-09_Globex.pdf.\n") {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s", got.code, got.stderr, got.stdout)
	}
	pdf := filepath.Join(dir, "2026-09_Globex.pdf")
	want := readFile(t, filepath.Join("testdata", "september-pdf.txt"))
	if text := poppler(t, "pdftotext", "-layout", pdf, "-"); text != want {
		t.Errorf("PDF text:\n%s\nwant:\n%s", text, want)
	}
	fonts := poppler(t, "pdffonts", pdf)
	if !strings.Contains(fonts, "utf8arial ") && !strings.Contains(fonts, "utf8liberationsans ") {
		t.Errorf("pdffonts =\n%s\nwant Arial or the embedded Liberation Sans", fonts)
	}
}

func TestE2EOpenHandsThePDFToXdgOpen(t *testing.T) {
	dir := workspace(t)
	bin := t.TempDir()
	opened := filepath.Join(bin, "opened")
	writeFile(t, filepath.Join(bin, "xdg-open"), "#!/bin/sh\nprintf '%s' \"$1\" > "+opened+"\n")
	if err := os.Chmod(filepath.Join(bin, "xdg-open"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary, "2026-09", "-y", "--open")
	cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if got := run(t, cmd, dir, ""); got.code != 0 {
		t.Fatalf("exit %d, stderr %q", got.code, got.stderr)
	}
	if got := readFile(t, opened); got != "2026-09_Globex.pdf" {
		t.Errorf("xdg-open got %q, want 2026-09_Globex.pdf", got)
	}
}

func TestE2EUnansweredPontoStopsWithoutATerminal(t *testing.T) {
	got := runReport(t, workspace(t), "", "2026-12", "-y")
	want := "report: no answer yet for ponto facultativo Véspera de Natal (24/dec), Véspera de Ano Novo (31/dec)"
	if got.code != 1 || !strings.HasPrefix(got.stderr, want) {
		t.Errorf("exit %d, stderr %q, want it to start with %q", got.code, got.stderr, want)
	}
}

func TestE2ECollectiveVacationNeedsNoPontoAnswers(t *testing.T) {
	dir := workspace(t)
	var vacation strings.Builder
	for _, name := range []string{"Ana Souza", "Bruno Lima", "Carla Mendes", "Diego Rocha"} {
		fmt.Fprintf(&vacation, "  - {worker: %s, from: 2026-12-23, to: 2027-01-03}\n", name)
	}
	f, err := os.OpenFile(filepath.Join(dir, "time_off.yml"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(vacation.String())
	f.Close()
	got := runReport(t, dir, "", "2026-12", "-y")
	if got.code != 0 || !strings.HasSuffix(got.stdout, "Wrote 2026-12_Globex.pdf.\n") {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s", got.code, got.stderr, got.stdout)
	}
	if strings.Contains(readFile(t, filepath.Join(dir, "time_off.yml")), "pontos_facultativos") {
		t.Error("answers were saved, but nobody was asked")
	}
}

func TestE2EPontoAnswersAreSavedFromATerminal(t *testing.T) {
	dir := workspace(t)
	got := runInTerminal(t, dir, "y\nn\nn\n", "2026-12")
	if got.code != 0 || !strings.Contains(got.stdout, "Nothing written.") {
		t.Fatalf("exit %d, output:\n%s", got.code, got.stdout)
	}
	saved := readFile(t, filepath.Join(dir, "time_off.yml"))
	if !strings.Contains(saved, "2026-12-24: off") || !strings.Contains(saved, "2026-12-31: worked") ||
		!strings.HasPrefix(saved, "# Days off that no calendar can predict.") {
		t.Errorf("time_off.yml =\n%s\nwant both answers and the comment kept", saved)
	}
	if pdfs, _ := filepath.Glob(filepath.Join(dir, "*.pdf")); len(pdfs) != 0 {
		t.Errorf("found %q, want no PDF after answering n", pdfs)
	}
}

func TestE2EConfirmPromptNeedsATerminal(t *testing.T) {
	got := runReport(t, workspace(t), "", "2026-09")
	if got.code != 1 || !strings.Contains(got.stderr, "stdin is not a terminal; use -y to write it, or --dry-run to only preview") {
		t.Errorf("exit %d, stderr %q", got.code, got.stderr)
	}
}

func TestE2EConfigTypoFailsLoudly(t *testing.T) {
	dir := workspace(t)
	writeFile(t, filepath.Join(dir, "config.yml"), "title: T\nfile_name: Globex\nworkers:\n  - {name: Ana Souza, state: SP, city: X, start_date: 2026-01-01}\n")
	got := runReport(t, dir, "", "2026-09", "--dry-run")
	if got.code != 1 || !strings.Contains(got.stderr, "config.yml") || !strings.Contains(got.stderr, "start_date") {
		t.Errorf("exit %d, stderr %q", got.code, got.stderr)
	}
}

func TestE2EBadMonthIsAUsageError(t *testing.T) {
	got := runReport(t, workspace(t), "", "2026-13")
	want := "report: month \"2026-13\" is not YYYY-MM, like 2026-09\nRun report -h for help.\n"
	if got.code != 2 || got.stderr != want {
		t.Errorf("exit %d, stderr %q, want %q", got.code, got.stderr, want)
	}
}

// fakeOllama plays a whole fetch per place: a search, a page read, then the
// JSON answer. São Paulo gets one state holiday; every other place gets none.
type fakeOllama struct {
	requests atomic.Int32
	auth     atomic.Value
}

func (f *fakeOllama) start(t *testing.T) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.requests.Add(1)
		f.auth.Store(r.Header.Get("Authorization"))
		switch r.URL.Path {
		case "/api/web_search":
			io.WriteString(w, `{"results":[{"title":"Feriados","url":"https://example.com/lei","content":"..."}]}`)
		case "/api/web_fetch":
			io.WriteString(w, `{"title":"Lei","content":"Art. 1º ...","links":[]}`)
		case "/api/chat":
			f.chat(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func (f *fakeOllama) chat(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	call := func(name, args string) {
		fmt.Fprintf(w, `{"message":{"role":"assistant","content":"","tool_calls":[{"function":{"name":%q,"arguments":%s}}]}}`, name, args)
	}
	answer := func(content string) {
		quoted, _ := json.Marshal(content)
		fmt.Fprintf(w, `{"message":{"role":"assistant","content":%s}}`, quoted)
	}
	switch {
	case bytes.Contains(body, []byte("You turn a note about a team into JSON")):
		answer("```json\n" + `{"workers":[],"time_off":[{"worker":"Ana Souza","from":"2026-10-02","to":"2026-10-02","label":"PTO"}]}` + "\n```")
	case bytes.Contains(body, []byte(`"format":`)) && bytes.Contains(body, []byte("City: São Paulo.")):
		answer(`{"holidays":[{"date":"2026-07-09","name":"Revolução Constitucionalista","scope":"state","kind":"holiday","source_url":"https://example.com/lei"}]}`)
	case bytes.Contains(body, []byte(`"format":`)):
		answer(`{"holidays":[]}`)
	case !bytes.Contains(body, []byte(`"tool_name":"web_search"`)):
		call("web_search", `{"query":"feriados"}`)
	case !bytes.Contains(body, []byte(`"tool_name":"web_fetch"`)):
		call("web_fetch", `{"url":"https://example.com/lei"}`)
	default:
		answer("I have read the law.")
	}
}

// ollamaEnv is the environment without any real Ollama settings, plus extra.
func ollamaEnv(extra ...string) []string {
	env := slices.DeleteFunc(os.Environ(), func(kv string) bool {
		return strings.HasPrefix(kv, "OLLAMA_API_KEY=") || strings.HasPrefix(kv, "REPORT_OLLAMA_URL=")
	})
	return append(env, extra...)
}

func TestE2EHolidaysFetchFeedsTheReport(t *testing.T) {
	dir := workspace(t)
	fake := &fakeOllama{}
	cmd := exec.Command(binary, "holidays", "fetch", "2026")
	cmd.Env = ollamaEnv("OLLAMA_API_KEY=test-key", "REPORT_OLLAMA_URL="+fake.start(t))
	got := run(t, cmd, dir, "")
	if got.code != 0 || !strings.Contains(got.stdout, "  searching: feriados\n  reading: https://example.com/lei\n") {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s", got.code, got.stderr, got.stdout)
	}
	saved := readFile(t, filepath.Join(dir, "holidays", "2026.yml"))
	if !strings.Contains(saved, "Revolução Constitucionalista") || !strings.Contains(saved, "Nossa Senhora da Graça") {
		t.Errorf("holidays/2026.yml =\n%s\nwant the fetched and the existing holidays", saved)
	}
	july := runReport(t, dir, "", "2026-07", "--dry-run")
	if !strings.Contains(july.stdout, "│ Ana Souza    │          22 │          176 │") ||
		!strings.Contains(july.stdout, "│ Ana Souza │ Revolução Constitucionalista (09/jul) │") {
		t.Errorf("July report doesn't count the fetched holiday for Ana (SP):\n%s", july.stdout)
	}
}

func TestE2EHolidaysFetchWritesTraces(t *testing.T) {
	dir := workspace(t)
	fake := &fakeOllama{}
	cmd := exec.Command(binary, "holidays", "fetch", "2026", "--force", "--trace", "traces")
	cmd.Env = ollamaEnv("OLLAMA_API_KEY=test-key", "REPORT_OLLAMA_URL="+fake.start(t))
	if got := run(t, cmd, dir, ""); got.code != 0 {
		t.Fatalf("exit %d, stderr %q", got.code, got.stderr)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "traces", "2026-SP-são-paulo-*.json"))
	if len(files) != 1 {
		t.Fatalf("São Paulo traces = %q, want one", files)
	}
	var trace struct {
		Model  string `json:"model"`
		Answer struct {
			Research struct {
				Searches  []string `json:"searches"`
				PagesRead []string `json:"pages_read"`
			} `json:"research"`
		} `json:"answer"`
		Kept []struct {
			Date string `json:"date"`
		} `json:"kept"`
	}
	if err := json.Unmarshal([]byte(readFile(t, files[0])), &trace); err != nil {
		t.Fatal(err)
	}
	r := trace.Answer.Research
	if trace.Model != "glm-5.4" || len(r.Searches) != 1 || len(r.PagesRead) != 1 || len(trace.Kept) != 1 || trace.Kept[0].Date != "2026-07-09" {
		t.Errorf("trace = %+v", trace)
	}
	if all, _ := filepath.Glob(filepath.Join(dir, "traces", "*.json")); len(all) != 4 {
		t.Errorf("traces = %q, want one per place (4 with --force)", all)
	}
}

func TestE2EHolidaysFetchReadsTheKeyFromDotEnv(t *testing.T) {
	dir := workspace(t)
	fake := &fakeOllama{}
	writeFile(t, filepath.Join(dir, ".env"), "OLLAMA_API_KEY=key-from-dotenv\nREPORT_OLLAMA_URL="+fake.start(t)+"\n")
	cmd := exec.Command(binary, "holidays", "fetch", "2026")
	cmd.Env = ollamaEnv()
	if got := run(t, cmd, dir, ""); got.code != 0 || fake.auth.Load() != "Bearer key-from-dotenv" {
		t.Errorf("exit %d, stderr %q, Authorization %v", got.code, got.stderr, fake.auth.Load())
	}
}

func TestE2EHolidaysFetchWithoutAKeySendsNothing(t *testing.T) {
	dir := workspace(t)
	fake := &fakeOllama{}
	cmd := exec.Command(binary, "holidays", "fetch", "2026")
	cmd.Env = ollamaEnv("REPORT_OLLAMA_URL=" + fake.start(t))
	got := run(t, cmd, dir, "")
	if got.code != 1 || !strings.Contains(got.stderr, "OLLAMA_API_KEY is not set") || fake.requests.Load() != 0 {
		t.Errorf("exit %d, stderr %q, %d requests", got.code, got.stderr, fake.requests.Load())
	}
}

type result struct {
	code   int
	stdout string
	stderr string
}

// runReport runs the binary in dir. Its stdin is not a terminal.
func runReport(t *testing.T, dir, stdin string, args ...string) result {
	t.Helper()
	return run(t, exec.Command(binary, args...), dir, stdin)
}

// runInTerminal runs the binary under script(1), so it sees a terminal and
// prompts. stdin holds the answers, one per line; the output has the terminal
// echo of each answer mixed in.
func runInTerminal(t *testing.T, dir, stdin string, args ...string) result {
	t.Helper()
	if _, err := exec.LookPath("script"); err != nil {
		t.Skip("script(1) is not installed, so there's no way to fake a terminal")
	}
	command := strings.Join(append([]string{binary}, args...), " ")
	return run(t, exec.Command("script", "--quiet", "--return", "--command", command, "/dev/null"), dir, stdin)
}

func run(t *testing.T, cmd *exec.Cmd, dir, stdin string) result {
	t.Helper()
	cmd.Dir, cmd.Stdin = dir, strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if _, isExit := errors.AsType[*exec.ExitError](cmd.Run()); !isExit && cmd.ProcessState == nil {
		t.Fatalf("%s did not run", cmd)
	}
	return result{cmd.ProcessState.ExitCode(), stdout.String(), stderr.String()}
}

// poppler runs one of the poppler-utils commands, skipping the test when
// they aren't installed.
func poppler(t *testing.T, name string, args ...string) string {
	t.Helper()
	if _, err := exec.LookPath(name); err != nil {
		t.Skipf("%s (poppler-utils) is not installed", name)
	}
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return string(out)
}

func workspace(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "internal", "cli", "testdata"))); err != nil {
		t.Fatal(err)
	}
	return dir
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestE2EBuildsAClientWithCommandsOnly(t *testing.T) {
	dir := t.TempDir()
	steps := [][]string{
		{"init", "--title", "Acme Software - Kooick", "--file-name", "Kooick", "-y"},
		{"worker", "add", "Marina Costa", "--state", "BA", "--city", "Salvador", "-y"},
		{"worker", "add", "João Lima", "--state", "RN", "--city", "Natal", "-y"},
		{"worker", "add", "Lucas Prado", "--state", "RN", "--city", "Natal", "--start", "2027-03-08", "-y"},
		{"off", "add", "Marina Costa", "2027-03-15", "2027-03-19", "-y"},
	}
	for _, args := range steps {
		if got := runReport(t, dir, "", args...); got.code != 0 {
			t.Fatalf("%q: exit %d, stderr %q", args, got.code, got.stderr)
		}
	}
	got := runReport(t, dir, "", "2027-03", "--dry-run")
	want := readFile(t, filepath.Join("testdata", "commands-march-dry-run.txt"))
	if got.code != 0 || got.stdout != want {
		t.Errorf("exit %d, stderr %q, stdout:\n%s\nwant:\n%s", got.code, got.stderr, got.stdout, want)
	}
}

func TestE2EAsksBeforeWritingAChange(t *testing.T) {
	dir := t.TempDir()
	got := runInTerminal(t, dir, "n\n", "init", "--title", "Kooick", "--file-name", "Kooick")
	if _, err := os.Stat(filepath.Join(dir, "config.yml")); !errors.Is(err, os.ErrNotExist) || !strings.Contains(got.stdout, "Nothing written.") {
		t.Fatalf("config.yml written after n, or no notice; stdout:\n%s", got.stdout)
	}
	got = runInTerminal(t, dir, "y\n", "init", "--title", "Kooick", "--file-name", "Kooick")
	if got.code != 0 || !strings.Contains(got.stdout, "Write config.yml? [y/N]") || !strings.Contains(readFile(t, filepath.Join(dir, "config.yml")), "file_name: Kooick") {
		t.Errorf("exit %d, stdout:\n%s", got.code, got.stdout)
	}
}

func TestE2EIntakeDryRunShowsTheChange(t *testing.T) {
	dir := workspace(t)
	before := readFile(t, filepath.Join(dir, "config.yml"))
	cmd := exec.Command(binary, "intake", "3 workers. João and Lucas from Natal RN, Marina from Salvador BA", "--dry-run")
	cmd.Env = ollamaEnv()
	got := run(t, cmd, dir, "")
	for _, want := range []string{`add worker "João" (Natal, RN)`, `add worker "Marina" (Salvador, BA)`, "+   - name: Lucas"} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("stdout is missing %q:\n%s", want, got.stdout)
		}
	}
	if got.code != 0 || readFile(t, filepath.Join(dir, "config.yml")) != before {
		t.Errorf("exit %d, stderr %q, or config.yml changed", got.code, got.stderr)
	}
}

func TestE2EIntakeTimeOffReachesTheReport(t *testing.T) {
	dir := workspace(t)
	cmd := exec.Command(binary, "intake", "ana de férias de 2026-10-13 a 2026-10-16", "-y")
	cmd.Env = ollamaEnv()
	if got := run(t, cmd, dir, ""); got.code != 0 {
		t.Fatalf("exit %d, stderr %q", got.code, got.stderr)
	}
	report := runReport(t, dir, "", "2026-10", "--dry-run")
	if !strings.Contains(report.stdout, "Vacation (13/oct - 16/oct)") {
		t.Errorf("exit %d, stderr %q, stdout:\n%s", report.code, report.stderr, report.stdout)
	}
}

func TestE2EIntakeAsksTheModelWhenTheGrammarGetsStuck(t *testing.T) {
	dir := workspace(t)
	fake := &fakeOllama{}
	cmd := exec.Command(binary, "intake", "ana is out the friday after next", "-y")
	cmd.Env = ollamaEnv("OLLAMA_API_KEY=test-key", "REPORT_OLLAMA_URL="+fake.start(t))
	got := run(t, cmd, dir, "")
	if got.code != 0 || !strings.Contains(got.stdout, "Read by glm-5.4.") {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s", got.code, got.stderr, got.stdout)
	}
	if !strings.Contains(readFile(t, filepath.Join(dir, "time_off.yml")), "date: 2026-10-02") {
		t.Errorf("time_off.yml:\n%s", readFile(t, filepath.Join(dir, "time_off.yml")))
	}
}

func TestE2EIntakeWithoutAKeyWritesNothing(t *testing.T) {
	dir := workspace(t)
	before := readFile(t, filepath.Join(dir, "time_off.yml"))
	cmd := exec.Command(binary, "intake", "ana is out the friday after next", "-y")
	cmd.Env = ollamaEnv()
	got := run(t, cmd, dir, "")
	if got.code != 1 || !strings.Contains(got.stdout, "The grammar couldn't read:") || readFile(t, filepath.Join(dir, "time_off.yml")) != before {
		t.Errorf("exit %d, stdout %q, stderr %q", got.code, got.stdout, got.stderr)
	}
}

// runTUI runs the binary with no arguments under script(1), so it opens the
// full-screen interface, and types each step after a pause: the interface
// handles a step's result before the next keys should arrive.
func runTUI(t *testing.T, dir string, steps ...string) {
	t.Helper()
	if _, err := exec.LookPath("script"); err != nil {
		t.Skip("script(1) is not installed, so there's no way to fake a terminal")
	}
	cmd := exec.Command("script", "-qec", binary, "/dev/null")
	cmd.Dir, cmd.Env = dir, ollamaEnv()
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	for _, step := range steps {
		time.Sleep(400 * time.Millisecond)
		io.WriteString(stdin, step)
	}
	finishTUI(t, cmd, stdin, &out)
}

func finishTUI(t *testing.T, cmd *exec.Cmd, stdin io.Closer, out *bytes.Buffer) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("report: %v\n%s", err, out)
		}
	case <-time.After(10 * time.Second):
		cmd.Process.Kill()
		t.Fatalf("the TUI didn't quit; output:\n%s", out)
	}
	stdin.Close()
}

func TestE2ETUIStartsAClientAndAddsTheTeam(t *testing.T) {
	dir := t.TempDir()
	runTUI(t, dir, "Acme Software - Kooick\r", "Kooick\r", "y", "a",
		"3 workers. João and Lucas from Natal RN, Marina from Salvador BA\r", "y", "q")
	want := readFile(t, filepath.Join("testdata", "tui-kooick-config.yml"))
	if got := readFile(t, filepath.Join(dir, "config.yml")); got != want {
		t.Errorf("config.yml =\n%s\nwant\n%s", got, want)
	}
}

func TestE2ETUIPicksDaysOnTheCalendar(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "config.yml"), readFile(t, filepath.Join("testdata", "tui-kooick-config.yml")))
	// Time off tab, new days for the first worker (João), the calendar, then
	// space on today and on a week later.
	runTUI(t, dir, "\t", "n", "\r", "\t", " ", "\x1b[B", " ", "\r", "\r", "y", "q")
	got := readFile(t, filepath.Join(dir, "time_off.yml"))
	if !strings.Contains(got, "worker: João\n    from: ") || !strings.Contains(got, "label: PTO") {
		t.Errorf("time_off.yml:\n%s", got)
	}
}

func TestE2ETUIGoesFromAnEmptyFolderToAPDF(t *testing.T) {
	dir := t.TempDir()
	runTUI(t, dir, "Acme Software - Kooick\r", "Kooick\r", "y",
		"a", "3 workers. João and Lucas from Natal RN, Marina from Salvador BA\r", "y",
		"2", "a", "marina off 2027-03-15 to 2027-03-19\r", "y",
		"4", "m", "2027-03\r", "w", "q")
	got := poppler(t, "pdftotext", "-layout", filepath.Join(dir, "2027-03_Kooick.pdf"), "-")
	if want := readFile(t, filepath.Join("testdata", "tui-march-pdf.txt")); got != want {
		t.Errorf("PDF text:\n%s\nwant:\n%s", got, want)
	}
}

func TestE2EWorkerLeaveKeepsTheMonthsTheyWorked(t *testing.T) {
	dir := workspace(t)
	if got := runReport(t, dir, "", "worker", "leave", "Ana Souza", "2026-09-15", "-y"); got.code != 0 || !strings.Contains(got.stdout, `"Ana Souza" leaves the team after 15/09/2026`) {
		t.Fatalf("exit %d, stdout %q, stderr %q", got.code, got.stdout, got.stderr)
	}
	september := runReport(t, dir, "", "2026-09", "--dry-run")
	if !strings.Contains(september.stdout, "│ Ana Souza    │          10 │           80 │") {
		t.Errorf("September should count Ana until the 15th:\n%s", september.stdout)
	}
	october := runReport(t, dir, "", "2026-10", "--dry-run")
	if strings.Contains(october.stdout, "Ana Souza") {
		t.Errorf("October still shows Ana:\n%s", october.stdout)
	}
}

func TestE2EMCPServesTheReport(t *testing.T) {
	dir := workspace(t)
	session := mcpSession(t, dir)
	tools, err := session.ListTools(t.Context(), nil)
	if err != nil || len(tools.Tools) != 13 {
		t.Fatalf("tools %+v, err %v", tools, err)
	}
	res, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "preview_month", Arguments: map[string]any{"month": "2026-09"}})
	if err != nil || res.IsError {
		t.Fatalf("preview_month: %+v, %v", res, err)
	}
	var got struct {
		Worked []struct {
			Name  string `json:"name"`
			Days  int    `json:"days"`
			Hours int    `json:"hours"`
		} `json:"worked"`
		Preview string `json:"preview"`
	}
	data, _ := json.Marshal(res.StructuredContent)
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	var days []string
	for _, w := range got.Worked {
		days = append(days, fmt.Sprintf("%s %d %d", w.Name, w.Days, w.Hours))
	}
	want := []string{"Ana Souza 21 168", "Bruno Lima 21 168", "Carla Mendes 21 168", "Diego Rocha 19 152"}
	if !slices.Equal(days, want) || !strings.Contains(got.Preview, "Nossa Senhora da Graça (08/sep)") {
		t.Errorf("preview_month = %q\n%s", days, got.Preview)
	}
}

// mcpSession starts report mcp on dir as a subprocess and connects an MCP
// client to it.
func mcpSession(t *testing.T, dir string, env ...string) *mcp.ClientSession {
	t.Helper()
	cmd := exec.Command(binary, "mcp", "--dir", dir)
	cmd.Env = ollamaEnv(env...)
	client := mcp.NewClient(&mcp.Implementation{Name: "e2e", Version: "test"}, nil)
	session, err := client.Connect(t.Context(), &mcp.CommandTransport{Command: cmd}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}

// callMCP calls a tool and decodes its structured result.
func callMCP(t *testing.T, s *mcp.ClientSession, tool string, args map[string]any, out any) {
	t.Helper()
	res, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil || res.IsError {
		t.Fatalf("%s: %+v, %v", tool, res, err)
	}
	data, _ := json.Marshal(res.StructuredContent)
	if err := json.Unmarshal(data, out); err != nil {
		t.Fatalf("%s returned %s: %v", tool, data, err)
	}
}

type mcpWrite struct {
	Applied bool `json:"applied"`
}

func TestE2EMCPWritesAfterConfirm(t *testing.T) {
	dir := workspace(t)
	s := mcpSession(t, dir)
	var w mcpWrite
	callMCP(t, s, "add_workers", map[string]any{"workers": []map[string]any{{"name": "João Lima", "state": "RN", "city": "Natal"}}}, &w)
	if w.Applied || strings.Contains(readFile(t, filepath.Join(dir, "config.yml")), "João") {
		t.Fatal("add_workers wrote without confirm")
	}
	callMCP(t, s, "add_workers", map[string]any{"workers": []map[string]any{{"name": "João Lima", "state": "RN", "city": "Natal"}}, "confirm": true}, &w)
	callMCP(t, s, "add_time_off", map[string]any{"entries": []map[string]any{{"worker": "João Lima", "from": "2026-10-19", "to": "2026-10-23"}}, "confirm": true}, &w)
	var month struct {
		Preview string `json:"preview"`
	}
	callMCP(t, s, "preview_month", map[string]any{"month": "2026-10"}, &month)
	if !strings.Contains(month.Preview, "│ João Lima    │          16 │          128 │") || !strings.Contains(month.Preview, "PTO (19/oct - 23/oct)") {
		t.Errorf("October preview:\n%s", month.Preview)
	}
}

func TestE2EMCPWritesTheSeptemberPDF(t *testing.T) {
	dir := workspace(t)
	var w mcpWrite
	callMCP(t, mcpSession(t, dir), "write_pdf", map[string]any{"month": "2026-09", "confirm": true}, &w)
	got := poppler(t, "pdftotext", "-layout", filepath.Join(dir, "2026-09_Globex.pdf"), "-")
	if want := readFile(t, filepath.Join("testdata", "september-pdf.txt")); !w.Applied || got != want {
		t.Errorf("applied %v, PDF text:\n%s\nwant:\n%s", w.Applied, got, want)
	}
}

func TestE2EMCPFetchesHolidaysAfterConfirm(t *testing.T) {
	dir := workspace(t)
	fake := &fakeOllama{}
	s := mcpSession(t, dir, "OLLAMA_API_KEY=test-key", "REPORT_OLLAMA_URL="+fake.start(t))
	var w mcpWrite
	callMCP(t, s, "fetch_holidays", map[string]any{"year": 2026}, &w)
	if w.Applied || fake.requests.Load() != 0 {
		t.Fatalf("fetched without confirm: %d requests", fake.requests.Load())
	}
	callMCP(t, s, "fetch_holidays", map[string]any{"year": 2026, "confirm": true}, &w)
	if !w.Applied || !strings.Contains(readFile(t, filepath.Join(dir, "holidays", "2026.yml")), "Revolução Constitucionalista") {
		t.Errorf("applied %v, holidays/2026.yml:\n%s", w.Applied, readFile(t, filepath.Join(dir, "holidays", "2026.yml")))
	}
}

func TestE2EMCPGuidesAnyAgent(t *testing.T) {
	s := mcpSession(t, workspace(t))
	if got := s.InitializeResult().Instructions; !strings.Contains(got, "call the tool again with confirm: true only after they agree") {
		t.Errorf("instructions:\n%s", got)
	}
	res, err := s.GetPrompt(t.Context(), &mcp.GetPromptParams{Name: "monthly_report", Arguments: map[string]string{"month": "2026-09"}})
	if err != nil || !strings.HasPrefix(res.Messages[0].Content.(*mcp.TextContent).Text, "Help me build the hours report for 2026-09.") {
		t.Errorf("prompt: %+v, %v", res, err)
	}
}
