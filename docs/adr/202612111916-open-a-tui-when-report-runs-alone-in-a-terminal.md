# Open a TUI when report runs alone in a terminal

## Status

Accepted

## Context

By December 2026 the CLI could do everything with commands and flags (`report init`, `report worker`, `report off`, `report intake`), but coworkers who only open it once a month shouldn't need to remember them. We wanted one place to set up a client, keep the team and time off, and pick dates on a calendar, where every change shows its diff before it's written (202612111628-write-data-files-through-one-store-proposing-before-applying).

Until then, `report` with no arguments built the current month's report with a prompt. Scripts and CI run it with flags (`-y`, `--dry-run`) or without a terminal.

## Decision

`report` with no arguments, when stdin is a terminal, opens a full-screen interface (`internal/tui`) on the client folder in the current directory. Any argument or flag, or no terminal, keeps the command line behavior as it was.

The interface uses Bubble Tea v2, Bubbles v2 and Lip Gloss v2 (charm.land, February 2026 and later); the terminal preview moved to Lip Gloss v2 with it. Huh v2 has no date field and the Bubble Tea date pickers we found (bubble-datepicker v0.1.1 and its fork) are on Bubble Tea v1, so the calendar is our own component: a month grid with weekends dimmed, holidays, pontos facultativos and existing time off marked with a symbol as well as a color, space to mark the first and last day. Typing the dates stays the main way, with the reading shown under the input as it's typed; tab switches to the calendar.

Screens are tested by sending key messages to the model and reading its view, with every command run right away. teatest for Bubble Tea v2 only exists as an unreleased pseudo-version.

Alternatives considered:

- A separate `report tui` command. Rejected: the people the interface is for are the ones least likely to know the command.
- A web UI. Rejected: it needs a server and a browser for a tool that runs once a month on one machine.
- Implementing Huh's `Field` for the calendar. Rejected: the interface needs 17 methods, an accessible mode and themes, for a field only our screen uses.

## Consequences

- People get the guided flow by typing `report`; scripts keep working with flags.
- Building the current month without flags in a terminal now goes through the interface, so the interface needs a screen for the month; `report YYYY-MM` keeps working.
- The Charm v2 modules are new dependencies, and v2 releases need watching while the ecosystem settles.
