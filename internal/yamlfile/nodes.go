package yamlfile

import "go.yaml.in/yaml/v3"

// Lookup returns the value stored under key in mapping, or nil when the
// mapping doesn't have it.
func Lookup(mapping *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1]
		}
	}
	return nil
}

// Child returns the node of kind stored under key in parent, adding an empty
// one when the key is missing or holds something else, like a bare "key:".
func Child(parent *yaml.Node, key string, kind yaml.Kind) *yaml.Node {
	value := Lookup(parent, key)
	if value == nil {
		value = &yaml.Node{Kind: kind}
		parent.Content = append(parent.Content, Plain(key), value)
		return value
	}
	if value.Kind != kind {
		*value = yaml.Node{Kind: kind}
	}
	value.Style &^= yaml.FlowStyle
	return value
}

// Set stores value under key in mapping, replacing the old value but keeping
// its comment.
func Set(mapping *yaml.Node, key string, value *yaml.Node) {
	existing := Lookup(mapping, key)
	if existing == nil {
		mapping.Content = append(mapping.Content, Plain(key), value)
		return
	}
	value.LineComment = existing.LineComment
	*existing = *value
}

// Plain is a scalar written as is, for keys, dates and fixed words.
func Plain(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Value: value}
}

// Text is a string scalar. The encoder quotes it when it would otherwise read
// as something else, like a name "Yes" or "2026".
func Text(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
}

// Pair is one key and value of a mapping. A nil Value leaves the key out.
type Pair struct {
	Key   string
	Value *yaml.Node
}

// Mapping builds a mapping from pairs, in order.
func Mapping(pairs ...Pair) *yaml.Node {
	m := &yaml.Node{Kind: yaml.MappingNode}
	for _, p := range pairs {
		if p.Value != nil {
			m.Content = append(m.Content, Plain(p.Key), p.Value)
		}
	}
	return m
}
