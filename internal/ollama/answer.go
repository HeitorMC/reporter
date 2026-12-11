package ollama

import (
	"encoding/json/jsontext"
	"errors"
	"strings"
)

// FirstJSONValue returns the first JSON object or array in a model's reply.
// Some models wrap it in a Markdown fence or add a sentence around it, even
// when asked for JSON only.
func FirstJSONValue(content string) (jsontext.Value, error) {
	start := strings.IndexAny(content, "{[")
	if start < 0 {
		return nil, errors.New("no JSON object or array")
	}
	return jsontext.NewDecoder(strings.NewReader(content[start:])).ReadValue()
}
