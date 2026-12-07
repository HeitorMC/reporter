# reporter

`report` builds the monthly hours worked report for the Globex client: how many days and hours each worker worked, and which days they had off and why. It shows the report in the terminal, then writes it as a one-page A4 PDF laid out like the hand-made Google Docs version.

```
$ report 2026-09
Acme Software - Globex LLC
September 2026

Hours Worked Report
┌──────────────┬─────────────┬──────────────┐
│ Name         │ Worked days │ Worked Hours │
├──────────────┼─────────────┼──────────────┤
│ Ana Souza    │          21 │          168 │
...
Generate 2026-09_Globex.pdf? [Y/n/e]
```

## Install

Needs Go 1.27.

```sh
make build                     # builds ./report
cp report ~/.local/bin/        # or anywhere on your PATH
```

The PDF uses Arial when it's installed (`ttf-mscorefonts-installer` on Debian and Ubuntu) and the built-in Liberation Sans otherwise, which has the same character widths.

## Set up

Three files hold the real data. They name real people, so git ignores them; copy the examples and fill them in:

```sh
cp config.example.yml config.yml        # title, PDF name, workers with state and city
cp time_off.example.yml time_off.yml    # PTO and the answers for pontos facultativos
```

`holidays/<year>.yml` is the third file. `report holidays fetch` writes it (see below); `holidays.example.yml` shows its shape if you'd rather write it by hand.

## Every month

```sh
report                 # the current month
report 2026-09         # or a given month
```

1. Add the month's PTO to `time_off.yml`.
2. Run `report`. If the month has a ponto facultativo (Carnaval, Corpus Christi, 24/dec...) without an answer, it asks whether the team took it off and saves the answer.
3. Check the preview. Answer `Y` to write the PDF, `n` to quit, or `e` to edit `time_off.yml` and see the preview again.

| Flag | |
|---|---|
| `--dry-run` | preview only, write nothing |
| `-y` | write the PDF without asking (also needed when stdin isn't a terminal) |
| `--open` | open the PDF with `xdg-open` after writing it |
| `--out DIR` | where to write the PDF (default `.`) |
| `--config`, `--time-off`, `--holidays-dir` | other file locations |

### How days are counted

A worker's worked days are the weekdays of the month while they're on the team (between their optional `start` and `end`), minus:

- national holidays, computed in code;
- the state and city holidays of where they live, from `holidays/<year>.yml`;
- pontos facultativos the team answered `off`;
- their own time off.

A day with two reasons counts once. Hours are days × `hours_per_day`.

In the Hours Off table, each holiday is one line, like `Natal (25/dec)`, and each time off entry is one line for its whole period, like `Vacation (01/dec to 18/dec)`. A holiday inside someone's time off isn't listed: the period covers it. Long descriptions wrap inside their cell. If a report ever gets too long for one A4 page, writing the PDF fails with an error instead of cutting rows.

## Once a year: state and city holidays

```sh
echo 'OLLAMA_API_KEY=...' > .env      # gitignored; never commit it. A trailing "# comment" is fine
report holidays fetch 2027
```

For each state and city in `config.yml`, an AI model (Ollama Cloud, `glm-5.4` by default) searches official sites, reads the laws, and lists the holidays set by state or city law. Each entry is checked (date in the year, a source URL, not a national holiday, not a decree day) and saved with its source. Dropped entries are printed with the reason. When every entry for a place is dropped, the place isn't saved, so the next fetch tries it again.

Read `holidays/<year>.yml` before using it, and check each date against its `source`. Run the fetch again when a worker in a new city joins: places already in the file are skipped unless `--force`.

| Flag | |
|---|---|
| `--model NAME` | another Ollama model |
| `--force` | fetch every place again |
| `--trace DIR` | write a JSON trace per place (searches, pages read, raw and normalized answer, what was kept and dropped) |

The monthly report never calls the AI; it only reads the file.

## How it's built

```
cmd/report            wiring: stdin, stdout, clock, editor, fonts, Ollama
internal/
  cli                 arguments, the preview loop, prompts, holidays fetch
  config              config.yml and time_off.yml, validated in one place
  calendar            national holidays, Easter, dates
  holidays            holidays/<year>.yml, the AI fetch, Normalize, checks, traces
  ollama              HTTP client for /api/chat, /api/web_search, /api/web_fetch
  report              worked days and hours off for a month
  preview             the terminal tables
  pdf                 the A4 PDF (fpdf)
  yamlfile, envfile   strict YAML reading and comment-keeping edits; .env
```

```
config.yml ─┐
time_off.yml ┼─▶ config ─▶ report.Build ─▶ preview (terminal)
holidays/ ───┘     ▲            ▲            └─▶ pdf (YYYY-MM_<file_name>.pdf)
                   │        calendar
holidays fetch ─▶ ollama ─▶ Normalize ─▶ Accept ─▶ holidays/<year>.yml
```

## Development

```sh
make check    # gofmt, vet, go fix -diff, tests with -race, ADR and capability map checks
make e2e      # builds the binary and runs it end to end (a fake Ollama server, no key)
```

- `CLAUDE.md`: the rules for writing code and docs here.
- `docs/adr/`: why things are the way they are.
- `docs/capability-map.md`: what each part owns and what it isn't.
- `docs/RESEARCH.md`: the research the project started from.
