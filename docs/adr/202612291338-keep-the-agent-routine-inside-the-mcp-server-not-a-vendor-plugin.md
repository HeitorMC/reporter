# Keep the agent routine inside the MCP server, not a vendor plugin

## Status

Accepted

## Context

`report mcp` serves a client folder to AI agents with read tools and write tools that only write after `confirm: true` (202612290934-serve-the-client-folder-to-agents-over-mcp-writes-proposed-then-confirmed). The tools alone don't tell an agent the routine: show each diff before confirming, ask about pontos facultativos instead of guessing, ask before spending the Ollama key, use leave_team for someone who left.

The first plan put that routine in a Claude Code plugin with a skill. In December 2026 the user, who works in Claude Code, asked for no lock-in to one vendor: coworkers may use Codex, Hermes Agent, Antigravity, Gemini CLI, VS Code, Cursor or others. Every one of those speaks MCP, and MCP has two places a server can put guidance: the `instructions` string sent on initialize, and prompts the server offers by name.

## Decision

The routine lives in the server. `report mcp` sends instructions on initialize with the rules above, and offers a `monthly_report` prompt (optional month argument) that walks through a month step by step. Clients that support prompts show it as a command; the instructions reach every client.

There is no plugin for any agent. `docs/agents.md` shows how to register the server in each agent we know, each snippet checked against that agent's docs, plus the generic stdio command for any other.

Alternatives considered:

- A Claude Code plugin with a skill. Rejected: it holds the routine in one vendor's format, and other agents would get the tools without the rules.
- One plugin or rules file per agent. Rejected: the same routine copied into several formats drifts, and new agents keep appearing.

## Consequences

- Any MCP agent gets the same tools and the same rules from the same binary.
- The instructions and the prompt are part of the server's interface and are tested like the tools.
- Agents that ignore server instructions or don't support prompts still have the tool descriptions, which repeat the key rules (confirm, the key, pontos).
