# Research

This is the research the project started from, kept as it was. For how the CLI works now, read the README; for decisions made since, read `docs/adr/`.

## Goal

Every month I send my boss a report of the hours each person on the Globex team worked. Today I build it by hand in Google Docs. This tool should build it for any month and export it as a PDF.

## The current report

The reference is last month's PDF, kept outside the repo: one A4 page exported from Google Docs, in Arial.

It has a title (`Acme Software - Globex LLC`), the month (`September 2026`) and two tables:

- Hours Worked Report: name, worked days, worked hours.
- Hours Off Report: name, description (one line per day off, like `Dia da Independência (07/sep)`), days, hours.

September 2026 numbers:

| Name | Worked days | Worked hours | Days off |
|---|---|---|---|
| Ana Souza | 21 | 168 | Dia da Independência (07/sep) |
| Bruno Lima | 21 | 168 | Dia da Independência (07/sep) |
| Carla Mendes | 21 | 168 | Dia da Independência (07/sep) |
| Diego Rocha | 19 | 152 | PTO (04/sep), Dia da Independência (07/sep), Nossa Senhora da Graça (08/sep) |

The rule behind them: September 2026 has 22 weekdays. Worked days are weekdays minus holidays on weekdays minus PTO, and hours are days × 8.

Nossa Senhora da Graça is a city holiday that only applies to Diego, so holidays depend on where each person lives.

## Requirements

- The month and year come from the system clock by default, with a flag to pick another month.
- Worked days, hours and the hours off rows are calculated, not typed.
- Adding or removing a worker is one line in a config file.
- Workers are listed in alphabetical order.
- Each worker has a location (state and city) that decides which holidays apply.
- The report can be previewed before the PDF is written.
- The output is a PDF that looks like the current one.

## Approaches considered

| Approach | Verdict |
|---|---|
| Single-file web app (HTML/JS, print to PDF) | Nice UI, but data lives in the browser and print margins vary |
| Rails app (models for people, holidays, time off; Prawn or headless Chrome for the PDF) | Gives a UI and history, but it's a lot to set up for one report a month |
| Ruby or Node script | Would work. Ruby has a good `holidays` gem; Node could reuse the Chromium that Playwright already installed |
| Go CLI | Chosen |

Go wins because it builds to one binary with no runtime to install, can embed fonts and templates with `go:embed`, and has everything needed for date math and table tests in the standard library. Go 1.27 is already installed through mise.

The one gap is holidays: no Go library covers Brazilian state and city holidays well. That's handled below.

## Holidays

Holidays come from three sources:

| Kind | Source |
|---|---|
| National | Computed in code: 9 fixed dates (01/jan, 21/apr, 01/may, 07/sep, 12/oct, 02/nov, 15/nov, 20/nov, 25/dec) plus Sexta-feira Santa, which falls two days before Easter. Easter uses the standard algorithm |
| State and city | Fetched once a year by an AI agent with web search, saved to `holidays/<year>.yml` and reviewed by hand |
| PTO, sick days | Typed into `time_off.yml` each month. Nothing can work these out |

Pontos facultativos (Carnaval, Quarta-feira de Cinzas, Corpus Christi, 24/dec, 31/dec) are labeled as their own kind. Whether the team takes one off depends on the year, so it's decided per date in `time_off.yml`. When a month has one with no answer, the CLI asks and saves the answer (see 202612011501-ask-about-each-ponto-facultativo).

### AI fetch

`report holidays fetch 2026` runs one agent per unique (state, city) pair and writes `holidays/2026.yml`, with a source URL on every entry. The monthly report never calls the AI. It reads the YAML file, so it works offline and gives the same PDF every time it runs for a given month.

The model can get a date wrong, so the code checks its output: every date falls in the requested year, no name is empty, no entry repeats, and any national holiday it returns matches the computed date. A person reviews the file once a year before the report uses it.

### Ollama instead of Anthropic

There is no Anthropic key, but there is an Ollama key. Ollama Cloud has the three endpoints this needs, all using `Authorization: Bearer $OLLAMA_API_KEY`:

- `POST https://ollama.com/api/chat` for the model, with tool calling and `format` for JSON output that follows a schema.
- `POST https://ollama.com/api/web_search` returns `[{title, url, content}]`.
- `POST https://ollama.com/api/web_fetch` returns `{title, content, links}`.

Ollama runs web search as an endpoint we call, so our code runs the tool loop:

```
1. send the prompt + tools [web_search, web_fetch, submit_holidays] to /api/chat
2. model calls web_search  -> we call /api/web_search, return the result as a tool message
3. model calls web_fetch   -> same
4. model calls submit_holidays -> parse, validate, done
```

The loop is capped at about 8 rounds and 5 searches. The client is plain `net/http`; the official `ollama/ollama/api` package pulls in the whole Ollama module for three calls.

The default model is `gpt-oss:120b`, which Ollama's docs suggest for search with tools, and `--model` changes it. `GET https://ollama.com/api/tags` lists the cloud models the account can use.

### Ideas from bethoven

[geeksilva97/bethoven](https://github.com/geeksilva97/bethoven) is a Go app with an AI player built on the Anthropic SDK. These parts carry over:

- A `Predictor` interface with a fake in tests. Here it's a `HolidayFetcher` interface, so tests never hit the network.
- A strict `submit_prediction` tool whose input is read as typed JSON. Here it's `submit_holidays` with `{date, name, scope, kind, source_url}`.
- `sanitizeText` strips control characters and ANSI escapes from model output before it's logged or shown.
- The `ai-seed` command runs once and writes to the store, like `holidays fetch`.
- A JSONL usage log for tokens and latency (optional here).

## Config

These files hold real names, cities and days off, so they are gitignored. The repo has `config.example.yml`, `time_off.example.yml` and `holidays.example.yml` with made-up data (see 202612011500-keep-worker-data-out-of-git).

`config.yml` holds the title, the PDF file name, hours per day, the time zone and the workers (name, state, city, optional `start` and `end`). `time_off.yml` lists days off per worker, as one `date` or a `from`/`to` range, and the `off` or `worked` answer for each ponto facultativo. The example files show both.

Someone who joins or leaves mid-month only counts the days they were on the team, and old reports still list them. Weekends inside a PTO range are skipped.

## CLI

| Command | Behavior |
|---|---|
| `report` | Current month. Shows a preview, then asks before writing the PDF |
| `report 2026-09` | A specific month |
| `report --open` | Writes the PDF and opens it with `xdg-open` |
| `report --dry-run` | Preview only, writes nothing |
| `report -y` | Skips the prompt |
| `report holidays fetch 2026` | Fetches state and city holidays for the year |

The preview draws both tables in the terminal with `lipgloss` and asks `Generate 2026-10_Globex.pdf? [Y/n/e]`. `e` opens `time_off.yml` in `$EDITOR`, then recalculates and shows the preview again.

The output file name matches the current one: `YYYY-MM_Globex.pdf`.

## PDF

The PDF is drawn with `go-pdf/fpdf` (the maintained fork of gofpdf): A4, bordered tables, bold title, numbers aligned right. Arial is installed at `/usr/share/fonts/truetype/msttcorefonts/Arial.ttf`, so the PDF can use the same font as the Google Docs version. If Arial is missing, it falls back to an embedded Liberation Sans, which has the same character widths as Arial and can be shipped freely.

## Layout

```
reporter/
├── cmd/report/main.go
├── internal/
│   ├── calendar/    national holidays, Easter, weekday counting
│   ├── holidays/    AI fetcher (Ollama) and YAML store
│   ├── report/      worked days and hours, hours off rows
│   ├── preview/     terminal tables
│   └── pdf/         fpdf layout
├── config.yml           gitignored; config.example.yml is committed
├── time_off.yml         gitignored; time_off.example.yml is committed
└── holidays/2026.yml    gitignored; holidays.example.yml is committed
```

Dependencies: `go-pdf/fpdf`, `gopkg.in/yaml.v3`, `charmbracelet/lipgloss`.

A test for September 2026 checks the full report (21/21/21/19 days, 168/168/168/152 hours, and the hours off rows).

## Open questions

1. `OLLAMA_API_KEY` exported in the shell, to test the fetch against real cities.
