package mcpserver

import (
	"context"
	"fmt"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/month"
	"github.com/HeitorMC/reporter/internal/preview"
	"github.com/HeitorMC/reporter/internal/report"
)

var previewMonthTool = &mcp.Tool{
	Name: "preview_month",
	Description: "The hours worked report for one month: worked days and hours per worker and their hours off, as data and as the text preview a person sees. " +
		"While a ponto facultativo of the month has no answer, the report isn't built and unanswered_pontos lists them; ask the person whether the team took each one off.",
}

// MonthInput picks a month; empty means the current one.
type MonthInput struct {
	Month string `json:"month,omitempty" jsonschema:"YYYY-MM, like 2026-09; leave out for the current month"`
}

// MonthPreview is one month's report.
type MonthPreview struct {
	Month            string      `json:"month" jsonschema:"YYYY-MM"`
	Worked           []WorkedRow `json:"worked"`
	Off              []OffRow    `json:"off"`
	UnansweredPontos []PontoDay  `json:"unanswered_pontos" jsonschema:"pontos facultativos of the month without an answer; the report waits for them"`
	Warnings         []string    `json:"warnings"`
	Preview          string      `json:"preview" jsonschema:"the report as text, the way the terminal shows it"`
}

// WorkedRow is one worker's worked days and hours.
type WorkedRow struct {
	Name  string `json:"name"`
	Days  int    `json:"days"`
	Hours int    `json:"hours"`
}

// OffRow is one worker's hours off and why.
type OffRow struct {
	Name    string   `json:"name"`
	Reasons []string `json:"reasons" jsonschema:"one per holiday or time off period, like PTO (15/mar - 19/mar)"`
	Days    int      `json:"days"`
	Hours   int      `json:"hours"`
}

// PontoDay is a ponto facultativo waiting for the team's answer.
type PontoDay struct {
	Date string `json:"date" jsonschema:"YYYY-MM-DD"`
	Name string `json:"name"`
}

func (t tools) previewMonth(_ context.Context, _ *mcp.CallToolRequest, in MonthInput) (*mcp.CallToolResult, MonthPreview, error) {
	m, err := t.loadMonth(in.Month)
	if err != nil {
		return nil, MonthPreview{}, err
	}
	out, err := buildPreview(m.cfg, m.input, m.warnings)
	return nil, out, err
}

// loadedMonth is what one month's report is built from.
type loadedMonth struct {
	cfg      config.Config
	input    report.Input
	warnings []string
}

func (t tools) loadMonth(text string) (loadedMonth, error) {
	cfg, err := t.config()
	if err != nil {
		return loadedMonth{}, err
	}
	start, err := t.monthStart(cfg, text)
	if err != nil {
		return loadedMonth{}, err
	}
	local, warnings, err := month.Holidays(t.deps.Files.HolidaysDir, start.Year())
	if err != nil {
		return loadedMonth{}, err
	}
	in, err := month.Input(cfg, t.deps.Files.TimeOff, local, start)
	return loadedMonth{cfg: cfg, input: in, warnings: warnings}, err
}

func (t tools) monthStart(cfg config.Config, text string) (time.Time, error) {
	if text == "" {
		today := t.today(cfg)
		return calendar.Date(today.Year(), today.Month(), 1), nil
	}
	m, err := time.Parse("2006-01", text)
	if err != nil {
		return time.Time{}, fmt.Errorf("month %q is not YYYY-MM, like 2026-09", text)
	}
	return calendar.Date(m.Year(), m.Month(), 1), nil
}

// buildPreview lists the unanswered pontos facultativos instead of building
// the report while there are any (202612011501-ask-about-each-ponto-facultativo).
func buildPreview(cfg config.Config, in report.Input, warnings []string) (MonthPreview, error) {
	out := MonthPreview{Month: in.Month.Format("2006-01"), Worked: []WorkedRow{}, Off: []OffRow{}, UnansweredPontos: []PontoDay{}, Warnings: append([]string{}, warnings...)}
	if pending := report.Unanswered(in); len(pending) > 0 {
		for _, d := range pending {
			out.UnansweredPontos = append(out.UnansweredPontos, PontoDay{Date: d.Date.Format(time.DateOnly), Name: d.Name})
		}
		return out, nil
	}
	r, err := report.Build(in)
	if err != nil {
		return MonthPreview{}, err
	}
	fillRows(&out, r)
	out.Preview = ansi.Strip(preview.String(r, cfg.Title, warnings))
	return out, nil
}

func fillRows(out *MonthPreview, r report.Report) {
	for _, w := range r.Worked {
		out.Worked = append(out.Worked, WorkedRow{Name: w.Name, Days: w.Days, Hours: w.Hours})
	}
	for _, o := range r.Off {
		out.Off = append(out.Off, OffRow{Name: o.Name, Reasons: o.Reasons, Days: o.Days, Hours: o.Hours})
	}
}
