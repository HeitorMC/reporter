# reporter

A CLI that builds the monthly hours worked report for the Globex client and exports it as a PDF. The research behind it is in `docs/RESEARCH.md`.

## Go code

Write modern Go for the version in `go.mod`. Before editing a Go file, run the `use-modern-go` skill (from the `modern-go-guidelines` plugin, enabled in `.claude/settings.json`) and follow the guidelines it returns.

## Writing rules

All prose in this repo (docs, README, code comments, commit messages, CLI output) goes through the `humanizer:humanizer` skill before it is written.

Keep it short, clear and plain:

- Say the point directly. Skip intros, summaries and closers.
- No em or en dashes. Use a period, comma, colon or parentheses.
- No bold labels or decorative formatting. Headings use sentence case.
- Code comments explain why, not what, and only when the code doesn't already say it.
