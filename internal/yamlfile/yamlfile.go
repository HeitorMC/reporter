// Package yamlfile reads the hand-edited YAML files strictly: an unknown key
// is an error, so a typo like start_date fails loudly instead of being ignored.
package yamlfile

import (
	"errors"
	"fmt"
	"io"
	"os"

	"go.yaml.in/yaml/v3"
)

// Decode reads the YAML file at path into out. An empty file leaves out
// unchanged. A missing file returns an error that matches fs.ErrNotExist.
func Decode(path string, out any) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}
