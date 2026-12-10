package yamlfile

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Write encodes v as YAML into path, with header as a comment block on top.
func Write(path, header string, v any) error {
	var buf bytes.Buffer
	for line := range strings.SplitSeq(header, "\n") {
		fmt.Fprintf(&buf, "# %s\n", line)
	}
	buf.WriteString("\n")
	return encodeFile(path, &buf, v)
}

// encodeFile appends v to buf as YAML with 2-space indents, the style of the
// hand-edited files, and writes buf to path.
func encodeFile(path string, buf *bytes.Buffer, v any) error {
	enc := yaml.NewEncoder(buf)
	enc.SetIndent(2)
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
