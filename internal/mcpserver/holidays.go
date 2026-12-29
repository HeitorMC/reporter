package mcpserver

import (
	"context"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/HeitorMC/reporter/internal/holidays"
)

var listHolidaysTool = &mcp.Tool{
	Name:        "list_holidays",
	Description: "The state and city holidays fetched for one year, for each place a worker lives in, each with the page it came from. National holidays aren't listed: the report computes them. A place with fetched false hasn't been fetched yet.",
}

// YearInput picks a year; zero means the current one.
type YearInput struct {
	Year int `json:"year,omitempty" jsonschema:"like 2027; leave out for the current year"`
}

// Holidays is one year of holidays/<year>.yml, for the team's places.
type Holidays struct {
	Year   int     `json:"year"`
	Places []Place `json:"places"`
}

// Place is one state and city and its holidays.
type Place struct {
	State    string    `json:"state"`
	City     string    `json:"city"`
	Fetched  bool      `json:"fetched"`
	Holidays []Holiday `json:"holidays"`
}

// Holiday is one state or city holiday.
type Holiday struct {
	Date   string `json:"date" jsonschema:"YYYY-MM-DD"`
	Name   string `json:"name"`
	Scope  string `json:"scope" jsonschema:"state or city"`
	Kind   string `json:"kind" jsonschema:"holiday or ponto_facultativo"`
	Source string `json:"source" jsonschema:"the page the date was read from"`
}

func (t tools) listHolidays(_ context.Context, _ *mcp.CallToolRequest, in YearInput) (*mcp.CallToolResult, Holidays, error) {
	cfg, err := t.config()
	if err != nil {
		return nil, Holidays{}, err
	}
	year := in.Year
	if year == 0 {
		year = t.today(cfg).Year()
	}
	file, err := holidays.LoadOrNew(t.deps.Files.HolidaysDir, year)
	if err != nil {
		return nil, Holidays{}, err
	}
	out := Holidays{Year: year, Places: []Place{}}
	for _, p := range holidays.PlacesToFetch(cfg.Workers, holidays.File{}, true) {
		out.Places = append(out.Places, placeOf(file, p))
	}
	return nil, out, nil
}

func placeOf(file holidays.File, p holidays.Place) Place {
	place := Place{State: p.State, City: p.City, Fetched: file.Has(p.State, p.City), Holidays: []Holiday{}}
	for _, h := range file.For(p.State, p.City) {
		place.Holidays = append(place.Holidays, Holiday{Date: h.Date.Format(time.DateOnly), Name: h.Name, Scope: string(h.Scope), Kind: string(h.Kind), Source: h.Source})
	}
	return place
}
