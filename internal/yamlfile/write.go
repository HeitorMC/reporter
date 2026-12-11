package yamlfile

import (
	"bytes"
	"fmt"
	"os"
	"strings"
)

// Write encodes v as YAML into path, with header as a comment block on top.
func Write(path, header string, v any) error {
	var buf bytes.Buffer
	for line := range strings.SplitSeq(header, "\n") {
		fmt.Fprintf(&buf, "# %s\n", line)
	}
	buf.WriteString("\n")
	if err := encode(&buf, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
