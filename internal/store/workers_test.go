package store

import (
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/config"
)

func TestAddWorkersKeepsCommentsAndQuotesWhatWouldReadAsSomethingElse(t *testing.T) {
	files := clientDir(t, map[string]string{"config.yml": baseConfig})
	joining := worker("Null", "RN", "Natal")
	joining.Start = date(time.February, 1)
	c := must(t)(files.AddWorkers(worker("João Lima", "RN", "Natal"), joining))
	mustApply(t, c)
	assertFile(t, "config.yml", baseConfig+`  - name: João Lima
    state: RN
    city: Natal
  - name: "Null"
    state: RN
    city: Natal
    start: 2027-02-01
`)
	want := []string{`add worker "João Lima" (Natal, RN)`, `add worker "Null" (Natal, RN)`}
	if len(c.Summary) != 2 || c.Summary[0] != want[0] || c.Summary[1] != want[1] {
		t.Errorf("Summary = %q, want %q", c.Summary, want)
	}
}

func TestAddWorkersFillsTheEmptyListInit(t *testing.T) {
	files := clientDir(t, nil)
	mustApply(t, must(t)(files.Init(Header{Title: "Kooick", FileName: "Kooick"})))
	mustApply(t, must(t)(files.AddWorkers(worker("Marina", "BA", "Salvador"))))
	cfg, err := config.LoadConfig("config.yml")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Workers) != 1 || cfg.Workers[0].City != "Salvador" {
		t.Errorf("Workers = %+v, want Marina in Salvador", cfg.Workers)
	}
}

func TestAddWorkersErrors(t *testing.T) {
	files := clientDir(t, map[string]string{"config.yml": baseConfig})
	tests := map[string]struct {
		w    config.Worker
		want string
	}{
		"repeated name": {worker("Ana Souza", "RJ", "Niterói"), `config.yml: worker 2: name "Ana Souza" repeats worker 1`},
		"bad state":     {worker("João", "XX", "Natal"), `config.yml: worker 2: João: state "XX" is not a Brazilian state code like "SP"`},
		"no city":       {worker("João", "RN", ""), "config.yml: worker 2: João: city is empty"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := files.AddWorkers(tt.w)
			assertError(t, err, tt.want)
			assertFile(t, "config.yml", baseConfig)
		})
	}
}

func TestEndWorker(t *testing.T) {
	files := clientDir(t, map[string]string{"config.yml": baseConfig})
	mustApply(t, must(t)(files.EndWorker("Ana Souza", date(time.March, 31))))
	assertFile(t, "config.yml", baseConfig+"    end: 2027-03-31\n")
	_, err := files.EndWorker("Nobody", date(time.March, 31))
	assertError(t, err, `worker "Nobody" not in config.yml`)
}

func TestEndWorkerBeforeStart(t *testing.T) {
	files := clientDir(t, map[string]string{"config.yml": baseConfig + "    start: 2027-02-01\n"})
	_, err := files.EndWorker("Ana Souza", date(time.January, 15))
	assertError(t, err, "config.yml: worker 1: Ana Souza: end 2027-01-15 is before start 2027-02-01")
}

func TestRemoveWorker(t *testing.T) {
	files := clientDir(t, map[string]string{"config.yml": baseConfig})
	mustApply(t, must(t)(files.RemoveWorker("Ana Souza")))
	cfg, err := config.LoadConfig("config.yml")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Workers) != 0 {
		t.Errorf("Workers = %+v, want none", cfg.Workers)
	}
}

func TestRemoveWorkerRefusesWhileTheyHaveTimeOff(t *testing.T) {
	files := clientDir(t, map[string]string{
		"config.yml":   baseConfig,
		"time_off.yml": "time_off:\n  - {worker: Ana Souza, date: 2027-02-15}\n",
	})
	_, err := files.RemoveWorker("Ana Souza")
	assertError(t, err, `can't remove "Ana Souza" while it has time off (time_off.yml: entry 1: worker "Ana Souza" not in config.yml); remove that first, or end the worker instead`)
	assertFile(t, "config.yml", baseConfig)
}
