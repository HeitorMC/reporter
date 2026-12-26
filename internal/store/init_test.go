package store

import (
	"testing"

	"github.com/HeitorMC/reporter/internal/config"
)

func TestInitWritesAConfigThatLoads(t *testing.T) {
	files := clientDir(t, nil)
	mustApply(t, must(t)(files.Init(Header{Title: "Acme Software - Kooick", FileName: "Kooick"})))
	assertFile(t, "config.yml", `# Workers and settings for one client. Change it with report worker add,
# report worker leave, or by hand.
title: Acme Software - Kooick
file_name: Kooick
hours_per_day: 8
timezone: America/Sao_Paulo
workers: []
`)
	if _, err := config.LoadConfig("config.yml"); err != nil {
		t.Fatal(err)
	}
}

func TestInitRefusesAnExistingClient(t *testing.T) {
	files := clientDir(t, map[string]string{"config.yml": baseConfig})
	_, err := files.Init(Header{Title: "Other", FileName: "Other"})
	assertError(t, err, "config.yml already exists; this folder already has a client")
}

func TestInitChecksTheHeader(t *testing.T) {
	files := clientDir(t, nil)
	_, err := files.Init(Header{Title: "Kooick", FileName: "a/b"})
	assertError(t, err, `config.yml: file_name "a/b" must be a plain name like "Globex"; the PDF is saved as YYYY-MM_<file_name>.pdf`)
}
