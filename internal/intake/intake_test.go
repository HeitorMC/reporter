package intake

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
)

var team = []config.Worker{
	{Name: "Alexandre Karpinski", State: "PR", City: "Guarapuava"},
	{Name: "Heitor Cardozo", State: "DF", City: "Brasília"},
	{Name: "Ryan Lemes", State: "MG", City: "Belo Horizonte"},
	{Name: "Tiago Bonatti", State: "SC", City: "Jaraguá do Sul"},
	{Name: "João Lima", State: "RN", City: "Natal", End: calendar.Date(2026, time.December, 18)},
}

var today = calendar.Date(2026, time.December, 9)

// lines renders a result one line per worker, entry and problem, so a table
// can list what each text should say.
func lines(r Result) []string {
	var out []string
	for _, w := range r.Workers {
		out = append(out, "worker "+w.Name+", "+w.City+", "+w.State)
	}
	for _, e := range r.TimeOff {
		out = append(out, e.Label+" "+e.Worker+" "+e.From.Format(time.DateOnly)+" "+e.To.Format(time.DateOnly))
	}
	for _, p := range r.Problems {
		out = append(out, "problem "+p.String())
	}
	return out
}

func TestParseTeam(t *testing.T) {
	tests := map[string][]string{
		"hey, 3 workers. john and guy from natal rn, linda from salvador ba": {
			"worker John, Natal, RN", "worker Guy, Natal, RN", "worker Linda, Salvador, BA"},
		"3 workers. João and Lucas from Natal RN, Marina from Salvador BA": {
			"worker João, Natal, RN", "worker Lucas, Natal, RN", "worker Marina, Salvador, BA"},
		"john, guy and linda from natal rn":              {"worker John, Natal, RN", "worker Guy, Natal, RN", "worker Linda, Natal, RN"},
		"Ana Souza de Niterói, RJ":                       {"worker Ana Souza, Niterói, RJ"},
		"Pedro do Rio de Janeiro RJ":                     {"worker Pedro, Rio de Janeiro, RJ"},
		"maria de souza de são paulo sp":                 {"worker Maria de Souza, São Paulo, SP"},
		"temos duas pessoas: bia e caio de natal/rn":     {"worker Bia, Natal, RN", "worker Caio, Natal, RN"},
		"add McDonald from porto alegre rs":              {"worker McDonald, Porto Alegre, RS"},
		"john from natal rn and linda from salvador ba":  {"worker John, Natal, RN", "worker Linda, Salvador, BA"},
		"a nova dev Bia, que mora em Recife (PE)":        {"worker Bia, Recife, PE"},
		"Bia, who lives in Recife PE":                    {"worker Bia, Recife, PE"},
		"novos devs: Caio e Duda, que moram em Natal RN": {"worker Caio, Natal, RN", "worker Duda, Natal, RN"},
	}
	for text, want := range tests {
		t.Run(text, func(t *testing.T) {
			if got := lines(Parse(text, team, today)); !slices.Equal(got, want) {
				t.Errorf("Parse =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		})
	}
}

func TestParseTimeOff(t *testing.T) {
	tests := map[string][]string{
		"alex will be off december 4th and 7th, ryan off dec 8. Everyone off from dec 23 to jan 3": {
			"PTO Alexandre Karpinski 2026-12-04 2026-12-04", "PTO Alexandre Karpinski 2026-12-07 2026-12-07",
			"PTO Ryan Lemes 2026-12-08 2026-12-08",
			"PTO Alexandre Karpinski 2026-12-23 2027-01-03", "PTO Heitor Cardozo 2026-12-23 2027-01-03",
			"PTO Ryan Lemes 2026-12-23 2027-01-03", "PTO Tiago Bonatti 2026-12-23 2027-01-03"},
		"Tiago de férias de 15 a 19 de fevereiro": {"Vacation Tiago Bonatti 2027-02-15 2027-02-19"},
		"heitor e ryan de folga 15/02 a 19/02":    {"PTO Heitor Cardozo 2027-02-15 2027-02-19", "PTO Ryan Lemes 2027-02-15 2027-02-19"},
		"tiago bonatti sick 2027-01-11":           {"Sick leave Tiago Bonatti 2027-01-11 2027-01-11"},
		"ryan is off on the 8th":                  {"PTO Ryan Lemes 2026-12-08 2026-12-08"},
		"alex off 4 and 7 dec":                    {"PTO Alexandre Karpinski 2026-12-04 2026-12-04", "PTO Alexandre Karpinski 2026-12-07 2026-12-07"},
		"alex off dec 4, 7":                       {"PTO Alexandre Karpinski 2026-12-04 2026-12-04", "PTO Alexandre Karpinski 2026-12-07 2026-12-07"},
		"todos de férias 23/12/2026 - 03/01/2027": {"Vacation Alexandre Karpinski 2026-12-23 2027-01-03", "Vacation Heitor Cardozo 2026-12-23 2027-01-03", "Vacation Ryan Lemes 2026-12-23 2027-01-03", "Vacation Tiago Bonatti 2026-12-23 2027-01-03"},
		"everyone off jan 4":                      {"PTO Alexandre Karpinski 2027-01-04 2027-01-04", "PTO Heitor Cardozo 2027-01-04 2027-01-04", "PTO Ryan Lemes 2027-01-04 2027-01-04", "PTO Tiago Bonatti 2027-01-04 2027-01-04"},
		"joão off 10/11":                          {"PTO João Lima 2026-11-10 2026-11-10"},
	}
	for text, want := range tests {
		t.Run(text, func(t *testing.T) {
			if got := lines(Parse(text, team, today)); !slices.Equal(got, want) {
				t.Errorf("Parse =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		})
	}
}

func TestParseTeamAndTimeOffTogether(t *testing.T) {
	got := lines(Parse("Marina from Salvador BA. Marina off 15 to 19 feb", team, today))
	want := []string{"worker Marina, Salvador, BA", "PTO Marina 2027-02-15 2027-02-19"}
	if !slices.Equal(got, want) {
		t.Errorf("Parse = %q, want %q", got, want)
	}
}

func TestParseProblems(t *testing.T) {
	tests := map[string]string{
		"two guys from natal rn":        `problem "two guys from natal rn": 2 workers from Natal, RN have no names; write them like "Ana and Bia from Natal RN"`,
		"3 workers. john from natal rn": `problem "3 workers": says 3 workers but names 1`,
		"tiago off 30/02":               `problem "tiago off 30/02": February 2027 has no day 30`,
		"bob off dec 4":                 `problem "bob off dec 4": names no one on the team; the team is Alexandre Karpinski or Heitor Cardozo or Ryan Lemes or Tiago Bonatti or João Lima`,
		"blah blah":                     `problem "blah blah": not understood; write a place like "from Natal RN" or dates like "15 to 19 feb"`,
		"ryan off next week":            `problem "ryan off next week": has no date; write it like "15 to 19 feb" or "2027-02-15"`,
		"john from natal":               `problem "john from natal": not understood; write a place like "from Natal RN" or dates like "15 to 19 feb"`,
	}
	for text, want := range tests {
		t.Run(text, func(t *testing.T) {
			got := lines(Parse(text, team, today))
			if !slices.Contains(got, want) {
				t.Errorf("Parse =\n%s\nwant a line\n%s", strings.Join(got, "\n"), want)
			}
		})
	}
}

func TestAmbiguousFirstNameAsksForTheFullName(t *testing.T) {
	twoAnas := []config.Worker{{Name: "Ana Souza"}, {Name: "Ana Lima"}}
	r := Parse("ana off dec 4", twoAnas, today)
	want := `"ana off dec 4": "ana" could be Ana Souza or Ana Lima; use the full name`
	if len(r.Problems) != 1 || r.Problems[0].String() != want {
		t.Errorf("Problems = %q, want %q", r.Problems, want)
	}
	if got := lines(Parse("ana lima off dec 4", twoAnas, today)); !slices.Equal(got, []string{"PTO Ana Lima 2026-12-04 2026-12-04"}) {
		t.Errorf("full name: %q", got)
	}
}
