# Build the report as a Go CLI

## Status

Accepted

## Context

Once a month, one person builds the hours worked report for the Globex client by hand in Google Docs and sends it as a PDF. The team has four workers (October 2026). The tool has one user, runs once a month, and needs a month picker, a preview and a PDF.

We considered four options in October 2026:

- A single-file web app (HTML/JS, print to PDF). The UI is nice, but the data lives in browser storage and print margins vary between browsers.
- A Rails app with models for workers, holidays and time off. It gives a UI and history, but it's a lot to set up and host for one report a month.
- A Ruby or Node script. Either would work. Ruby has a good `holidays` gem, and Node could reuse the Chromium that Playwright already installed.
- A Go CLI.

## Decision

Build a Go CLI named `report`. With no arguments it builds the current month; `report YYYY-MM` builds a given month. Configuration lives in YAML files in the repo.

Go builds one binary with no runtime to install, can embed fonts and templates with `go:embed`, and has what the date math and table tests need in the standard library. Go 1.27 was already installed through mise.

## Consequences

- Installing is copying one binary. A report built next year doesn't depend on a Ruby or Node version.
- There is no UI. Workers, holidays and time off are edited as YAML files.
- Go has no library that covers Brazilian state and city holidays well, so holidays need their own solution (see the holiday ADRs).
- A web UI later would need a separate decision. The calculation code can be reused behind it.
