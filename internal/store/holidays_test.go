package store

import (
	"testing"
	"time"
)

const baseHolidays = `# Written by report holidays fetch.
year: 2027
locations:
  - state: PR
    city: Guarapuava
    holidays:
      - date: "2027-12-09"
        name: Fundação do Município
        scope: city
        kind: holiday
        source: https://example.org/lei
      - date: "2027-08-15"
        name: Nossa Senhora de Belém
        scope: city
        kind: holiday
        source: https://example.org/lei # checked
`

func TestRemoveHolidayKeepsTheRestAndItsComments(t *testing.T) {
	files := clientDir(t, map[string]string{"holidays/2027.yml": baseHolidays})
	c := must(t)(files.RemoveHoliday("PR", "Guarapuava", date(time.December, 9)))
	if c.Summary[0] != "remove the 09/12/2027 holiday of Guarapuava, PR" {
		t.Errorf("Summary = %q", c.Summary)
	}
	mustApply(t, c)
	assertFile(t, "holidays/2027.yml", `# Written by report holidays fetch.
year: 2027
locations:
  - state: PR
    city: Guarapuava
    holidays:
      - date: "2027-08-15"
        name: Nossa Senhora de Belém
        scope: city
        kind: holiday
        source: https://example.org/lei # checked
`)
}

func TestRemoveHolidayErrors(t *testing.T) {
	files := clientDir(t, map[string]string{"holidays/2027.yml": baseHolidays})
	_, err := files.RemoveHoliday("PR", "Curitiba", date(time.December, 9))
	assertError(t, err, "Curitiba, PR is not in holidays/2027.yml")
	_, err = files.RemoveHoliday("PR", "Guarapuava", date(time.December, 10))
	assertError(t, err, "Guarapuava, PR has no holiday on 10/12/2027 in holidays/2027.yml")
}
