package yamlfile

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type sample struct {
	Name string `yaml:"name"`
}

func TestDecodeReadsKnownFields(t *testing.T) {
	var got sample
	if err := Decode(writeFile(t, "name: Ana Souza\n"), &got); err != nil || got.Name != "Ana Souza" {
		t.Fatalf("Decode = %+v, %v", got, err)
	}
}

func TestDecodeRejectsUnknownFields(t *testing.T) {
	err := Decode(writeFile(t, "name: Ana Souza\nstart_date: 2026-01-01\n"), &sample{})
	if err == nil || !strings.Contains(err.Error(), "start_date") {
		t.Fatalf("Decode error = %v, want one naming start_date", err)
	}
}

func TestDecodeEmptyFileLeavesOutUnchanged(t *testing.T) {
	got := sample{Name: "unchanged"}
	if err := Decode(writeFile(t, ""), &got); err != nil || got.Name != "unchanged" {
		t.Fatalf("Decode = %+v, %v", got, err)
	}
}

func TestDecodeMissingFileMatchesErrNotExist(t *testing.T) {
	err := Decode(filepath.Join(t.TempDir(), "missing.yml"), &sample{})
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Decode error = %v, want fs.ErrNotExist", err)
	}
}

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "file.yml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
