package tui

import (
	"strings"
	"testing"

	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/intake"
)

func TestStartsAClientInAnEmptyFolder(t *testing.T) {
	s := newScreen(t, nil)
	s.sees("No config.yml in this folder yet")
	s.typeText("Acme Software - Kooick").press("enter").typeText("Kooick").press("enter")
	s.sees("create config.yml for \"Acme Software - Kooick\"", "+ file_name: Kooick", "Write config.yml?")
	s.press("y")
	s.sees("Acme Software - Kooick", "No workers yet", "Saved config.yml.")
	if strings.Contains(s.view(), "No config.yml in this folder yet") {
		t.Errorf("the start questions are still open:\n%s", s.view())
	}
	if !strings.Contains(readFile(t, "config.yml"), "file_name: Kooick") {
		t.Errorf("config.yml:\n%s", readFile(t, "config.yml"))
	}
}

func TestStartQuestionsStayUntilTheyMakeAValidConfig(t *testing.T) {
	s := newScreen(t, nil)
	s.typeText("Kooick").press("enter").typeText("a/b").press("enter")
	s.sees(`file_name "a/b" must be a plain name`, "No config.yml in this folder yet")
	s = newScreen(t, nil)
	s.typeText("Kooick").press("enter").typeText("Kooick").press("enter", "n")
	s.sees("Nothing written.", "No config.yml in this folder yet")
}

func TestAddsTheTeamFromASentence(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": "title: Acme Software - Kooick\nfile_name: Kooick\nworkers: []\n"})
	s.press("a").typeText("3 workers. João and Lucas from Natal RN, Marina from Salvador BA").press("enter")
	s.sees(`add worker "João" (Natal, RN)`, `add worker "Marina" (Salvador, BA)`)
	s.press("y")
	s.sees("Saved config.yml.", "> João ", "  Lucas ", "  Marina ")
	if len(s.reader.read) != 0 {
		t.Errorf("asked the model %q", s.reader.read)
	}
}

func TestShowsWhatTheGrammarCouldntReadWithoutAKey(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": kooickConfig})
	s.reader.noKey = true
	s.press("a").typeText("joão from natal").press("enter")
	s.sees(`"joão from natal": not understood`, "With OLLAMA_API_KEY set, test-model would read it.")
	s.press("esc")
	s.sees("a type to add")
}

func TestAsksTheModelWhenTheGrammarGetsStuck(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": kooickConfig})
	s.reader.result = intake.Result{Workers: []config.Worker{{Name: "Bia Nunes", State: "RN", City: "Natal"}}}
	s.press("a").typeText("bia, who also lives in natal").press("enter")
	s.sees("Read by test-model. Check every line before saying yes.", `add worker "Bia Nunes" (Natal, RN)`)
}

func TestAddsTimeOffTypedAsASentence(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": kooickConfig})
	s.press("tab", "a").typeText("marina off 15 to 16 oct").press("enter", "y")
	s.sees("Saved time_off.yml.", "Marina Costa", "Thu 15/10/2026 to Fri 16/10/2026, 2 weekdays")
}

func TestPicksDaysByTyping(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": kooickConfig})
	s.press("tab", "n", "down", "enter")
	s.sees("Days Marina Costa is off")
	s.typeText("12 to 16 oct")
	s.sees("Mon 12/10/2026 to Fri 16/10/2026, 5 weekdays")
	s.press("enter")
	s.sees("Label, as the report shows it")
	s.press("enter", "y")
	if got := readFile(t, "time_off.yml"); !strings.Contains(got, "worker: Marina Costa\n    from: 2026-10-12\n    to: 2026-10-16\n    label: PTO") {
		t.Errorf("time_off.yml:\n%s", got)
	}
}

func TestDateFieldReadsAsYouType(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": kooickConfig})
	s.press("tab", "n", "enter").typeText("30/02")
	s.sees("February 2027 has no day 30")
	s.press("enter")
	s.sees("Days João Lima is off")
}

func TestPicksDaysOnTheCalendar(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": kooickConfig})
	s.press("tab", "n", "enter", "tab")
	s.sees("October 2026", "[ 7]", "12*")
	s.press("down", "left", "left")
	s.sees("[12]", "12/10 Nossa Senhora Aparecida")
	s.press("up", "right", "right", "right", "right", "space", "down", "space", "enter")
	s.sees("Fri 09/10/2026 to Fri 16/10/2026, 6 weekdays")
	s.press("backspace", "backspace", "backspace").typeText("Vacation").press("enter", "y")
	if got := readFile(t, "time_off.yml"); !strings.Contains(got, "from: 2026-10-09\n    to: 2026-10-16\n    label: Vacation") {
		t.Errorf("time_off.yml:\n%s", got)
	}
}

func TestMarksWhoLeftTheTeam(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": kooickConfig})
	s.sees("l mark who left the team", "d delete a worker added by mistake")
	s.press("l")
	s.sees("Last day João Lima worked on the team")
	s.typeText("2027-03-31").press("enter")
	s.sees(`"João Lima" leaves the team after 31/03/2027`)
	s.press("y")
	s.sees("last day 31/03/2027")
}

func TestRemovesTimeOff(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": kooickConfig, "time_off.yml": "time_off:\n  - {worker: João Lima, date: 2026-10-13}\n"})
	s.press("tab")
	s.sees(" 1  João Lima")
	s.press("d")
	s.sees("remove time off entry 1")
	s.press("y")
	s.sees("No time off yet")
}

func TestNoLeavesTheFileAlone(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": kooickConfig})
	s.press("e")
	if strings.Contains(s.view(), "Last day") {
		t.Errorf("e still does something:\n%s", s.view())
	}
	s.press("d")
	s.sees(`delete "João Lima" from config.yml. PDFs already written don't change, but any month you write again won't show them.`)
	s.press("n")
	s.sees("Nothing written.", "João Lima")
	if readFile(t, "config.yml") != kooickConfig {
		t.Error("config.yml changed")
	}
}

func TestRefusedChangeShowsTheReason(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": kooickConfig, "time_off.yml": "time_off:\n  - {worker: João Lima, date: 2026-10-13}\n"})
	s.press("d")
	s.sees(`can't delete "João Lima" while they have time off`)
}

func TestQuits(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": kooickConfig})
	s.press("q")
	if !s.quit {
		t.Error("q didn't quit")
	}
}
