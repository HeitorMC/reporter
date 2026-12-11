package report

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/holidays"
)

var (
	ana   = config.Worker{Name: "Ana Souza", State: "SP", City: "São Paulo"}
	bruno = config.Worker{Name: "Bruno Lima", State: "SC", City: "Florianópolis"}
	carla = config.Worker{Name: "Carla Mendes", State: "PR", City: "Curitiba"}
	diego = config.Worker{Name: "Diego Rocha", State: "RS", City: "Cidade Exemplo"}
)

// diegosCity has the city holiday that only Diego had off in September 2026.
var diegosCity = holidays.File{Year: 2026, Locations: []holidays.Location{{
	State: "RS", City: "Cidade Exemplo",
	Holidays: []holidays.Holiday{{Date: calendar.Date(2026, time.September, 8), Name: "Nossa Senhora da Graça",
		Scope: holidays.ScopeCity, Kind: calendar.Holiday, Source: "https://example.com"}},
}}}

func TestSeptember2026MatchesTheHandMadeReport(t *testing.T) {
	in := input(t, 2026, time.September, "time_off:\n  - {worker: Diego Rocha, date: 2026-09-04}\n", diego, carla, ana, bruno)
	in.Local = diegosCity
	got := build(t, in)
	independence := []string{"Dia da Independência (07/sep)"}
	want := Report{
		Month: calendar.Date(2026, time.September, 1),
		Worked: []WorkedRow{
			{"Ana Souza", 21, 168}, {"Bruno Lima", 21, 168}, {"Carla Mendes", 21, 168}, {"Diego Rocha", 19, 152},
		},
		Off: []OffRow{
			{"Ana Souza", independence, 1, 8},
			{"Bruno Lima", independence, 1, 8},
			{"Carla Mendes", independence, 1, 8},
			{"Diego Rocha", []string{"PTO (04/sep)", "Dia da Independência (07/sep)", "Nossa Senhora da Graça (08/sep)"}, 3, 24},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Build =\n%+v\nwant\n%+v", got, want)
	}
}

func TestHolidayOnWeekendDoesNotCount(t *testing.T) {
	// November 2026: 21 weekdays. 02/nov and 20/nov are weekdays; 15/nov is a Sunday.
	got := build(t, input(t, 2026, time.November, "", ana))
	assertWorked(t, got, WorkedRow{"Ana Souza", 19, 152})
	assertOff(t, got, OffRow{"Ana Souza", []string{"Finados (02/nov)", "Dia da Consciência Negra (20/nov)"}, 2, 16})
}

// Time off is one line per period, and it covers the holidays inside it
// (202612071255-list-time-off-as-one-line-per-period).

func TestTimeOffOnAHolidayCountsOnceUnderTheTimeOff(t *testing.T) {
	got := build(t, input(t, 2026, time.September, "time_off:\n  - {worker: Ana Souza, date: 2026-09-07}\n", ana))
	assertWorked(t, got, WorkedRow{"Ana Souza", 21, 168})
	assertOff(t, got, OffRow{"Ana Souza", []string{"PTO (07/sep)"}, 1, 8})
}

const december2026Answers = "pontos_facultativos:\n  2026-12-24: off\n  2026-12-31: worked\n"

func TestVacationCoversTheHolidaysInsideIt(t *testing.T) {
	// December 2026: 23 weekdays, all of them inside the vacation, Natal included.
	timeOff := "time_off:\n  - {worker: Ana Souza, from: 2026-12-01, to: 2026-12-31, label: Vacation}\n" + december2026Answers
	got := build(t, input(t, 2026, time.December, timeOff, ana))
	assertWorked(t, got, WorkedRow{"Ana Souza", 0, 0})
	assertOff(t, got, OffRow{"Ana Souza", []string{"Vacation (01/dec - 31/dec)"}, 23, 184})
}

func TestTimeOffPeriodIsClippedToTheMonth(t *testing.T) {
	timeOff := "time_off:\n  - {worker: Bruno Lima, from: 2026-12-28, to: 2027-01-08}\n" + december2026Answers
	// December 2026: 23 weekdays. 24/dec answered off, 25/dec a holiday, PTO from 28/dec.
	december := build(t, input(t, 2026, time.December, timeOff, bruno))
	assertWorked(t, december, WorkedRow{"Bruno Lima", 17, 136})
	assertOff(t, december, OffRow{"Bruno Lima", []string{"Véspera de Natal (24/dec)", "Natal (25/dec)", "PTO (28/dec - 31/dec)"}, 6, 48})
	// January 2027: 21 weekdays; 01/jan is inside the PTO, so it isn't listed.
	january := build(t, input(t, 2027, time.January, timeOff, bruno))
	assertWorked(t, january, WorkedRow{"Bruno Lima", 15, 120})
	assertOff(t, january, OffRow{"Bruno Lima", []string{"PTO (01/jan - 08/jan)"}, 6, 48})
}

func TestTimeOffPeriodIsClippedToTheWorkersDays(t *testing.T) {
	joiner := config.Worker{Name: "Elisa Prado", State: "MG", City: "Belo Horizonte", Start: calendar.Date(2026, time.September, 16)}
	got := build(t, input(t, 2026, time.September, "time_off:\n  - {worker: Elisa Prado, from: 2026-09-10, to: 2026-09-18, label: Vacation}\n", joiner))
	assertOff(t, got, OffRow{"Elisa Prado", []string{"Vacation (16/sep - 18/sep)"}, 3, 24})
}

func TestTimeOffOnAWeekendHasNoLine(t *testing.T) {
	got := build(t, input(t, 2026, time.August, "time_off:\n  - {worker: Ana Souza, from: 2026-08-01, to: 2026-08-02}\n", ana))
	if len(got.Off) != 0 {
		t.Errorf("Off = %+v, want none: 01/aug and 02/aug are a weekend, and August has no holiday", got.Off)
	}
}

func TestHolidaysAndPeriodsAreInDateOrder(t *testing.T) {
	// November 2026: Finados 02/nov, then a vacation, then Consciência Negra 20/nov.
	got := build(t, input(t, 2026, time.November, "time_off:\n  - {worker: Ana Souza, from: 2026-11-09, to: 2026-11-13, label: Vacation}\n", ana))
	assertOff(t, got, OffRow{"Ana Souza", []string{"Finados (02/nov)", "Vacation (09/nov - 13/nov)", "Dia da Consciência Negra (20/nov)"}, 7, 56})
}

func TestWorkersJoiningAndLeavingMidMonth(t *testing.T) {
	joiner := config.Worker{Name: "Elisa Prado", State: "MG", City: "Belo Horizonte", Start: calendar.Date(2026, time.September, 16)}
	leaver := config.Worker{Name: "Fábio Nunes", State: "MG", City: "Belo Horizonte", End: calendar.Date(2026, time.September, 4)}
	later := config.Worker{Name: "Gabi Reis", State: "MG", City: "Belo Horizonte", Start: calendar.Date(2026, time.October, 1)}
	got := build(t, input(t, 2026, time.September, "", joiner, leaver, later))
	want := []WorkedRow{{"Elisa Prado", 11, 88}, {"Fábio Nunes", 4, 32}}
	if !reflect.DeepEqual(got.Worked, want) {
		t.Errorf("Worked = %+v, want %+v (Gabi Reis starts in October)", got.Worked, want)
	}
	if len(got.Off) != 0 {
		t.Errorf("Off = %+v, want none: 07/sep is outside both workers' days", got.Off)
	}
}

func TestLeapYearFebruary(t *testing.T) {
	// February 2028 has 21 weekdays, 29/feb included. Easter 2028 is 16/apr, so Carnaval is 28/feb and 29/feb.
	got := build(t, input(t, 2028, time.February, "pontos_facultativos:\n  2028-02-28: off\n  2028-02-29: off\n", ana))
	assertWorked(t, got, WorkedRow{"Ana Souza", 19, 152})
	assertOff(t, got, OffRow{"Ana Souza", []string{"Carnaval (28/feb)", "Carnaval (29/feb)"}, 2, 16})
}

func TestBuildRefusesUnansweredPontos(t *testing.T) {
	_, err := Build(input(t, 2026, time.December, "", ana))
	unanswered, ok := errors.AsType[UnansweredPontosError](err)
	if !ok || len(unanswered.Days) != 2 {
		t.Fatalf("Build error = %v, want UnansweredPontosError for 24/dec and 31/dec", err)
	}
	want := "no answer yet for ponto facultativo Véspera de Natal (24/dec), Véspera de Ano Novo (31/dec); " +
		"add off or worked for each date under pontos_facultativos in time_off.yml"
	if err.Error() != want {
		t.Errorf("error = %q\nwant    %q", err, want)
	}
}

func TestNoQuestionWhenEveryoneIsAlreadyOff(t *testing.T) {
	// Regression: a collective vacation over 24/dec and 31/dec still made
	// December wait for answers that couldn't change anything.
	vacation := func(name string) string {
		return "  - {worker: " + name + ", from: 2026-12-23, to: 2027-01-03}\n"
	}
	in := input(t, 2026, time.December, "time_off:\n"+vacation("Ana Souza")+vacation("Bruno Lima"), ana, bruno)
	if got := Unanswered(in); len(got) != 0 {
		t.Errorf("Unanswered = %+v, want none: everyone is on vacation", got)
	}
	r := build(t, in)
	if r.Worked[0].Days != 16 || r.Off[0].Reasons[0] != "PTO (23/dec - 31/dec)" {
		t.Errorf("report = %+v", r)
	}
}

func TestQuestionWhenSomeoneIsWorking(t *testing.T) {
	in := input(t, 2026, time.December, "time_off:\n  - {worker: Ana Souza, from: 2026-12-23, to: 2027-01-03}\n", ana, bruno)
	if got := Unanswered(in); len(got) != 2 {
		t.Errorf("Unanswered = %+v, want 24/dec and 31/dec: Bruno works them", got)
	}
}

func TestWorkersWhoLeftDontKeepTheQuestion(t *testing.T) {
	leaver := config.Worker{Name: "Bruno Lima", State: "SC", City: "Florianópolis", End: calendar.Date(2026, time.December, 18)}
	in := input(t, 2026, time.December, "time_off:\n  - {worker: Ana Souza, from: 2026-12-23, to: 2027-01-03}\n", ana, leaver)
	if got := Unanswered(in); len(got) != 0 {
		t.Errorf("Unanswered = %+v, want none: Bruno left on 18/dec and Ana is on vacation", got)
	}
}

func TestUnansweredIncludesLocalPontosOfActiveWorkers(t *testing.T) {
	local := holidays.File{Year: 2026, Locations: []holidays.Location{{State: "RS", City: "Cidade Exemplo",
		Holidays: []holidays.Holiday{{Date: calendar.Date(2026, time.September, 21), Name: "Dia do Gaúcho Exemplo",
			Scope: holidays.ScopeState, Kind: calendar.PontoFacultativo, Source: "https://example.com"}}}}}
	in := input(t, 2026, time.September, "", diego)
	in.Local = local
	if got := Unanswered(in); len(got) != 1 || got[0].Name != "Dia do Gaúcho Exemplo" {
		t.Errorf("Unanswered = %+v, want the local ponto on 21/sep", got)
	}
	in.Workers = []config.Worker{{Name: diego.Name, State: diego.State, City: diego.City, End: calendar.Date(2026, time.September, 18)}}
	if got := Unanswered(in); len(got) != 0 {
		t.Errorf("Unanswered = %+v, want none once Diego has left before 21/sep", got)
	}
}

func TestWorkersSortedTheBrazilianWay(t *testing.T) {
	alvaro := config.Worker{Name: "Álvaro Dias", State: "SP", City: "São Paulo"}
	got := build(t, input(t, 2026, time.October, "", bruno, alvaro, ana))
	names := []string{got.Worked[0].Name, got.Worked[1].Name, got.Worked[2].Name}
	if want := []string{"Álvaro Dias", "Ana Souza", "Bruno Lima"}; !reflect.DeepEqual(names, want) {
		t.Errorf("order = %v, want %v", names, want)
	}
}

func TestLabel(t *testing.T) {
	if got := label("PTO", calendar.Date(2026, time.September, 4)); got != "PTO (04/sep)" {
		t.Errorf(`label = %q, want "PTO (04/sep)"`, got)
	}
}

func input(t *testing.T, year int, month time.Month, timeOffYAML string, workers ...config.Worker) Input {
	t.Helper()
	return Input{
		Month:       calendar.Date(year, month, 15),
		HoursPerDay: 8,
		Workers:     workers,
		TimeOff:     loadTimeOff(t, timeOffYAML, workers),
		National:    calendar.National(year),
	}
}

// loadTimeOff goes through config.LoadTimeOff, the only way real time off
// reaches a report.
func loadTimeOff(t *testing.T, content string, workers []config.Worker) config.TimeOff {
	t.Helper()
	path := filepath.Join(t.TempDir(), "time_off.yml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	timeOff, err := config.LoadTimeOff(path, workers)
	if err != nil {
		t.Fatal(err)
	}
	return timeOff
}

func build(t *testing.T, in Input) Report {
	t.Helper()
	r, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func assertWorked(t *testing.T, r Report, want WorkedRow) {
	t.Helper()
	if len(r.Worked) != 1 || r.Worked[0] != want {
		t.Errorf("Worked = %+v, want [%+v]", r.Worked, want)
	}
}

func assertOff(t *testing.T, r Report, want OffRow) {
	t.Helper()
	if len(r.Off) != 1 || !reflect.DeepEqual(r.Off[0], want) {
		t.Errorf("Off = %+v, want [%+v]", r.Off, want)
	}
}
