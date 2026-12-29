# Using report from an AI agent

`report mcp` is a standard [Model Context Protocol](https://modelcontextprotocol.io) server over stdio. Any agent that speaks MCP can use it; nothing here depends on one vendor.

What every agent gets on connect:

- Tools to read the team, time off, holidays and a month's report, and tools to change them. A change is only proposed, with its diff, until the agent calls the tool again with `confirm: true`, after you agree.
- Instructions telling the agent to show you each diff, to ask about pontos facultativos instead of guessing, and to ask before `fetch_holidays`, which spends your Ollama key.
- A prompt, `monthly_report`, that walks through a whole month. Agents that support MCP prompts show it as a command.

## The command

Every agent below runs the same command:

```sh
report mcp --dir /path/to/client-folder
```

- `--dir` is the client folder that holds `config.yml`. Use an absolute path: agents start servers from their own working folder.
- `report` must be on the `PATH` the agent sees. `go install` puts it in `$(go env GOPATH)/bin`; if the agent can't find it, use the full path to the binary as the command.
- For `fetch_holidays`, put `OLLAMA_API_KEY=...` in a `.env` inside the client folder. The server reads it from there, so it doesn't need to be in the agent's environment.

The examples use `/home/me/reports/kooick` as the client folder.

## Claude Code

```sh
claude mcp add report -- report mcp --dir /home/me/reports/kooick
```

The prompt shows up as `/mcp__report__monthly_report`. [Claude Code MCP docs](https://code.claude.com/docs/en/mcp)

## Codex CLI

```sh
codex mcp add report -- report mcp --dir /home/me/reports/kooick
```

Or in `~/.codex/config.toml`:

```toml
[mcp_servers.report]
command = "report"
args = ["mcp", "--dir", "/home/me/reports/kooick"]
```

[Codex MCP docs](https://developers.openai.com/codex/mcp)

## Hermes Agent

In `~/.hermes/config.yaml`, then `/reload-mcp` in a chat:

```yaml
mcp_servers:
  report:
    command: report
    args: ["mcp", "--dir", "/home/me/reports/kooick"]
```

Hermes passes only a few safe variables to stdio servers, which is fine here: the key comes from the client folder's `.env`. [Hermes Agent MCP docs](https://hermes-agent.nousresearch.com/docs/user-guide/features/mcp)

## Antigravity

In the agent panel's menu, open MCP Servers, then Manage MCP Servers, then View raw config, and add to `mcp_config.json`:

```json
{
  "mcpServers": {
    "report": {
      "command": "report",
      "args": ["mcp", "--dir", "/home/me/reports/kooick"]
    }
  }
}
```

[Antigravity MCP docs](https://antigravity.google/docs/mcp)

## Gemini CLI

In `~/.gemini/settings.json`, or `.gemini/settings.json` in a project:

```json
{
  "mcpServers": {
    "report": {
      "command": "report",
      "args": ["mcp", "--dir", "/home/me/reports/kooick"]
    }
  }
}
```

[Gemini CLI MCP docs](https://geminicli.com/docs/tools/mcp-server)

## VS Code

In `.vscode/mcp.json`, or the user profile's `mcp.json`. VS Code uses `servers`, not `mcpServers`:

```json
{
  "servers": {
    "report": {
      "type": "stdio",
      "command": "report",
      "args": ["mcp", "--dir", "/home/me/reports/kooick"]
    }
  }
}
```

[VS Code MCP configuration reference](https://code.visualstudio.com/docs/copilot/reference/mcp-configuration)

## Cursor

In `~/.cursor/mcp.json`, or `.cursor/mcp.json` in a project, the same `mcpServers` shape as Gemini CLI above. [Cursor MCP docs](https://cursor.com/docs/mcp)

## Any other agent

Look for the place it lists MCP servers and add a stdio server whose command is `report` with the arguments `mcp --dir <client folder>`. Most agents use the `mcpServers` shape above.

## Trying it

Ask the agent to build this month's report, or run the `monthly_report` prompt. It should show you the team, ask about anything missing, show a diff before each change and ask before fetching holidays.
