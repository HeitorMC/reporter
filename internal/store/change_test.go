package store

import (
	"os"
	"testing"
	"time"
)

func TestApplyRefusesAFileChangedAfterTheProposal(t *testing.T) {
	files := clientDir(t, map[string]string{"config.yml": baseConfig})
	c := must(t)(files.EndWorker("Ana Souza", date(time.March, 31)))
	edited := baseConfig + "# edited by hand meanwhile\n"
	if err := os.WriteFile("config.yml", []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	assertError(t, c.Apply(), "config.yml changed after this change was proposed; nothing was written, run it again")
	assertFile(t, "config.yml", edited)
}

func TestApplyRefusesAFileCreatedAfterTheProposal(t *testing.T) {
	files := clientDir(t, nil)
	c := must(t)(files.Init(Header{Title: "Kooick", FileName: "Kooick"}))
	if err := os.WriteFile("config.yml", []byte(baseConfig), 0o644); err != nil {
		t.Fatal(err)
	}
	assertError(t, c.Apply(), "config.yml changed after this change was proposed; nothing was written, run it again")
}

func TestDiffShowsChangesWithContext(t *testing.T) {
	before := []byte("a\nb\nc\nd\ne\nf\ng\nh\n")
	after := []byte("a\nB\nc\nd\ne\nf\ng\nh\ni\n")
	want := `  a
- b
+ B
  c
  d
  ...
  g
  h
+ i
`
	if got := lineDiff(before, after); got != want {
		t.Errorf("diff =\n%s\nwant\n%s", got, want)
	}
}

func TestDiffOfANewFileIsAllAdded(t *testing.T) {
	if got := lineDiff(nil, []byte("x: 1\n")); got != "+ x: 1\n" {
		t.Errorf("diff = %q", got)
	}
}
