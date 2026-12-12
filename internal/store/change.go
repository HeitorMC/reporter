// Package store is the one writer of a client folder's data files: config.yml,
// time_off.yml and the edits people make to holidays/<year>.yml
// (202612111628-write-data-files-through-one-store-proposing-before-applying). Every write is two steps:
// an operation proposes a Change, checked with the same rules the report
// loads the files with, and nothing touches the disk until Apply.
package store

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Change is a proposed edit of one file.
type Change struct {
	// Path is the file the change writes.
	Path string
	// Summary says what the change does, one line per edit, like
	// `add worker "Ana Souza" (São Paulo, SP)`.
	Summary []string
	before  []byte
	existed bool
	after   []byte
}

// Diff shows the lines the change removes and adds, with a little context.
func (c Change) Diff() string {
	return lineDiff(c.before, c.after)
}

// Apply writes the change. It refuses when the file changed after the change
// was proposed, so an edit made in between is never overwritten.
func (c Change) Apply() error {
	if err := c.checkUnchanged(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(c.Path), 0o755); err != nil {
		return err
	}
	return writeAtomically(c.Path, c.after)
}

func (c Change) checkUnchanged() error {
	now, err := os.ReadFile(c.Path)
	existsNow := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if existsNow != c.existed || !bytes.Equal(now, c.before) {
		return fmt.Errorf("%s changed after this change was proposed; nothing was written, run it again", c.Path)
	}
	return nil
}

// writeAtomically writes through a temporary file in the same folder, so a
// crash never leaves a half-written file behind.
func writeAtomically(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
