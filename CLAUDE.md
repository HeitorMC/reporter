# reporter

A CLI that builds the monthly hours worked report for the Globex client and exports it as a PDF. The research behind it is in `docs/RESEARCH.md`, decisions are in `docs/adr/`, and the domain is mapped in `docs/capability-map.md`.

## Commands

- `make check`: gofmt, go vet, `go fix -diff`, `go test -race`, the ADR check and the capability map check. Run it before every commit.
- `make e2e`: end-to-end tests (build tag `e2e`) that build the real binary and run it.
- `make build`: builds `./report`.

## Workflow

- Plan features in `.plans/` (local only, in `.git/info/exclude`), split into phases with checks. Show the plan and wait for approval before writing code.
- Stick to the plan. If it has to change, update the plan first and say why.
- Every feature gets unit tests and an end-to-end run of the real binary. Run both; never report untested work as done.
- End each phase with its checks, then `/commit`. One phase is one commit.

## Code review

Review PRs and branches with the `review-that-runs` skill in `.claude/skills/`, a Go port of an open-source review skill. It runs the gates and the CLI in a worktree and writes local notes. It never posts; the reviewer decides what to post.

## Go code

Write modern Go for the version in `go.mod`. Before editing a Go file, run the `use-modern-go` skill (from the `modern-go-guidelines` plugin, enabled in `.claude/settings.json`) and follow the guidelines it returns.

### Nil checks

From [Excessive nil pointer checks in Go](https://konradreiche.com/blog/excessive-nil-pointer-checks-in-go/):

- Validate outside input once, where it becomes a typed value: CLI arguments, the YAML files, HTTP responses. Code past that point trusts it.
- Dependencies are never nil. Handle a constructor's error where it's called; never pass a nil on. Don't check a struct's dependencies for nil inside its methods.
- Model an optional state explicitly (a zero value with a documented meaning, or a type that degrades on purpose), not with a nil pointer.
- Fail loud. Return errors with context; don't log and continue, and don't swallow them.

### Clean code

From [Clean Code para agentes de IA](https://akitaonrails.com/2026/04/20/clean-code-para-agentes-de-ia/):

- Functions of 4 to 20 lines; split longer ones. Files under 500 lines, split by responsibility.
- One responsibility per function and package. Names specific enough to grep: no `data`, `handler`, `Manager`, `util`.
- Guard clauses and early returns; at most 2 levels of nesting.
- No duplicated logic; extract it.
- Error messages include the bad value and what was expected: `time_off.yml: entry 3: worker "Diego Rocah" not in config.yml`.
- Inject dependencies (clock, filesystem paths, HTTP client, stdin and stdout, the holiday fetcher) through constructors or parameters. No package-level state.
- Tests replace external I/O with named fakes (`fakeFetcher`, `fixedClock`), not inline stubs. Every new function gets a test; every bug fix a regression test.
- Exported identifiers get a doc comment with their intent. When a line exists because of a decision, cite the ADR by file name.
- Don't delete existing comments during a refactor unless they're wrong.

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

## Capabilities

`docs/capability-map.md` has one entry per capability: what it owns, the words it uses, what it is not, its contracts, where its code lives and the decisions that bind it. **Before changing a capability's code, read its entry.** A change that adds a capability, moves code between capabilities or changes what one owns updates that entry in the same PR, and the **Is not** line is the one to check. Use the words in an entry's **Language** line in code, API and UI copy; a new word goes into `docs/glossary.md` first (create it with the first word that needs a definition).

<!-- BEGIN GENERATED by capability-map.sh: do not edit; change the map, then run it with --fix -->
| Capability | Context | What it is |
| --- | --- | --- |
| [workers](docs/capability-map.md#workers) | Team | the people billed to the client, each with a location and the dates they joined or left the team. |
| [time-off](docs/capability-map.md#time-off) | Team | days a worker didn't work that no calendar can predict, like PTO. |
| [national-holidays](docs/capability-map.md#national-holidays) | Calendar | the Brazilian national holidays every worker has off. |
| [local-holidays](docs/capability-map.md#local-holidays) | Calendar | state and city holidays for the places workers live, fetched once a year and reviewed. |
| [monthly-report](docs/capability-map.md#monthly-report) | Reporting | for one month, each worker's worked days and hours, and the list of their hours off. |
| [report-preview](docs/capability-map.md#report-preview) | Reporting | the report drawn in the terminal, with a prompt to write the PDF, quit, or edit time off. |
| [report-pdf](docs/capability-map.md#report-pdf) | Reporting | the one-page A4 PDF sent to the boss, matching the Google Docs layout. |
<!-- END GENERATED by capability-map.sh -->
