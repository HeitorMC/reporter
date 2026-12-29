package mcpserver

import (
	"path/filepath"

	"github.com/HeitorMC/reporter/internal/store"
)

// WriteResult is what every write tool returns: the change it proposes or
// made, and what the agent should do next.
type WriteResult struct {
	Applied bool     `json:"applied" jsonschema:"true when the files were written"`
	Changes []Change `json:"changes"`
	Next    string   `json:"next" jsonschema:"what to do next"`
}

// Change is one file's proposed or written change.
type Change struct {
	File    string   `json:"file" jsonschema:"path inside the client folder"`
	Summary []string `json:"summary"`
	Diff    string   `json:"diff" jsonschema:"lines removed (- ) and added (+ ), with context"`
}

const (
	nextShow    = "Nothing was written. Show the summary and diff to the person; if they agree, call this tool again with the same arguments and confirm: true."
	nextWritten = "Written."
)

// confirmInput is embedded in every write tool's input.
type confirmInput struct {
	Confirm bool `json:"confirm,omitempty" jsonschema:"false or left out: only propose the change and write nothing; true: write it, after the person agreed"`
}

// offer proposes a change and applies it only when confirm is set
// (202612290934-serve-the-client-folder-to-agents-over-mcp-writes-proposed-then-confirmed).
// The call with confirm proposes again from the current files.
func (t tools) offer(confirm bool, propose func() (store.Change, error)) (WriteResult, error) {
	c, err := propose()
	if err != nil {
		return WriteResult{}, err
	}
	res := WriteResult{Changes: []Change{t.changeOf(c)}, Next: nextShow}
	if !confirm {
		return res, nil
	}
	if err := c.Apply(); err != nil {
		return WriteResult{}, err
	}
	res.Applied, res.Next = true, nextWritten
	return res, nil
}

func (t tools) changeOf(c store.Change) Change {
	return Change{File: t.relative(c.Path), Summary: c.Summary, Diff: c.Diff()}
}

// relative names a file the way it appears inside the client folder.
func (t tools) relative(path string) string {
	rel, err := filepath.Rel(filepath.Dir(t.deps.Files.Config), path)
	if err != nil {
		return path
	}
	return rel
}
