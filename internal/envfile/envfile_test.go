package envfile

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRead(t *testing.T) {
	path := write(t, "# secrets\n\nOLLAMA_API_KEY=abc123\nexport REPORT_OLLAMA_URL = \"http://localhost:9\"\nEMPTY=\nQUOTED='a=b'\n")
	got, err := Read(path)
	want := map[string]string{"OLLAMA_API_KEY": "abc123", "REPORT_OLLAMA_URL": "http://localhost:9", "EMPTY": "", "QUOTED": "a=b"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Read = %v, %v; want %v", got, err, want)
	}
}

func TestReadDropsTrailingCommentsFromUnquotedValues(t *testing.T) {
	path := write(t, "A=abc123 # work key\nB=abc123\t# tab\nC=abc#123\nD=\"abc # kept\"\nE='x # kept'\nF=\"abc\" # note\n")
	got, err := Read(path)
	want := map[string]string{"A": "abc123", "B": "abc123", "C": "abc#123", "D": "abc # kept", "E": "x # kept", "F": "abc"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Read = %v, %v; want %v", got, err, want)
	}
}

func TestReadMissingFileIsEmpty(t *testing.T) {
	got, err := Read(filepath.Join(t.TempDir(), ".env"))
	if err != nil || len(got) != 0 {
		t.Errorf("Read = %v, %v", got, err)
	}
}

func TestReadErrorNeverShowsTheLine(t *testing.T) {
	path := write(t, "OK=1\nsk-secret-without-equals\n")
	_, err := Read(path)
	if err == nil || err.Error() != path+": line 2: want KEY=VALUE" || strings.Contains(err.Error(), "secret") {
		t.Errorf("error = %v", err)
	}
}

func TestLookupPrefersTheEnvironment(t *testing.T) {
	env := map[string]string{"A": "from env"}
	getenv := func(key string) string { return env[key] }
	file := map[string]string{"A": "from file", "B": "from file"}
	if got := Lookup("A", getenv, file); got != "from env" {
		t.Errorf("Lookup(A) = %q", got)
	}
	if got := Lookup("B", getenv, file); got != "from file" {
		t.Errorf("Lookup(B) = %q", got)
	}
}

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
