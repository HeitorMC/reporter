package mcpserver

import (
	"context"
	"fmt"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/store"
)

func addWriteTools(s *mcp.Server, t tools) {
	mcp.AddTool(s, addWorkersTool, t.addWorkers)
	mcp.AddTool(s, leaveTeamTool, t.leaveTeam)
	mcp.AddTool(s, addTimeOffTool, t.addTimeOff)
	mcp.AddTool(s, removeTimeOffTool, t.removeTimeOff)
	mcp.AddTool(s, answerPontoTool, t.answerPonto)
	mcp.AddTool(s, removeHolidayTool, t.removeHoliday)
	mcp.AddTool(s, intakeTool, t.intake)
	mcp.AddTool(s, writePDFTool, t.writePDF)
	mcp.AddTool(s, fetchHolidaysTool, t.fetchHolidays)
}

var addWorkersTool = &mcp.Tool{
	Name:        "add_workers",
	Description: "Add workers to the team in config.yml. Proposes the change unless confirm is true.",
}

// AddWorkersInput is the workers to add.
type AddWorkersInput struct {
	Workers []Worker `json:"workers"`
	confirmInput
}

func (t tools) addWorkers(_ context.Context, _ *mcp.CallToolRequest, in AddWorkersInput) (*mcp.CallToolResult, WriteResult, error) {
	workers := make([]config.Worker, 0, len(in.Workers))
	for _, w := range in.Workers {
		cw, err := workerFrom(w)
		if err != nil {
			return nil, WriteResult{}, err
		}
		workers = append(workers, cw)
	}
	res, err := t.offer(in.Confirm, func() (store.Change, error) { return t.deps.Files.AddWorkers(workers...) })
	return nil, res, err
}

func workerFrom(w Worker) (config.Worker, error) {
	start, err := optionalDay("start", w.Start)
	if err != nil {
		return config.Worker{}, fmt.Errorf("%s: %w", w.Name, err)
	}
	end, err := optionalDay("end", w.End)
	if err != nil {
		return config.Worker{}, fmt.Errorf("%s: %w", w.Name, err)
	}
	return config.Worker{Name: w.Name, State: w.State, City: w.City, Start: start, End: end}, nil
}

var leaveTeamTool = &mcp.Tool{
	Name:        "leave_team",
	Description: "Record the last day of a worker who left the team. They stay in the months they worked and drop out after that day. Use this, not deleting, for someone who left. Proposes the change unless confirm is true.",
}

// LeaveTeamInput names the worker and their last day.
type LeaveTeamInput struct {
	Name    string `json:"name"`
	LastDay string `json:"last_day" jsonschema:"YYYY-MM-DD"`
	confirmInput
}

func (t tools) leaveTeam(_ context.Context, _ *mcp.CallToolRequest, in LeaveTeamInput) (*mcp.CallToolResult, WriteResult, error) {
	day, err := requiredDay("last_day", in.LastDay)
	if err != nil {
		return nil, WriteResult{}, err
	}
	res, err := t.offer(in.Confirm, func() (store.Change, error) { return t.deps.Files.LeaveTeam(in.Name, day) })
	return nil, res, err
}

var answerPontoTool = &mcp.Tool{
	Name:        "answer_ponto",
	Description: "Record whether the team took a ponto facultativo off (off) or worked (worked). Ask the person; never guess. Proposes the change unless confirm is true.",
}

// AnswerPontoInput is one ponto facultativo and the team's answer.
type AnswerPontoInput struct {
	Date   string `json:"date" jsonschema:"YYYY-MM-DD, as preview_month lists it"`
	Answer string `json:"answer" jsonschema:"off or worked"`
	confirmInput
}

func (t tools) answerPonto(_ context.Context, _ *mcp.CallToolRequest, in AnswerPontoInput) (*mcp.CallToolResult, WriteResult, error) {
	day, err := requiredDay("date", in.Date)
	if err != nil {
		return nil, WriteResult{}, err
	}
	answer := config.PontoAnswer(in.Answer)
	if answer != config.PontoOff && answer != config.PontoWorked {
		return nil, WriteResult{}, fmt.Errorf("answer %q must be off or worked", in.Answer)
	}
	res, err := t.offer(in.Confirm, func() (store.Change, error) { return t.deps.Files.AnswerPonto(day, answer) })
	return nil, res, err
}

var removeHolidayTool = &mcp.Tool{
	Name:        "remove_holiday",
	Description: "Remove one fetched state or city holiday that is wrong, from holidays/<year>.yml. Proposes the change unless confirm is true.",
}

// RemoveHolidayInput is the place and the date of the holiday.
type RemoveHolidayInput struct {
	State string `json:"state"`
	City  string `json:"city"`
	Date  string `json:"date" jsonschema:"YYYY-MM-DD"`
	confirmInput
}

func (t tools) removeHoliday(_ context.Context, _ *mcp.CallToolRequest, in RemoveHolidayInput) (*mcp.CallToolResult, WriteResult, error) {
	day, err := requiredDay("date", in.Date)
	if err != nil {
		return nil, WriteResult{}, err
	}
	res, err := t.offer(in.Confirm, func() (store.Change, error) { return t.deps.Files.RemoveHoliday(in.State, in.City, day) })
	return nil, res, err
}

func requiredDay(field, value string) (time.Time, error) {
	day, err := calendar.ParseDate(value)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s: %w", field, err)
	}
	return day, nil
}

func optionalDay(field, value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	return requiredDay(field, value)
}
