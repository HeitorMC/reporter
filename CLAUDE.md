# reporter

A CLI that builds the monthly hours worked report for the Globex client and exports it as a PDF. The research behind it is in `docs/RESEARCH.md` and decisions are in `docs/adr/`.

## Go code

Write modern Go for the version in `go.mod`. Before editing a Go file, run the `use-modern-go` skill (from the `modern-go-guidelines` plugin, enabled in `.claude/settings.json`) and follow the guidelines it returns.

## Writing rules

All prose in this repo (docs, README, code comments, commit messages, CLI output) goes through the `humanizer:humanizer` skill before it is written.

Keep it short, clear and plain:

- Say the point directly. Skip intros, summaries and closers.
- No em or en dashes. Use a period, comma, colon or parentheses.
- No bold labels or decorative formatting. Headings use sentence case.
- Code comments explain why, not what, and only when the code doesn't already say it.

## Architecture Decision Records

Architectural decisions are recorded in `docs/adr/`, indexed in `docs/adr/README.md`.

- Before an architectural change (new dependency, data model, module boundaries, infrastructure, cross-cutting patterns), read the index and the relevant ADRs.
- Follow Accepted ADRs. If a requested change conflicts with one, say so and stop for confirmation instead of silently breaking it.
- When your work makes a decision future developers will need the "why" for, or one that is architecturally significant, cross-team, or hard to reverse, write an ADR:
  - copy `docs/adr/template.md` to `docs/adr/$(date +%Y%m%d%H%M)-<decision-slug>.md`, naming the decision, not the topic;
  - status Proposed unless the user has agreed to it;
  - describe the real context and the alternatives considered, not generic pros and cons;
  - add it to the index.
- Don't write ADRs for tiny, temporary, or already-documented decisions.
- Never edit an existing ADR except its status. To change a decision, write a new ADR and set the old one's status to `Superseded by [title](./file.md)`.
- After adding an ADR or changing a status, regenerate the index table from the files.

### The ADR check

`scripts/adr.sh` checks the records, the index, the links in every file agents read, and every place code or docs cite a record. CI runs it on every pull request; run it before pushing.

- `scripts/adr.sh new "<decision title>"` creates a record from the template and adds it to the index.
- `scripts/adr.sh --fix` regenerates the index after a status change.
- Cite a record by its file name without `.md` (`YYYYMMDDHHMM-<decision-slug>`), never by a sequence number. The check fails a citation that names no record. It warns on one that names a superseded or deprecated record, since that comment now points at a decision that no longer stands.
- Once a record is merged, the check allows changes to its Status section only, and only forward:
  - Proposed → Accepted or Rejected
  - Accepted → Deprecated or Superseded
  - Deprecated → Superseded
