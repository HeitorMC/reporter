---
name: commit
description: Commit the current phase or change in this repo. Runs the checks, stages only the files that belong to the change, drafts the message, runs it through the humanizer and commits. Never pushes. Use at the end of each plan phase, or when the user types /commit.
---

# Commit

One commit tells one step of the story. Run these steps in order.

## 1. Check

Run `make check`. Run `make e2e` too when the change touches Go code. Stop on any failure: fix it, or report it to the user. Never commit red, and never use `--no-verify`.

Judge each one by its exit status (`make check; echo $?`), not by reading filtered or summarized output: a filter once hid a failing `go fix -diff`, and a red commit went in.

## 2. Pick the files

Run `git status --short` and decide, file by file, what belongs to this change.

- Stage by path: `git add <path> ...`. Never `git add -A` or `git add .`.
- Never stage `.env` or any `.env.*` file, even when asked to commit everything. If one shows up in `git status`, stop and tell the user.
- Never stage `.plans/`, the gitignored data files (`config.yml`, `time_off.yml`, `holidays/`), PDFs or the `report` binary.
- Leave unrelated untracked or modified files alone, and list them for the user.
- Show `git diff --cached --stat` and read the staged diff once before writing the message.

## 3. Write the message

- Subject: imperative, sentence case, no period, at most 50 characters. Name what the change does for the project ("Load and validate the config files"), not the files it touches.
- Body, wrapped at 72 columns: why the change exists and what it adds, in a few plain sentences. Leave out the plan, the phase number and anything already visible in the diff.
- Run the draft through the `humanizer:humanizer` skill in embedded mode and use its final text.

## 4. Commit

Write the message to a file in the scratchpad and run `git commit -F <file>`. Then show `git log -1 --stat`.

Don't push, amend or rebase unless the user asks.
