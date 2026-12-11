package store

import (
	"os"
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
)

const baseConfig = `# The client.
title: Acme Software - Globex LLC
file_name: Globex
workers:
  - name: Ana Souza # team lead
    state: SP
    city: São Paulo
`

// clientDir makes a client folder in a temp dir, changes into it so error
// messages name plain file names, and writes the given files.
func clientDir(t *testing.T, files map[string]string) Files {
	t.Helper()
	t.Chdir(t.TempDir())
	for name, content := range files {
		if err := os.MkdirAll(dirOf(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return InDir(".")
}

func dirOf(name string) string {
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '/' {
			return name[:i]
		}
	}
	return "."
}

// must fails the test when a proposal errs: must(t)(files.Init(h)).
func must(t *testing.T) func(Change, error) Change {
	return func(c Change, err error) Change {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
}

func mustApply(t *testing.T, c Change) {
	t.Helper()
	if err := c.Apply(); err != nil {
		t.Fatal(err)
	}
}

func assertFile(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s =\n%s\nwant\n%s", path, got, want)
	}
}

func assertError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || err.Error() != want {
		t.Fatalf("error = %v, want %q", err, want)
	}
}

func date(month time.Month, day int) time.Time {
	return calendar.Date(2027, month, day)
}

func worker(name, state, city string) config.Worker {
	return config.Worker{Name: name, State: state, City: city}
}
