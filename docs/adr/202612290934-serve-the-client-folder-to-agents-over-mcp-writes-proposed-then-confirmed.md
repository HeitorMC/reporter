# Serve the client folder to agents over MCP, writes proposed then confirmed

## Status

Accepted

## Context

By December 2026 a person could keep a client's team, time off and holidays through the full-screen interface or the commands, all writing through one store that proposes a change before applying it (202612111628-write-data-files-through-one-store-proposing-before-applying). The next step was letting an AI agent do the monthly routine ("Ryan is off on the 8th, everyone is off from the 23rd, build December") without a person typing each command, while keeping the same checks and the same rule that nothing is written before a person agrees.

The Model Context Protocol is how Claude Code and other agent clients call local tools. Its official Go SDK (`github.com/modelcontextprotocol/go-sdk`, v1.9.1 in December 2026) infers each tool's input and output schemas from Go structs and runs over stdio, so the server is the same `report` binary.

## Decision

`report mcp --dir <client folder>` runs an MCP server on stdin and stdout, in `internal/mcpserver`. It only reads and writes the files of `store.InDir(dir)`.

Read tools return structured data: `get_team`, `list_time_off`, `list_holidays` and `preview_month`, which also returns the text preview a person sees and, while a ponto facultativo of the month has no answer, lists those instead of building the report.

Write tools go through the store. Called without `confirm: true`, a write tool returns the proposed change (its summary and diff) and writes nothing; the agent shows it to the person and calls again with `confirm: true`. A tool that spends the Ollama key always needs `confirm: true` and says so in its description.

Alternatives considered:

- Read-only tools only. Rejected: the agent could build the report but the person would still type every change, which is most of the monthly work.
- Writes applied directly, trusting the agent client's own approval prompt. Rejected: clients differ in what they show, and the diff of the YAML file is what makes a change checkable.
- A separate binary or an HTTP server. Rejected: stdio is what local agent clients start, and one binary keeps install to `go install`.

## Consequences

- An agent and a person change the files through the same code and see the same errors.
- Every new store operation can become a tool with little code, but each needs its own propose and confirm test.
- The tool descriptions are part of the interface: they tell the agent when to ask the person, so they change with care.
