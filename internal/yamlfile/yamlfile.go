// Package yamlfile reads the hand-edited YAML files strictly: an unknown key
// is an error, so a typo like start_date fails loudly instead of being ignored.
package yamlfile

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"go.yaml.in/yaml/v3"
)

// Decode reads the YAML file at path into out. An empty file leaves out
// unchanged. A missing file returns an error that matches fs.ErrNotExist.
func Decode(path string, out any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return DecodeBytes(path, data, out)
}

// DecodeBytes decodes data, the content of the file called name, into out
// with the same rules as Decode. It lets a proposed edit be checked before it
// is written.
func DecodeBytes(name string, data []byte, out any) error {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}
