package mcpserver

import (
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestInitializeSendsTheInstructions(t *testing.T) {
	got := connect(t, clientFolder(t)).InitializeResult().Instructions
	for _, want := range []string{"confirm: true only after they agree", "fetch_holidays spends the person's Ollama key", "Never guess"} {
		if !strings.Contains(got, want) {
			t.Errorf("instructions are missing %q:\n%s", want, got)
		}
	}
}

func TestListsTheMonthlyReportPrompt(t *testing.T) {
	res, err := connect(t, clientFolder(t)).ListPrompts(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Prompts) != 1 || res.Prompts[0].Name != "monthly_report" || res.Prompts[0].Arguments[0].Name != "month" || res.Prompts[0].Arguments[0].Required {
		t.Errorf("prompts = %+v", res.Prompts)
	}
}

func promptText(t *testing.T, s *mcp.ClientSession, args map[string]string) string {
	t.Helper()
	res, err := s.GetPrompt(t.Context(), &mcp.GetPromptParams{Name: "monthly_report", Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Messages) != 1 || res.Messages[0].Role != "user" {
		t.Fatalf("messages = %+v", res.Messages)
	}
	return res.Messages[0].Content.(*mcp.TextContent).Text
}

func TestMonthlyReportPromptFillsTheMonth(t *testing.T) {
	session := connect(t, clientFolder(t))
	if got := promptText(t, session, map[string]string{"month": "2027-01"}); !strings.HasPrefix(got, "Help me build the hours report for 2027-01.") || !strings.Contains(got, "call write_pdf") {
		t.Errorf("prompt:\n%s", got)
	}
	if got := promptText(t, session, nil); !strings.HasPrefix(got, "Help me build the hours report for 2026-09.") {
		t.Errorf("default month:\n%s", got)
	}
	if got := promptText(t, connect(t, t.TempDir()), nil); !strings.HasPrefix(got, "Help me build the hours report for the current month.") {
		t.Errorf("no config:\n%s", got)
	}
}
