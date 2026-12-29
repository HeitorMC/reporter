package mcpserver

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/HeitorMC/reporter/internal/config"
)

var getTeamTool = &mcp.Tool{
	Name:        "get_team",
	Description: "The client's report settings and its workers, sorted by name, with where they live and the first and last day each one was on the team.",
}

type noInput struct{}

// Team is config.yml as an agent sees it.
type Team struct {
	Title       string   `json:"title" jsonschema:"the report's first line"`
	FileName    string   `json:"file_name" jsonschema:"the PDF is saved as YYYY-MM_<file_name>.pdf"`
	HoursPerDay int      `json:"hours_per_day"`
	Workers     []Worker `json:"workers"`
}

// Worker is one person billed to the client.
type Worker struct {
	Name  string `json:"name"`
	State string `json:"state" jsonschema:"two-letter Brazilian state code"`
	City  string `json:"city"`
	Start string `json:"start,omitempty" jsonschema:"first day on the team, YYYY-MM-DD; empty means no limit"`
	End   string `json:"end,omitempty" jsonschema:"last day on the team (they left), YYYY-MM-DD; empty means still on it"`
}

func (t tools) getTeam(context.Context, *mcp.CallToolRequest, noInput) (*mcp.CallToolResult, Team, error) {
	cfg, err := t.config()
	if err != nil {
		return nil, Team{}, err
	}
	team := Team{Title: cfg.Title, FileName: cfg.FileName, HoursPerDay: cfg.HoursPerDay, Workers: []Worker{}}
	for _, w := range config.SortedByName(cfg.Workers) {
		team.Workers = append(team.Workers, Worker{Name: w.Name, State: w.State, City: w.City, Start: optionalDate(w.Start), End: optionalDate(w.End)})
	}
	return nil, team, nil
}

var listTimeOffTool = &mcp.Tool{
	Name:        "list_time_off",
	Description: "Every time off entry in file order, numbered the way removing one refers to it, and the team's answer for each ponto facultativo already decided.",
}

// TimeOff is time_off.yml as an agent sees it.
type TimeOff struct {
	Entries []TimeOffEntry `json:"entries"`
	Pontos  []PontoAnswer  `json:"pontos_facultativos"`
}

// TimeOffEntry is one day or range of days off.
type TimeOffEntry struct {
	Number int    `json:"number" jsonschema:"position in time_off.yml, from 1"`
	Worker string `json:"worker"`
	From   string `json:"from" jsonschema:"YYYY-MM-DD"`
	To     string `json:"to" jsonschema:"YYYY-MM-DD; equal to from for one day"`
	Label  string `json:"label" jsonschema:"as the report shows it, like PTO or Vacation"`
}

// PontoAnswer says whether the team took a ponto facultativo off.
type PontoAnswer struct {
	Date   string `json:"date" jsonschema:"YYYY-MM-DD"`
	Answer string `json:"answer" jsonschema:"off or worked"`
}

func (t tools) listTimeOff(context.Context, *mcp.CallToolRequest, noInput) (*mcp.CallToolResult, TimeOff, error) {
	cfg, err := t.config()
	if err != nil {
		return nil, TimeOff{}, err
	}
	timeOff, err := config.LoadTimeOff(t.deps.Files.TimeOff, cfg.Workers)
	if err != nil {
		return nil, TimeOff{}, err
	}
	out := TimeOff{Entries: []TimeOffEntry{}, Pontos: []PontoAnswer{}}
	for i, e := range timeOff.Entries {
		out.Entries = append(out.Entries, TimeOffEntry{Number: i + 1, Worker: e.Worker, From: e.From.Format(time.DateOnly), To: e.To.Format(time.DateOnly), Label: e.Label})
	}
	answers := timeOff.PontoAnswers()
	for _, day := range slices.Sorted(maps.Keys(answers)) {
		out.Pontos = append(out.Pontos, PontoAnswer{Date: day, Answer: string(answers[day])})
	}
	return nil, out, nil
}
