package store

import (
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/config"
)

const baseTimeOff = `# Days off.
time_off:
  - worker: Ana Souza # carnival trip
    date: 2027-02-05
    label: PTO
pontos_facultativos:
  2027-02-08: off
`

func TestAddTimeOffWritesADateOrARange(t *testing.T) {
	files := clientDir(t, map[string]string{"config.yml": baseConfig, "time_off.yml": baseTimeOff})
	week := config.TimeOffEntry{Worker: "Ana Souza", From: date(time.March, 15), To: date(time.March, 19), Label: "Vacation"}
	day := config.TimeOffEntry{Worker: "Ana Souza", From: date(time.April, 2), To: date(time.April, 2), Label: "PTO"}
	c := must(t)(files.AddTimeOff(week))
	if c.Summary[0] != `add Vacation for "Ana Souza": 15/03/2027 to 19/03/2027` {
		t.Errorf("Summary = %q", c.Summary)
	}
	mustApply(t, c)
	mustApply(t, must(t)(files.AddTimeOff(day)))
	assertFile(t, "time_off.yml", `# Days off.
time_off:
  - worker: Ana Souza # carnival trip
    date: 2027-02-05
    label: PTO
  - worker: Ana Souza
    from: 2027-03-15
    to: 2027-03-19
    label: Vacation
  - worker: Ana Souza
    date: 2027-04-02
    label: PTO
pontos_facultativos:
  2027-02-08: off
`)
}

func TestAddTimeOffCreatesTheFile(t *testing.T) {
	files := clientDir(t, map[string]string{"config.yml": baseConfig})
	e := config.TimeOffEntry{Worker: "Ana Souza", From: date(time.April, 2), To: date(time.April, 2), Label: "PTO"}
	mustApply(t, must(t)(files.AddTimeOff(e)))
	assertFile(t, "time_off.yml", "time_off:\n  - worker: Ana Souza\n    date: 2027-04-02\n    label: PTO\n")
}

func TestAddTimeOffErrors(t *testing.T) {
	files := clientDir(t, map[string]string{"config.yml": baseConfig, "time_off.yml": baseTimeOff})
	backwards := config.TimeOffEntry{Worker: "Ana Souza", From: date(time.March, 19), To: date(time.March, 15), Label: "PTO"}
	_, err := files.AddTimeOff(backwards)
	assertError(t, err, "time_off.yml: entry 2: Ana Souza: from 2027-03-19 is after to 2027-03-15")
	stranger := config.TimeOffEntry{Worker: "Nobody", From: date(time.March, 1), To: date(time.March, 1), Label: "PTO"}
	_, err = files.AddTimeOff(stranger)
	assertError(t, err, `time_off.yml: entry 2: worker "Nobody" not in config.yml`)
	assertFile(t, "time_off.yml", baseTimeOff)
}

func TestRemoveTimeOff(t *testing.T) {
	files := clientDir(t, map[string]string{"config.yml": baseConfig, "time_off.yml": baseTimeOff})
	_, err := files.RemoveTimeOff(2)
	assertError(t, err, "time off entry 2 doesn't exist; want 1 to 1")
	mustApply(t, must(t)(files.RemoveTimeOff(1)))
	assertFile(t, "time_off.yml", "# Days off.\ntime_off: []\npontos_facultativos:\n  2027-02-08: off\n")
}

func TestAnswerPontoAddsAndReplacesKeepingComments(t *testing.T) {
	files := clientDir(t, map[string]string{"config.yml": baseConfig, "time_off.yml": baseTimeOff})
	mustApply(t, must(t)(files.AnswerPonto(date(time.February, 9), config.PontoOff)))
	mustApply(t, must(t)(files.AnswerPonto(date(time.February, 8), config.PontoWorked)))
	assertFile(t, "time_off.yml", `# Days off.
time_off:
  - worker: Ana Souza # carnival trip
    date: 2027-02-05
    label: PTO
pontos_facultativos:
  2027-02-08: worked
  2027-02-09: off
`)
}

func TestAnswerPontoFillsABareSection(t *testing.T) {
	files := clientDir(t, map[string]string{"config.yml": baseConfig, "time_off.yml": "pontos_facultativos:\n"})
	mustApply(t, must(t)(files.AnswerPonto(date(time.February, 8), config.PontoOff)))
	assertFile(t, "time_off.yml", "pontos_facultativos:\n  2027-02-08: off\n")
}

func TestTimeOffNeedsAValidConfig(t *testing.T) {
	files := clientDir(t, nil)
	_, err := files.AnswerPonto(date(time.February, 8), config.PontoOff)
	assertError(t, err, "open config.yml: no such file or directory")
}
