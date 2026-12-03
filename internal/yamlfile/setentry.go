package yamlfile

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"go.yaml.in/yaml/v3"
)

// SetEntry sets key to value inside the top-level mapping named section,
// creating the file, the section or the key as needed. It edits the parsed
// node tree instead of re-encoding a struct, so the author's comments and the
// order of everything else survive.
func SetEntry(path, section, key, value string) error {
	doc, err := readDocument(path)
	if err != nil {
		return err
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return fmt.Errorf("%s: top level is not a mapping of keys to values", path)
	}
	setScalar(mappingFor(root, section), key, value)
	return writeDocument(path, doc)
}

func readDocument(path string) (*yaml.Node, error) {
	content, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(content, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if doc.Kind == 0 {
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode}}}
	}
	return &doc, nil
}

// mappingFor returns the mapping stored under key in parent, adding an empty
// one when the key is missing or holds nothing.
func mappingFor(parent *yaml.Node, key string) *yaml.Node {
	value := lookup(parent, key)
	if value == nil {
		value = &yaml.Node{Kind: yaml.MappingNode}
		parent.Content = append(parent.Content, plainScalar(key), value)
		return value
	}
	if value.Kind != yaml.MappingNode {
		*value = yaml.Node{Kind: yaml.MappingNode}
	}
	return value
}

func setScalar(mapping *yaml.Node, key, value string) {
	if existing := lookup(mapping, key); existing != nil {
		*existing = *plainScalar(value)
		return
	}
	mapping.Content = append(mapping.Content, plainScalar(key), plainScalar(value))
}

// lookup returns the value node stored under key, or nil when the mapping
// doesn't have it.
func lookup(mapping *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1]
		}
	}
	return nil
}

func plainScalar(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Value: value}
}

func writeDocument(path string, doc *yaml.Node) error {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
