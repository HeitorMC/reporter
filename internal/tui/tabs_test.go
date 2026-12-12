package tui

import (
	"slices"
	"strings"
	"testing"

	"github.com/HeitorMC/reporter/internal/holidays"
)

const kooickHolidays = `year: 2026
locations:
  - state: RN
    city: Natal
    holidays:
      - date: "2026-10-03"
        name: Mártires de Cunhaú e Uruaçu
        scope: state
        kind: holiday
        source: https://example.org/rn
`

func TestHolidaysTabListsEachPlace(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": kooickConfig, "holidays/2026.yml": kooickHolidays})
	s.press("3")
	s.sees("Salvador, BA\n    not fetched yet", "Natal, RN", "> 03/10  Mártires de Cunhaú e Uruaçu  https://example.org/rn")
	s.press("o")
	if !slices.Equal(s.opened, []string{"https://example.org/rn"}) {
		t.Errorf("opened %q", s.opened)
	}
}

func TestHolidaysTabFetchesMissingPlacesAfterAsking(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": kooickConfig, "holidays/2026.yml": kooickHolidays})
	s.fetcher.answer = holidays.Answer{Entries: []holidays.Entry{{Normalized: holidays.Candidate{
		Date: "2026-07-02", Name: "Independência da Bahia", Scope: "state", Kind: "holiday", SourceURL: "https://example.org/ba"}}}}
	s.press("3", "f")
	s.sees("Fetch the 2026 holidays of Salvador BA with test-model?", "It uses your Ollama key")
	s.press("y")
	s.sees("BA/Salvador:", "2026-07-02 Independência da Bahia", "Wrote holidays/2026.yml. Check every entry against its source")
	if strings.Contains(s.view(), "searching:") {
		t.Errorf("the screen shows the research log:\n%s", s.view())
	}
	s.press("enter")
	s.sees("02/07  Independência da Bahia")
	if !slices.Equal(s.fetcher.asked, []string{"BA/Salvador"}) {
		t.Errorf("asked %q", s.fetcher.asked)
	}
}

func TestHolidaysTabFetchWithoutAKey(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": kooickConfig})
	s.fetcher.noKey = true
	s.press("3", "f", "y")
	s.sees("OLLAMA_API_KEY is not set")
}

func TestHolidaysTabRemovesAHoliday(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": kooickConfig, "holidays/2026.yml": kooickHolidays})
	s.press("3", "d")
	s.sees("remove the 03/10/2026 holiday of Natal, RN")
	s.press("y")
	if strings.Contains(readFile(t, "holidays/2026.yml"), "Cunhaú") {
		t.Errorf("holidays/2026.yml:\n%s", readFile(t, "holidays/2026.yml"))
	}
}

func TestMonthTabAsksAboutPontosThenShowsTheReport(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": kooickConfig})
	s.press("4", "m").typeText("2027-02").press("enter")
	s.sees("Carnaval (08/02/2027) is a ponto facultativo. Did the team take it off?")
	s.press("y", "y", "n")
	s.sees("February 2027", "Hours Worked Report", "│ João Lima")
	if got := readFile(t, "time_off.yml"); !strings.Contains(got, "2027-02-08: off") || !strings.Contains(got, "2027-02-10: worked") {
		t.Errorf("time_off.yml:\n%s", got)
	}
}

func TestMonthTabWritesAndOpensThePDF(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": kooickConfig})
	s.press("4")
	s.sees("October 2026", "Nossa Senhora Aparecida (12/oct)")
	s.press("w")
	s.sees("Wrote 2026-10_Kooick.pdf.")
	s.press("]", "[", "o")
	if !slices.Equal(s.written, []string{"2026-10_Kooick.pdf", "2026-10_Kooick.pdf"}) || !slices.Equal(s.opened, []string{"2026-10_Kooick.pdf"}) {
		t.Errorf("written %q, opened %q", s.written, s.opened)
	}
}

func TestMonthTabRefusesToWriteWithPontosOpen(t *testing.T) {
	s := newScreen(t, map[string]string{"config.yml": kooickConfig})
	s.press("4", "m").typeText("2027-02").press("enter", "w")
	s.sees("Answer the pontos facultativos first.")
	if len(s.written) != 0 {
		t.Errorf("wrote %q", s.written)
	}
}
