# Write data files through one store, proposing before applying

## Status

Accepted

## Context

Until December 2026 people changed `config.yml` and `time_off.yml` by hand, with the example files as a guide. Only the ponto facultativo prompt wrote to `time_off.yml` from code. That works for one person, but coworkers shouldn't have to learn the YAML format, and three new ways of changing the files are on the way: CLI commands, a TUI that reads typed sentences, and an MCP server for agents. If each of them edited the files on its own, each would need its own validation and comment handling, and they would drift apart.

The files are also edited by hand, with comments that explain a choice (like why a city holiday was removed). Re-encoding them from structs would drop those comments.

## Decision

`internal/store` is the one writer for `config.yml`, `time_off.yml` and the edits people make to `holidays/<year>.yml`. Every operation (add or end a worker, add or remove time off, answer a ponto facultativo, remove a holiday, start a client) works in two steps:

1. It proposes a `Change`: it edits the parsed YAML tree in memory, so comments and order survive, and checks the result with the same parsers the report uses to load the files. A change that would make a file invalid fails here, and nothing is written.
2. `Apply` writes it, through a temporary file and a rename, and refuses when the file changed after the proposal.

Callers show the proposal (a summary and a line diff) and ask before applying, unless the user passed `-y` or already answered the question, as with the ponto prompt.

`report holidays fetch` keeps writing its whole file through `holidays.Save`, since it replaces a place's list at once and the file's header says it was generated.

A config with no workers now loads, so `report init` can create a valid file. Building a report is what asks for at least one worker.

Alternatives considered:

- Each caller edits the files itself. Rejected: three copies of the validation and comment handling.
- Re-encode structs on every write. Rejected: it drops the comments people write in these files.
- Write first and validate on the next load. Rejected: a bad edit would only show up when building the report, far from the command that caused it.

## Consequences

- The CLI, the TUI and the MCP server all go through the same checks and error messages.
- A new kind of edit means a new store operation with its own tests; there's no shortcut that writes a file directly.
- The check after each edit re-reads `config.yml` for time off changes, which is fine at this size.
