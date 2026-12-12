---
name: commit
description: Make one local commit on a feature branch of this repo, without asking for approval. Refuses on main, stages only the change's files, runs make check (and make e2e for Go changes), checks the diff for session-only content, drafts the message in this repo's style, runs it through the humanizer, validates it and commits. Never pushes, amends or opens a PR. Use at the end of each plan phase, or when the user types /commit.
license: MIT
metadata:
  port: adapted from HeitorMC/skills commit (37002e3) for this repo
---

# Commit

Make one commit, in this order, without stopping to ask the user anything. The human review happens once, on the PR. One commit tells one step of the story, usually one plan phase.

Each step is a gate: if it fails, stop and say why. Don't draft the message before steps 1 to 4 pass, and never run `git commit` before step 8.

1. Verify the branch
2. Decide what to stage
3. Run the checks
4. Check the diff for session-only content
5. Draft the message
6. Humanizer pass
7. Validate the message
8. Commit and report

## 1. Verify the branch

Run `git rev-parse --abbrev-ref HEAD`. On `main`, abort:

> Currently on `main`. Switch to a feature branch first.

`main` is protected on GitHub. Don't create or switch branches yourself, and never use `--no-verify`.

## 2. Decide what to stage

Run `git status --short` and decide without asking:

- Something already staged: commit only that, and leave the rest of the working tree alone.
- Nothing staged: stage the change's files by path (`git add <path> ...`). Never `git add -A` or `git add .`.

Never stage these, even when asked to commit everything:

- `.env` or any `.env.*`. If one shows up in `git status`, stop and tell the user.
- `.plans/`, which is local only.
- The gitignored data: `config.yml`, `time_off.yml`, `holidays/`, `traces/`.
- PDFs, the `report` binary, other build output, logs.
- Changes unrelated to this step of the story.

Then check that something is staged (`git diff --cached --quiet` exits non-zero), or abort with "Nothing to commit." From here on, the staged set is the change.

## 3. Run the checks

Run `make check`, and `make e2e` when the change touches Go code. These are the same commands CI runs.

Judge each one by its exit status (`make check; echo "exit=$?"`), never by filtered or summarized output: a filter once hid a failing `go fix -diff`, and a red commit went in.

When a check fails, classify it first:

- Caused by the change: the error points at a staged file or code it calls, and CI would fail the same way. Stop, fix it, restage, and run the checks again.
- Local only: a missing tool, a missing env var, a flaky timeout. Continue, and carry a warning to step 8.
- Pre-existing: the failing file isn't touched and `main` already fails there (`gh run list --branch main --limit 3`). Continue with a warning.

When the evidence is unclear, treat it as caused by the change and stop.

## 4. Check the diff for session-only content

Run these on the staged diff's added lines:

```sh
git diff --cached | grep '^+' | grep -inE '\.plans|per the plan|phase [0-9]|the doc\b|design doc|not yet|TODO\(session\)'
git diff --cached | grep '^+' | grep -P '[\x{2013}\x{2014}\x{2018}\x{2019}\x{201C}\x{201D}\x{2026}]'
```

Each hit in a comment, a doc or CLI output is one of:

- a pointer to `.plans/` or another uncommitted file, which will dangle: spell out what it says instead;
- shorthand only explained in this conversation: replace it with what it means;
- "for later" framing: describe what exists now;
- a dash, smart quote or ellipsis glyph: use a period, comma, colon, parentheses or ASCII.

Fix and restage, or decide the hit is legitimate and note it in step 8. Accented Portuguese in holiday names and CLI text is fine.

## 5. Draft the message

Read first: the staged diff (`--stat` plus paths when it's over 500 lines), and `git log -n 20 --format=%s` for the wording the repo uses.

Subject, in this repo's style (no `type(scope):` prefix):

- imperative, sentence case, no trailing period, at most 50 characters;
- names what the change does for the project ("Load and validate the YAML input files"), not the files it touches.

Body, for anything beyond a one-line change: one short paragraph, 1 to 3 sentences, wrapped at 72 columns, saying what the change does and, when it isn't obvious, why. It may cite an ADR by file name.

- Add something the subject doesn't say.
- Name what acts: "The fetch skips places whose answers were all dropped", not "Places are now skipped".
- No problem story, no investigation history, no "after trying X".
- No tour of types or files, no verification claims ("tests pass"), no future work.
- No plan, phase numbers or `.plans/` references.
- No headings or labels.

Never anywhere in the message: non-ASCII characters, `Co-Authored-By:` trailers, or AI attribution.

## 6. Humanizer pass

Run the draft through the `humanizer:humanizer` skill and take its final rewrite. If the rewrite drops a fact the message needs, put the fact back. Run it before validation, so the validated text is what gets committed.

## 7. Validate the message

Loop back to step 5 on any failure:

- subject has no `type(scope):` prefix, starts with a capital letter, has no trailing period and is at most 50 characters;
- no `Co-Authored-By:` and no `generated with`, `created with claude` or `claude code` (case-insensitive);
- ASCII only: `printf '%s' "$msg" | grep -P '[^\x00-\x7F]'` finds nothing;
- body lines are at most 72 columns.

## 8. Commit and report

Commit with exactly the validated text, using a heredoc:

```bash
git commit -m "$(cat <<'EOF'
<subject>

<body>
EOF
)"
```

If `git commit` fails (a hook, signing), show the error verbatim and stop. Don't retry without the user's go-ahead.

Then report, without asking anything:

````
Committed: <short sha>

```commit-message
<subject>

<body>
```

Files:
- <file>

Left unstaged: <files and why> (only when step 2 left some out)
Warnings: <step 3 failures, step 4 hits kept> (only when there are any)
````

A correction from the user goes in a new commit.

## Rules

- One commit per run.
- No approval prompt. The user reviews the branch's commits on the PR.
- New commits only: never `--amend`, `--fixup` or rebase. The user does that by hand.
- Never push, never open a PR.
- Never commit on `main`.
