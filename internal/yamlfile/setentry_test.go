package yamlfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSetEntryAddsToAnExistingSectionAndKeepsComments(t *testing.T) {
	path := writeFile(t, `# Days off.
time_off:
  - worker: Diego Rocha # the one with the city holiday
    date: 2026-09-04
# Answers for the whole team.
pontos_facultativos:
  2026-12-24: off
`)
	if err := SetEntry(path, "pontos_facultativos", "2026-12-31", "worked"); err != nil {
		t.Fatal(err)
	}
	want := `# Days off.
time_off:
  - worker: Diego Rocha # the one with the city holiday
    date: 2026-09-04
# Answers for the whole team.
pontos_facultativos:
  2026-12-24: off
  2026-12-31: worked
`
	assertContent(t, path, want)
}

func TestSetEntryReplacesAnExistingKey(t *testing.T) {
	path := writeFile(t, "pontos_facultativos:\n  2026-12-24: off\n")
	if err := SetEntry(path, "pontos_facultativos", "2026-12-24", "worked"); err != nil {
		t.Fatal(err)
	}
	assertContent(t, path, "pontos_facultativos:\n  2026-12-24: worked\n")
}

func TestSetEntryAddsTheSection(t *testing.T) {
	path := writeFile(t, "time_off: []\n")
	if err := SetEntry(path, "pontos_facultativos", "2027-02-08", "off"); err != nil {
		t.Fatal(err)
	}
	assertContent(t, path, "time_off: []\npontos_facultativos:\n  2027-02-08: off\n")
}

func TestSetEntryFillsAnEmptySection(t *testing.T) {
	path := writeFile(t, "pontos_facultativos:\n")
	if err := SetEntry(path, "pontos_facultativos", "2027-02-08", "off"); err != nil {
		t.Fatal(err)
	}
	assertContent(t, path, "pontos_facultativos:\n  2027-02-08: off\n")
}

func TestSetEntryCreatesTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "time_off.yml")
	if err := SetEntry(path, "pontos_facultativos", "2027-02-08", "off"); err != nil {
		t.Fatal(err)
	}
	assertContent(t, path, "pontos_facultativos:\n  2027-02-08: off\n")
}

func TestSetEntryRejectsANonMappingFile(t *testing.T) {
	path := writeFile(t, "- just\n- a list\n")
	want := path + ": top level is not a mapping of keys to values"
	if err := SetEntry(path, "pontos_facultativos", "2027-02-08", "off"); err == nil || err.Error() != want {
		t.Fatalf("error = %v, want %q", err, want)
	}
}

func assertContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("file =\n%s\nwant\n%s", got, want)
	}
}
