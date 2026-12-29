package mcpserver

import (
	"context"
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/intake"
	"github.com/HeitorMC/reporter/internal/store"
)

var intakeTool = &mcp.Tool{
	Name: "intake",
	Description: "Read a sentence about the team or its time off, the way a person types it in the terminal (\"3 workers. João and Lucas from Natal RN\", \"alex off dec 4 and 7\"), and propose the changes. " +
		"It uses a small grammar; when it can't read a part, it says which, and add_workers or add_time_off take the details instead. Proposes the changes unless confirm is true.",
}

// IntakeInput is the sentence.
type IntakeInput struct {
	Text string `json:"text"`
	confirmInput
}

// IntakeResult is what the sentence said, as changes.
type IntakeResult struct {
	Problems []string `json:"problems" jsonschema:"parts that couldn't be read, and why; nothing is proposed while there are any"`
	WriteResult
}

func (t tools) intake(_ context.Context, _ *mcp.CallToolRequest, in IntakeInput) (*mcp.CallToolResult, IntakeResult, error) {
	cfg, err := t.config()
	if err != nil {
		return nil, IntakeResult{}, err
	}
	r := intake.Parse(in.Text, cfg.Workers, t.today(cfg))
	if !r.Understood() {
		return nil, notUnderstood(r), nil
	}
	res, err := t.applyIntake(r, in.Confirm)
	return nil, IntakeResult{Problems: []string{}, WriteResult: res}, err
}

func notUnderstood(r intake.Result) IntakeResult {
	out := IntakeResult{Problems: []string{}, Changes: []Change{}, Next: "Nothing was proposed. Rewrite those parts, or use add_workers and add_time_off with the details."}
	for _, p := range r.Problems {
		out.Problems = append(out.Problems, p.String())
	}
	return out
}

// applyIntake handles the workers first: time off for a worker the same
// sentence adds is checked once that worker is saved.
func (t tools) applyIntake(r intake.Result, confirm bool) (WriteResult, error) {
	files := t.deps.Files
	var steps []func() (store.Change, error)
	if len(r.Workers) > 0 {
		steps = append(steps, func() (store.Change, error) { return files.AddWorkers(r.Workers...) })
	}
	if len(r.TimeOff) > 0 && (confirm || !needsNewWorkers(r)) {
		steps = append(steps, func() (store.Change, error) { return files.AddTimeOff(r.TimeOff...) })
	}
	res, err := t.offerSteps(confirm, steps)
	if err == nil && !confirm && len(r.TimeOff) > 0 && needsNewWorkers(r) {
		res.Next += " The time off for the new workers is proposed once they're saved."
	}
	return res, err
}

func (t tools) offerSteps(confirm bool, steps []func() (store.Change, error)) (WriteResult, error) {
	all := WriteResult{Changes: []Change{}, Next: nextShow, Applied: confirm}
	for _, step := range steps {
		res, err := t.offer(confirm, step)
		if err != nil {
			return WriteResult{}, err
		}
		all.Changes = append(all.Changes, res.Changes...)
		all.Next = res.Next
	}
	return all, nil
}

func needsNewWorkers(r intake.Result) bool {
	return slices.ContainsFunc(r.TimeOff, func(e config.TimeOffEntry) bool {
		return slices.ContainsFunc(r.Workers, func(w config.Worker) bool { return w.Name == e.Worker })
	})
}
