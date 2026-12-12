package yamlfile

import (
	"bytes"
	"fmt"

	"go.yaml.in/yaml/v3"
)

// Document is a YAML file kept as a node tree. Edits go through the tree
// instead of re-encoding a struct, so the author's comments and the order of
// everything else survive.
type Document struct {
	name string
	root *yaml.Node
}

// ParseDocument parses data, the content of the file called name. Empty data
// gives an empty mapping. The top level must be a mapping.
func ParseDocument(name string, data []byte) (Document, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return Document{}, fmt.Errorf("%s: %w", name, err)
	}
	if doc.Kind == 0 {
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode}}}
	}
	if doc.Content[0].Kind != yaml.MappingNode {
		return Document{}, fmt.Errorf("%s: top level is not a mapping of keys to values", name)
	}
	return Document{name: name, root: &doc}, nil
}

// Top returns the top-level mapping.
func (d Document) Top() *yaml.Node {
	return d.root.Content[0]
}

// Bytes encodes the document with 2-space indents, the style of the
// hand-edited files.
func (d Document) Bytes() ([]byte, error) {
	var buf bytes.Buffer
	if err := encode(&buf, d.root); err != nil {
		return nil, fmt.Errorf("%s: %w", d.name, err)
	}
	return buf.Bytes(), nil
}

func encode(buf *bytes.Buffer, v any) error {
	enc := yaml.NewEncoder(buf)
	enc.SetIndent(2)
	if err := enc.Encode(v); err != nil {
		return err
	}
	return enc.Close()
}
