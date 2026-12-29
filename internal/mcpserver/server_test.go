package mcpserver

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/HeitorMC/reporter/internal/store"
)

// fixedNow is 30 September 2026 at noon in São Paulo.
func fixedNow() time.Time {
	return time.Date(2026, time.September, 30, 15, 0, 0, 0, time.UTC)
}

// clientFolder copies the CLI fixtures (four workers, PTO on 04/09/2026, a
// city holiday on 08/09) into a temp folder.
func clientFolder(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../cli/testdata")); err != nil {
		t.Fatal(err)
	}
	return dir
}

// connect starts the server on dir and returns a client session talking to
// it over the SDK's in-memory transport.
func connect(t *testing.T, dir string) *mcp.ClientSession {
	t.Helper()
	server := New(Deps{Files: store.InDir(dir), Now: fixedNow, Version: "test"})
	serverEnd, clientEnd := mcp.NewInMemoryTransports()
	if _, err := server.Connect(t.Context(), serverEnd, nil); err != nil {
		t.Fatal(err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	session, err := client.Connect(t.Context(), clientEnd, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}

// call calls a tool and decodes its structured result into out.
func call(t *testing.T, s *mcp.ClientSession, tool string, args map[string]any, out any) {
	t.Helper()
	res, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("%s failed: %s", tool, text(res))
	}
	data, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, out); err != nil {
		t.Fatalf("%s returned %s: %v", tool, data, err)
	}
}

// callError calls a tool that should fail and returns its message.
func callError(t *testing.T, s *mcp.ClientSession, tool string, args map[string]any) string {
	t.Helper()
	res, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		return err.Error()
	}
	if !res.IsError {
		t.Fatalf("%s succeeded; want an error", tool)
	}
	return text(res)
}

func text(res *mcp.CallToolResult) string {
	var parts []string
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}
	return strings.Join(parts, "\n")
}

func TestListsTheReadTools(t *testing.T) {
	res, err := connect(t, clientFolder(t)).ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
	}
	if got := strings.Join(names, ","); got != "get_team,list_holidays,list_time_off,preview_month" {
		t.Errorf("tools = %s", got)
	}
}
