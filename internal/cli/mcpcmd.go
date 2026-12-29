package cli

import (
	"context"
	"fmt"
)

const mcpUsage = `Usage: report mcp [--dir DIR]

Serves the client folder DIR (the current folder by default) to an AI agent
over the Model Context Protocol, on stdin and stdout. Point an MCP client at
this command; it isn't meant to be run by hand.

Flags:
  --dir DIR   the client folder that holds config.yml (default .)
`

func (a App) runMCP(ctx context.Context, args []string) error {
	var dir string
	fs := newCommandFlags("mcp")
	fs.StringVar(&dir, "dir", ".", "")
	values, err := a.parseCommand(fs, args, mcpUsage, 0, "only --dir")
	if err != nil || values == nil {
		return err
	}
	if err := a.MCP(ctx, dir); err != nil {
		return fmt.Errorf("mcp: %w", err)
	}
	return nil
}
