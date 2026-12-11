package ollama

import "testing"

func TestFirstJSONValueSkipsTextAndFences(t *testing.T) {
	tests := map[string]string{
		`{"a":1}`:                         `{"a":1}`,
		"Sure:\n```json\n[1,2]\n```\nBye": `[1,2]`,
		`note {"a":{"b":[]}} trailing`:    `{"a":{"b":[]}}`,
	}
	for content, want := range tests {
		got, err := FirstJSONValue(content)
		if err != nil || string(got) != want {
			t.Errorf("FirstJSONValue(%q) = %s, %v; want %s", content, got, err, want)
		}
	}
	if _, err := FirstJSONValue("no json here"); err == nil || err.Error() != "no JSON object or array" {
		t.Errorf("error = %v", err)
	}
}
