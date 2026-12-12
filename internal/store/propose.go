package store

import (
	"errors"
	"io/fs"
	"os"

	"github.com/HeitorMC/reporter/internal/yamlfile"
)

// edit changes a parsed file in memory.
type edit func(doc yamlfile.Document) error

// check validates a file's proposed content, named so its errors say which
// file is wrong.
type check func(name string, data []byte) error

// propose reads path, applies the edit to its tree and checks the result.
// A missing file is edited as an empty one.
func propose(path string, summary []string, e edit, c check) (Change, error) {
	before, existed, err := readIfExists(path)
	if err != nil {
		return Change{}, err
	}
	doc, err := yamlfile.ParseDocument(path, before)
	if err != nil {
		return Change{}, err
	}
	if err := e(doc); err != nil {
		return Change{}, err
	}
	after, err := doc.Bytes()
	if err != nil {
		return Change{}, err
	}
	if err := c(path, after); err != nil {
		return Change{}, err
	}
	return Change{Path: path, Summary: summary, before: before, existed: existed, after: after}, nil
}

func readIfExists(path string) (data []byte, existed bool, err error) {
	data, err = os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	return data, err == nil, err
}
