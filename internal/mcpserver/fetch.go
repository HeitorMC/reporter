package mcpserver

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/HeitorMC/reporter/internal/holidays"
)

var fetchHolidaysTool = &mcp.Tool{
	Name: "fetch_holidays",
	Description: "Fetch the state and city holidays of one year for the places the team lives in, with an AI model that searches official sites. " +
		"It spends the person's Ollama key and takes about a minute per place, so always ask before calling it with confirm: true. Without confirm it only lists the places it would fetch. Ask the person to check the result against each source.",
}

// FetchInput picks the year and whether to fetch places already fetched.
type FetchInput struct {
	YearInput
	Force bool `json:"force,omitempty" jsonschema:"fetch places already in the file again"`
	confirmInput
}

// FetchResult is a fetch's plan or outcome.
type FetchResult struct {
	WriteResult
	Log string `json:"log" jsonschema:"what the fetch kept and dropped, per place"`
}

func (t tools) fetchHolidays(ctx context.Context, _ *mcp.CallToolRequest, in FetchInput) (*mcp.CallToolResult, FetchResult, error) {
	cfg, err := t.config()
	if err != nil {
		return nil, FetchResult{}, err
	}
	year := in.Year
	if year == 0 {
		year = t.today(cfg).Year()
	}
	file, err := holidays.LoadOrNew(t.deps.Files.HolidaysDir, year)
	if err != nil {
		return nil, FetchResult{}, err
	}
	todo := holidays.PlacesToFetch(cfg.Workers, file, in.Force)
	if len(todo) == 0 || !in.Confirm {
		return nil, t.fetchPlan(year, todo), nil
	}
	res, err := t.runFetch(ctx, file, todo)
	return nil, res, err
}

func (t tools) fetchPlan(year int, todo []holidays.Place) FetchResult {
	path := t.relative(holidays.Path(t.deps.Files.HolidaysDir, year))
	if len(todo) == 0 {
		return FetchResult{Changes: []Change{}, Next: fmt.Sprintf("Every place is already in %s; use force to fetch them again.", path)}
	}
	summary := fmt.Sprintf("fetch the %d holidays of %s with %s", year, placeList(todo), t.deps.Model)
	return FetchResult{Changes: []Change{{File: path, Summary: []string{summary}}},
		Next: "Nothing was fetched. This spends the person's Ollama key and takes about a minute per place; ask them, and call again with confirm: true only if they agree."}
}

func (t tools) runFetch(ctx context.Context, file holidays.File, todo []holidays.Place) (FetchResult, error) {
	fetcher, err := t.deps.NewFetcher(t.deps.Model, io.Discard)
	if err != nil {
		return FetchResult{}, err
	}
	var log strings.Builder
	u := holidays.Updater{Fetcher: fetcher, Dir: t.deps.Files.HolidaysDir, Out: &log, Now: t.deps.Now, Model: t.deps.Model}
	saved, err := u.Run(ctx, file, todo)
	if err != nil {
		return FetchResult{}, err
	}
	path := t.relative(holidays.Path(t.deps.Files.HolidaysDir, file.Year))
	res := FetchResult{Applied: saved > 0, Changes: []Change{{File: path, Summary: []string{fmt.Sprintf("saved %d of %d places", saved, len(todo))}}},
		Next: "Show the person what was kept and ask them to check each date against its source.", Log: log.String()}
	return res, nil
}

func placeList(places []holidays.Place) string {
	names := make([]string, len(places))
	for i, p := range places {
		names[i] = p.City + " " + p.State
	}
	return strings.Join(names, ", ")
}
