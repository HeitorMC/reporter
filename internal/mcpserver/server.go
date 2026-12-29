// Package mcpserver serves one client folder to AI agents over the Model
// Context Protocol, so an agent reads and changes the team, time off and
// holidays through the same code as a person
// (202612290934-serve-the-client-folder-to-agents-over-mcp-writes-proposed-then-confirmed). It only reads
// the files of store.InDir(dir).
package mcpserver

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/holidays"
	"github.com/HeitorMC/reporter/internal/report"
	"github.com/HeitorMC/reporter/internal/store"
)

// Deps is what the server needs from outside. Every field must be set.
type Deps struct {
	Files   store.Files
	Now     func() time.Time
	Version string
	// WritePDF writes a month's report.
	WritePDF func(path string, r report.Report, cfg config.Config) error
	// NewFetcher makes the holiday fetcher; it fails without an API key.
	NewFetcher func(model string, progress io.Writer) (holidays.Fetcher, error)
	// Model is the Ollama model the fetcher uses.
	Model string
}

// New makes a server with every tool registered.
func New(deps Deps) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "report", Title: "Monthly hours report", Version: deps.Version}, &mcp.ServerOptions{Instructions: instructions})
	t := tools{deps: deps}
	s.AddPrompt(monthlyReportPrompt, t.monthlyReport)
	mcp.AddTool(s, getTeamTool, t.getTeam)
	mcp.AddTool(s, listTimeOffTool, t.listTimeOff)
	mcp.AddTool(s, listHolidaysTool, t.listHolidays)
	mcp.AddTool(s, previewMonthTool, t.previewMonth)
	addWriteTools(s, t)
	return s
}

// ServeStdio checks dir and serves it on stdin and stdout until the client
// disconnects.
func ServeStdio(ctx context.Context, dir string, deps Deps) error {
	if err := checkDir(dir); err != nil {
		return err
	}
	deps.Files = store.InDir(dir)
	return New(deps).Run(ctx, &mcp.StdioTransport{})
}

func checkDir(dir string) error {
	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("--dir %q: %w", dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("--dir %q is a file; want the client folder that holds config.yml", dir)
	}
	return nil
}

// tools holds the handlers.
type tools struct {
	deps Deps
}

func (t tools) config() (config.Config, error) {
	cfg, err := config.LoadConfig(t.deps.Files.Config)
	if err != nil {
		return config.Config{}, fmt.Errorf("%w; start a client with report init", err)
	}
	return cfg, nil
}

// today is the date in the client's time zone.
func (t tools) today(cfg config.Config) time.Time {
	now := t.deps.Now().In(cfg.Location)
	return calendar.Date(now.Year(), now.Month(), now.Day())
}

func optionalDate(day time.Time) string {
	if day.IsZero() {
		return ""
	}
	return day.Format(time.DateOnly)
}
