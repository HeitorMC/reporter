---
name: review-that-runs
description: Review a pull request or branch of this repo (the Go `report` CLI) by running it, not just reading it. Checks out the change in an isolated worktree, runs the Go gates and the repo's ADR and capability-map checks, checks new Go code against the Modern Go Guidelines for the go.mod version, builds the CLI and runs it on real months, renders the PDF and compares it to the reference, verifies every finding before writing it, and writes the review to a local notes file with one proof line per finding. Then removes the worktree and everything it started. Posts nothing. Use when asked to review a PR, branch or diff in this repo.
license: MIT
metadata:
  author: geeksilva97
  port: Go port of Codeminer42/skills review-that-runs 2.0 for this repo
  version: "2.0-go.1"
---

# Review that runs (Go port)

A Go port of Codeminer42's [`review-that-runs`](https://github.com/Codeminer42/skills/tree/main/review-that-runs). The upstream skill detects any stack and drives web apps in Chrome. This repo is one Go CLI that writes a PDF, so the port runs the Go gates, runs the binary and reads its PDF instead. The upstream post [Six weeks of AI code review: what it caught and what it let through](https://blog.codeminer42.com/six-weeks-of-ai-code-review-what-it-caught-and-what-it-let-through/) tells what these rules caught and missed over 79 real PRs.

The review is a first pass for a human to read, cut and post. The agent checks, the human decides. Nothing here approves or blocks a PR.

## Hard rules

1. Verify before you claim. Anything you can't prove against the code on the branch doesn't become a comment. A false positive you kill is the system working.
2. Never touch the user's working tree. Fetch the change and `git worktree add --detach` into `<state>/<pr|branch>-<N>/worktree/`, never inside the repo.
3. Nothing reaches the code host. No `gh pr review`, no `gh pr comment`. The deliverable is the notes file; posting it is the user's call.
4. Run the CLI. A green `go test` and a careful read don't show what the boss receives. Build the binary from the worktree, run it on real months and read the PDF it writes (see Running the CLI). If it can't run, say so and name the reason.
5. Every finding ends with a proof line: `*Verified:*` when you tested it, `*Inferred:*` when you only read it, with the reason you couldn't test. No proof line, no comment.
6. Mark what you changed to make it run. Any edit to fixtures, config or env carries a `// REVIEW SCRATCH: not part of the PR` comment (or `# REVIEW SCRATCH` in YAML), and the overview names it.
7. Leave nothing behind. The worktree, background processes and files the review wrote outside `<state>` are removed before the notes path is reported, also when the review aborts. Only the notes file, its `shots/` and the profile survive.
8. Never call Ollama for real without asking. `report holidays fetch` spends the user's key and hits the network. Use the fake fetcher the tests use. A live call needs the user's yes and `OLLAMA_API_KEY`; otherwise list it as blocked.

## Flow

Track progress in a todo list with exactly these steps, in order:

1. Detect: find the remote and build the project profile (below) from the change's head.
2. Target: read the PR's metadata and diff, fetch its head, note the head SHA and the base branch.
3. Spec: find the ticket in the branch name, title or description. Unreachable? The PR description is the spec. Say which one you used.
4. Big picture: read `CLAUDE.md`, `docs/RESEARCH.md`, `docs/adr/README.md` and the ADRs the change touches, and the `docs/capability-map.md` entries for every capability the change touches (match the changed paths to the Lives in lines). A diff can be locally correct and still wrong for the system.
5. What changed: one business-level paragraph. "Counts a holiday that falls on PTO once", never "renamed a to b and added an if".
6. Scope check: the spec against the diff. Matches, misses pieces, or does things nobody asked for.
7. Find problems: correctness, design, decisions and modern Go (see What to look for). Open every changed file at the PR's revision. When an exported function, CLI flag or YAML field changes, find every other caller and reader, including the ones the diff doesn't touch.
8. Verify: test each finding before writing it up. Prefer a failing test that reproduces it. Discard what doesn't hold.
9. Write: fill the template.
10. Tighten: cut filler, restated findings and praise adjectives. Run the prose through the `humanizer:humanizer` skill: the comments go out under the user's name.
11. Check anchors: every anchor must land on a line the PR diff shows.
12. Clean up: tear down everything the review started (below), then report the notes path.

## Detecting the project

The remote decides how to fetch. Everything else comes from the change's head, since a PR can change `go.mod` or the CI config.

| Remote | Metadata and diff | Fetch the head |
|---|---|---|
| GitHub | `gh pr view <N> --json title,body,headRefOid,baseRefName`, `gh pr diff <N>` | `git fetch origin pull/<N>/head` |
| None, or plain git | The user names the branch and its base | the local branch, or `git fetch origin <branch>` |

Diff against the merge base (`git diff <base>...<head>`, three dots). Two dots against a moved base shows other people's commits as the PR's.

Build the profile from the head:

- Go version: the `go` and `toolchain` lines in `go.mod`. This is also the version the Modern Go Guidelines use.
- Gates: read `.github/workflows/` first. What CI runs is what will judge the PR. A `Makefile` target usually wraps the same steps.
- Tools: `golangci-lint` runs only if the repo has a `.golangci.yml`. `pdftotext` and `pdftoppm` (poppler) read the PDF.
- Fixtures: `config.yml`, `time_off.yml`, `holidays/<year>.yml`, and testdata under `internal/`.

Save the profile to `<state>/profile.md` with the head SHA it was built from. Reuse it on the next review unless `go.mod`, `go.sum` or a CI file changed since that SHA. Copy it as the first line of the validation run, for example: "GitHub PR, Go 1.27 CLI, gates from `.github/workflows/ci.yml`: gofmt, vet, test -race, adr.sh, capability-map.sh."

## Gates

Run these in the worktree, in this order, and report each one:

```sh
go mod download
test -z "$(gofmt -l .)"
go vet ./...
go build ./...
go test -race -count=1 ./...
go fix -diff ./...                                   # modernizers; a non-empty diff is a finding
golangci-lint run                                    # only with .golangci.yml
bash scripts/adr.sh --base "$(git merge-base <base> HEAD)"
bash scripts/capability-map.sh
```

Add whatever else the CI workflow runs. A step that needs secrets (a live Ollama call) doesn't run locally: list it under what couldn't be checked.

## What to look for

### Correctness

This is a date calculation. Bugs hide at the edges:

- months starting or ending on a weekend, February in leap years, a 31-day month;
- a holiday on a weekend (it doesn't reduce worked days), a holiday that is also PTO (it counts once);
- a PTO range across a weekend or a month boundary;
- a worker who joins or leaves mid-month, before or after the month;
- time zones: "current month" from the system clock near midnight on the last day of the month;
- Easter-based dates for several years, and the `(dd/mon)` label in the report's language;
- sorting by name with accents (`Á` vs `A`);
- YAML that names a worker who isn't in `config.yml`.

When a finding is about one of these, reproduce it with a table-driven test in the worktree.

### Decisions

Flag:

- a change that makes a choice someone could undo without knowing why, with no ADR;
- a new ADR that records no choice;
- a change to an accepted ADR other than its status;
- code that contradicts an accepted ADR, or cites a superseded one. Examples in this repo: the monthly report calling the AI, the CLI needing a browser at runtime, a holiday library replacing the national rules.

### Capabilities

Flag:

- code that lands where an entry's Is not line says it doesn't belong;
- a change that adds a capability, moves code between capabilities or changes what one owns without updating its entry;
- a new domain word in code or CLI output that no Language line uses.

### Modern Go

For every changed `.go` file, run the `use-modern-go` skill's `list` with `--file-path` and read its full output. New or changed code that uses an older pattern a returned guideline covers is a Suggestion. Before writing it up, run `explain` for that guideline and confirm the modern form compiles at the `go.mod` version and keeps the behavior. Don't flag untouched lines.

### Tests

- Behavior changes need tests. Bug fixes need a regression test.
- Check that a new test fails without the change: in the worktree, `git stash` or check out the base version of the non-test files, run the new test, and restore. A test that passes before and after proves nothing.
- The September 2026 regression (21, 21, 21, 19 days; 168, 168, 168, 152 hours) must still pass.

## Running the CLI

Build into the state folder, not the repo:

```sh
go build -o "$STATE/<pr|branch>-<N>/report" ./cmd/report
```

Then, from the worktree:

1. `report 2026-09 --dry-run` and compare the tables with the reference numbers above.
2. Run every month the change affects with `--dry-run`, including the edge cases from Correctness that apply.
3. Write a PDF to the state folder with `-y` (and `--out` if it exists), never into the repo.
4. Read it: `pdftotext -layout <pdf> -` for the text, and `pdftoppm -png -r 80 <pdf> <state>/page` to look at the page. Compare with the reference PDF, which the user keeps outside the repo (ask for its path), when the change touches the layout: one A4 page, bold title, month, two bordered tables, numbers aligned right.
5. `pdffonts <pdf>`: Arial or the Liberation Sans fallback, embedded.
6. For a change to the preview, run it with a pseudo terminal (`script -qc '<cmd>' /dev/null`) and answer the prompt with each of `Y`, `n` and `e` (with `EDITOR=true`).
7. For a change to `holidays fetch`, run it against the fake fetcher. Only with the user's yes, run it once for real (rule 8).

### Prove each visual finding with a picture

Could a reader who never saw the steps tell from one image that something is wrong? Then the finding gets a PNG in `<state>/<pr|branch>-<N>/shots/`, with a red box and a few words on the spot:

```sh
pdftoppm -png -r 100 -f 1 -singlefile <pdf> "$SHOTS/page"
convert "$SHOTS/page.png" -fill none -stroke red -strokewidth 3 -draw "rectangle <x0>,<y0> <x1>,<y1>" \
  -stroke none -fill red -pointsize 18 -annotate +<x0>+<y0-6> "<few words>" "$SHOTS/<what-it-shows>.png"
```

Take the box coordinates from `pdftotext -bbox <pdf> -` (points; at `-r 100`, pixels are points times 100/72). Crop to the area that matters when the page is mostly noise.

A finding that only shows across steps (a prompt that asks again, an `e` that doesn't reload, a preview that differs from the PDF) gets a terminal transcript instead: run it under `script -q <shots>/<what-it-shows>.txt -c '<cmd>'`, or put the preview and the `pdftotext` output side by side in one file.

A shot that doesn't show the bug isn't proof: delete it. After three misses, cite no picture and say so on the proof line.

Anything started in the background goes into `<state>/<pr|branch>-<N>/pids`, one line per process: `<pgid> <command>`.

## Cleaning up

Runs as the last step, and also when the review aborts or the user interrupts it: tear down first, then explain what went wrong.

| Started | Teardown |
|---|---|
| Worktree | `git worktree remove --force <state>/<pr\|branch>-<N>/worktree`, then `git worktree prune` |
| Background processes | for each line in `pids`: `kill -TERM -- -<pgid>`, `kill -KILL` if still alive, then delete the file |
| Binary, PDFs, scratch PNGs | delete them from `<state>/<pr\|branch>-<N>/`, except `shots/` |
| Stashes made to test against the base | `git stash list` in the worktree is empty, or the worktree is gone |

Keep the notes file, its `shots/` and `<state>/profile.md`. Then check that `git worktree list` shows only the user's worktrees and `git status` in the user's repo is unchanged. A `pids` file found at the start of a review is a previous run that didn't finish: tear it down first. If a step fails, the validation run names what was left and the command that removes it.

## Severity

Open each comment with its severity as a plain sentence:

| Tier | Lead-in |
|---|---|
| Blocker | "This puts wrong hours in the report." / "This loses data." / "This leaks the API key." |
| Should-fix | "This is a real bug." |
| Suggestion | "Worth considering." |
| Nitpick | "Small thing." |

## Output template

Write the notes to `<state>/<pr|branch>-<N>/review-notes.md`, where `<state>` is `${XDG_STATE_HOME:-$HOME/.local/state}/review-that-runs/<host>/<path>`, the host and path of the `origin` URL without `.git`. With no remote, use `local/reporter`. Nothing the review writes goes inside the repo. Tell the user the notes path at the end.

```markdown
# <PR|Branch> #<N> review notes (<GitHub|local>)

## Overview

<Business-level description, 2 to 5 sentences. Name any REVIEW SCRATCH edits.>

*Verdict: <does what was asked / misses X / also does unrelated Y>*

## Validation run

<The project profile. Then one line per pass that ran (gates, CLI runs, PDF check),
one line for what couldn't be checked and why, and one line naming what was torn
down, or what was left and the command that removes it.>

## Comments

<!-- anchor path="path/to/file.go" start_line=N line=M side=RIGHT -->

<Lead-in. One short paragraph: what breaks and what it costs. At most one evidence
block: a suggestion, a diff, or input -> expected vs got.>

*Verified: <how you confirmed it>*
*Screenshot: shots/<what-it-shows>.png*
*Transcript: shots/<what-it-shows>.txt*

---

<!-- anchor path="path/to/other.go" line=N side=RIGHT -->

<next comment>

*Inferred: <what you read, and why you couldn't test it>*
```

Cite a screenshot or transcript only when the finding has one, with its path relative to the notes file. The person posting attaches those files by hand.

Line numbers are head-branch numbers on lines the diff shows. Use GitHub's ` ```suggestion ` syntax only when the fix is exactly the anchored lines rewritten. When posted, the review goes out as a plain comment, with no approval or change request.

When the notes are posted, the review body ends with this line, verbatim:

> *First pass by [review-that-runs](https://github.com/Codeminer42/skills/tree/main/review-that-runs) (Go port). Approving is a human's call.*

## Improving this port

When the review produces a false positive, misses something it should cover, or can't run a gate, record it. A lesson about this repo goes into this file or `CLAUDE.md`. A lesson that applies to any project goes upstream to Codeminer42/skills as an issue or PR, with no client data in it.
