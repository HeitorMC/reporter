package holidays

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

// Trace is one place's fetch as JSON, for comparing models and prompts later:
// what the model did, what it answered, how that was normalized, and what the
// checks kept and dropped. It holds only public data: the place, the model,
// the searches, the page URLs and the answer. No worker names, no key.
type Trace struct {
	State      string      `json:"state"`
	City       string      `json:"city"`
	Year       int         `json:"year"`
	Model      string      `json:"model"`
	StartedAt  time.Time   `json:"started_at"`
	DurationMS int64       `json:"duration_ms"`
	Answer     Answer      `json:"answer"`
	Kept       []Candidate `json:"kept"`
	Dropped    []Drop      `json:"dropped"`
}

// KeptCandidates returns the kept holidays in the same string shape as the
// normalized entries, so a trace can compare the two directly.
func (r Result) KeptCandidates() []Candidate {
	kept := make([]Candidate, 0, len(r.Kept))
	for _, h := range r.Kept {
		kept = append(kept, Candidate{Date: h.Date.Format(time.DateOnly), Name: h.Name, Scope: string(h.Scope), Kind: string(h.Kind), SourceURL: h.Source})
	}
	return kept
}

// WriteTrace writes t into dir as <year>-<STATE>-<city>-<time>.json, creating
// dir if needed, and returns the file's path.
func WriteTrace(dir string, t Trace) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("trace folder: %w", err)
	}
	data, err := json.Marshal(t, jsontext.WithIndent("  "))
	if err != nil {
		return "", fmt.Errorf("trace for %s/%s: %w", t.State, t.City, err)
	}
	name := fmt.Sprintf("%d-%s-%s-%s.json", t.Year, t.State, slug(t.City), t.StartedAt.UTC().Format("20060102T150405Z"))
	path := filepath.Join(dir, name)
	return path, os.WriteFile(path, append(data, '\n'), 0o644)
}

// slug keeps letters and digits, accents included, and turns everything else
// into single dashes: "São Paulo" becomes "são-paulo".
func slug(s string) string {
	fields := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	return strings.Join(fields, "-")
}
