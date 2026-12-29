package mcpserver

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// instructions reach every MCP client on initialize, whatever agent it is,
// so the rules for writing live in the server, not in one vendor's plugin
// (202612291338-keep-the-agent-routine-inside-the-mcp-server-not-a-vendor-plugin).
const instructions = `This server keeps one client's monthly hours report: the team (config.yml), their time off (time_off.yml), state and city holidays (holidays/<year>.yml), and the month's PDF.
- Read with get_team, list_time_off, list_holidays and preview_month.
- Every other tool only proposes its change and returns a diff. Show the diff to the person; call the tool again with confirm: true only after they agree.
- preview_month lists pontos facultativos without an answer. Ask the person whether the team took each one off, then use answer_ponto. Never guess.
- fetch_holidays spends the person's Ollama key and takes about a minute per place: always ask first.
- Someone who left the team gets leave_team, which keeps the months they worked. Nothing here deletes a worker.
- The monthly_report prompt walks through a whole month.`

var monthlyReportPrompt = &mcp.Prompt{
	Name:        "monthly_report",
	Title:       "Build a month's hours report",
	Description: "Walk through one month: check the team and time off, answer the pontos facultativos, preview the report and write the PDF, confirming each change with the person.",
	Arguments: []*mcp.PromptArgument{{
		Name: "month", Description: "YYYY-MM, like 2027-01; the current month when left out",
	}},
}

const routine = `Help me build the hours report for %s.
1. Call get_team and list_time_off. Show me the team and the time off that touches this month, and ask whether anyone joined, left or was off and isn't there yet.
2. For each change I mention, call the matching tool without confirm, show me the diff, and call it again with confirm: true only after I agree. Someone who left gets leave_team.
3. Call list_holidays for the year. If a place the team lives in wasn't fetched, ask me before calling fetch_holidays, since it spends my Ollama key.
4. Call preview_month. If it lists unanswered pontos facultativos, ask me about each one and record my answer with answer_ponto, then preview again.
5. Show me the preview. When I approve it, call write_pdf for this month and tell me the file it wrote.`

func (t tools) monthlyReport(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	month := req.Params.Arguments["month"]
	if month == "" {
		month = t.currentMonth()
	}
	text := fmt.Sprintf(routine, month)
	return &mcp.GetPromptResult{
		Description: "The monthly report routine for " + month,
		Messages:    []*mcp.PromptMessage{{Role: "user", Content: &mcp.TextContent{Text: text}}},
	}, nil
}

// currentMonth is today's month in the client's time zone, or a plain phrase
// when the folder has no config.yml yet.
func (t tools) currentMonth() string {
	cfg, err := t.config()
	if err != nil {
		return "the current month"
	}
	return t.today(cfg).Format("2006-01")
}
