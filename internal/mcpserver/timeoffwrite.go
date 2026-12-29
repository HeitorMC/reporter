package mcpserver

import (
	"cmp"
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/store"
)

var addTimeOffTool = &mcp.Tool{
	Name:        "add_time_off",
	Description: "Add days off for workers to time_off.yml: one day, or a range whose weekends and holidays don't count. Proposes the change unless confirm is true.",
}

// AddTimeOffInput is the entries to add.
type AddTimeOffInput struct {
	Entries []NewTimeOff `json:"entries"`
	confirmInput
}

// NewTimeOff is one day or range off for one worker.
type NewTimeOff struct {
	Worker string `json:"worker" jsonschema:"the worker's name as get_team lists it"`
	From   string `json:"from" jsonschema:"YYYY-MM-DD"`
	To     string `json:"to,omitempty" jsonschema:"YYYY-MM-DD; leave out for one day"`
	Label  string `json:"label,omitempty" jsonschema:"as the report shows it; PTO when left out"`
}

func (t tools) addTimeOff(_ context.Context, _ *mcp.CallToolRequest, in AddTimeOffInput) (*mcp.CallToolResult, WriteResult, error) {
	entries := make([]config.TimeOffEntry, 0, len(in.Entries))
	for _, e := range in.Entries {
		entry, err := timeOffFrom(e)
		if err != nil {
			return nil, WriteResult{}, err
		}
		entries = append(entries, entry)
	}
	res, err := t.offer(in.Confirm, func() (store.Change, error) { return t.deps.Files.AddTimeOff(entries...) })
	return nil, res, err
}

func timeOffFrom(e NewTimeOff) (config.TimeOffEntry, error) {
	from, err := requiredDay("from", e.From)
	if err != nil {
		return config.TimeOffEntry{}, fmt.Errorf("%s: %w", e.Worker, err)
	}
	to, err := requiredDay("to", cmp.Or(e.To, e.From))
	if err != nil {
		return config.TimeOffEntry{}, fmt.Errorf("%s: %w", e.Worker, err)
	}
	return config.TimeOffEntry{Worker: e.Worker, From: from, To: to, Label: cmp.Or(e.Label, config.DefaultTimeOffLabel)}, nil
}

var removeTimeOffTool = &mcp.Tool{
	Name:        "remove_time_off",
	Description: "Remove one time off entry by the number list_time_off gives it. Proposes the change unless confirm is true.",
}

// RemoveTimeOffInput is the entry number.
type RemoveTimeOffInput struct {
	Number int `json:"number" jsonschema:"from list_time_off"`
	confirmInput
}

func (t tools) removeTimeOff(_ context.Context, _ *mcp.CallToolRequest, in RemoveTimeOffInput) (*mcp.CallToolResult, WriteResult, error) {
	res, err := t.offer(in.Confirm, func() (store.Change, error) { return t.deps.Files.RemoveTimeOff(in.Number) })
	return nil, res, err
}
