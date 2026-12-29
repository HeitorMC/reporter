# reporter

`report` builds the monthly hours worked report for a client: how many days and hours each worker worked, and which days they had off and why. It writes it as a one-page A4 PDF laid out like the hand-made Google Docs version.

There are three ways to use it: the full-screen interface (`report` in a terminal), the commands, or an AI agent over MCP (`report mcp`).

## Install

Needs Go 1.27.

```sh
go install github.com/HeitorMC/reporter/cmd/report@latest
```

Or from a clone: `make build`, then copy `./report` somewhere on your `PATH`.

The PDF uses Arial when it's installed (`ttf-mscorefonts-installer` on Debian and Ubuntu) and the built-in Liberation Sans otherwise, which has the same character widths.

## Start

Make a folder per client and run `report` in it:

```sh
mkdir -p ~/reports/kooick && cd ~/reports/kooick
report
```

In an empty folder it asks for the report's title and the PDF's file name, then opens on four tabs. Every change shows what it writes, as a diff, and waits for `y`.

| Tab | What you do there |
|---|---|
| Team | `a` and type the team: `3 workers. João and Lucas from Natal RN, Marina from Salvador BA`. `l` marks who left the team: they stay in the months they worked and drop out after their last day. `d` deletes a worker added by mistake: they vanish from every month you write from then on, past ones included, while PDFs already written don't change. |
| Time off | `a` and type it: `alex off dec 4 and 7, everyone off from dec 23 to jan 3`. Or `n`: pick the worker and the days, typed (the reading shows as you type) or on the calendar after Tab. `d` removes an entry. |
| Holidays | `f` fetches the state and city holidays of the places the team lives in (asks first; see below). `o` opens a holiday's source, `d` removes a wrong one, `[` `]` change the year. |
| Month | Asks about each ponto facultativo of the month, then shows the report. `w` writes the PDF, `o` writes and opens it, `[` `]` change the month, `m` jumps to one. |

`q` quits. The files it writes are plain YAML in the folder; see [The files](#the-files).

### Typing it

Sentences can be in English or Portuguese. Dates read like `15 to 19 feb`, `15 a 19 de fevereiro`, `23/12 a 03/01`, `dec 4 and 7` or `2027-02-15`; a missing year is the one closest to today. People are matched by full name, first name or the start of one (`alex` finds Alexandre); `everyone` or `todos` means the whole team. Labels are PTO unless the text says vacation (`férias`) or sick (`atestado`).

When part of a sentence can't be read, the screen says which part and why. With `OLLAMA_API_KEY` set, an AI model reads the sentence instead, and the screen says so before you confirm.

## Every month

1. Run `report` and add the month's time off on the Time off tab.
2. On the Month tab, answer the pontos facultativos (Carnaval, Corpus Christi, 24/dec...) the month has, check the report, and press `w`.

### How days are counted

A worker's worked days are the weekdays of the month while they're on the team, minus:

- national holidays, computed in code;
- the state and city holidays of where they live, from `holidays/<year>.yml`;
- pontos facultativos the team took off;
- their own time off.

A day with two reasons counts once. Hours are days × `hours_per_day`.

In the Hours Off table, each holiday is one line, like `Natal (25/dec)`, and each time off entry is one line for its whole period, like `Vacation (01/dec - 18/dec)`. A holiday inside someone's time off isn't listed: the period covers it. If a report gets too long for one A4 page, writing the PDF fails with an error instead of cutting rows.

## Once a year: state and city holidays

National holidays are in the code. State and city holidays come from an AI model (Ollama Cloud, `glm-5.4` by default) that searches official sites, reads the laws and lists the holidays set by state or city law, each with its source. It needs a key:

```sh
echo 'OLLAMA_API_KEY=...' > .env      # in the client folder; never commit it
```

Then fetch on the Holidays tab, or with `report holidays fetch 2027`. Read the result and check each date against its source. Fetch again when a worker in a new city joins: places already fetched are skipped. The monthly report never calls the model; it only reads the file.

## The command line

Everything the interface does also works as commands, for scripts or if you prefer them. Each change shows its diff and asks, unless you pass `-y`.

```sh
report init kooick --title "Acme Software - Kooick" --file-name Kooick
report worker add "João Lima" --state RN --city Natal [--start 2027-03-08] [--end ...]
report worker leave "João Lima" 2027-03-31   # their last day; earlier months keep them
report worker list
report off add "Marina Costa" 2027-03-15 2027-03-19 [--label Vacation]
report off list
report off remove 2
report intake "Marina off 15 to 19 mar"      # a sentence, read like in the interface
report 2026-09                               # a month: preview, then asks before the PDF
report holidays fetch 2027
report mcp --dir ~/reports/kooick              # for an AI agent; see docs/agents.md
```

| Flag for `report YYYY-MM` | |
|---|---|
| `--dry-run` | preview only, write nothing |
| `-y` | write the PDF without asking (needed when stdin isn't a terminal) |
| `--open` | open the PDF after writing it |
| `--out DIR` | where to write the PDF (default `.`) |
| `--config`, `--time-off`, `--holidays-dir` | other file locations |

| Flag for `report holidays fetch` | |
|---|---|
| `--model NAME` | another Ollama model |
| `--force` | fetch every place again |
| `--trace DIR` | a JSON trace per place: searches, pages read, the raw and normalized answer, what was kept and dropped |

`report` alone opens the interface only when it runs in a terminal; with any argument, or without a terminal, it's the command line.

## With an AI agent

`report mcp --dir <client folder>` is a standard MCP server, so any agent that speaks MCP can keep the team, the time off and the holidays, and build the month: Claude Code, Codex, Hermes Agent, Antigravity, Gemini CLI, VS Code, Cursor and others. Every change is shown as a diff and written only after you agree, and the server itself tells the agent to ask before spending your Ollama key or guessing a ponto facultativo. A `monthly_report` prompt walks through a whole month.

[docs/agents.md](docs/agents.md) shows how to register it in each agent.

## The files

A client folder holds plain YAML you can also edit by hand. They name real people, so never commit them; this repo's `.gitignore` keeps them out.

| File | Holds | Example |
|---|---|---|
| `config.yml` | title, PDF name, hours per day, time zone, the workers with state, city and optional start and end | `config.example.yml` |
| `time_off.yml` | time off, and the team's answer for each ponto facultativo | `time_off.example.yml` |
| `holidays/<year>.yml` | the fetched state and city holidays, with sources | `holidays.example.yml` |
| `.env` | `OLLAMA_API_KEY` | |

Edits made by the tool keep your comments in these files.

## How it's built

```
cmd/report            wiring: terminal, clock, fonts, Ollama
internal/
  tui                 the full-screen interface (Bubble Tea v2)
  cli                 commands, the preview loop, prompts
  mcpserver           report mcp: tools, instructions and a prompt for AI agents
  intake              reads typed sentences into workers and time off
  store               the one writer of the data files: propose, show, apply
  config              config.yml and time_off.yml, validated in one place
  month               what one month's report needs from a folder
  calendar            national holidays, Easter, dates
  holidays            holidays/<year>.yml, the AI fetch and its checks
  ollama              HTTP client for /api/chat, /api/web_search, /api/web_fetch
  report              worked days and hours off for a month
  preview, pdf        the terminal tables and the A4 PDF
  yamlfile, envfile   strict YAML reading, comment-keeping edits; .env
```

## Development

```sh
make check    # gofmt, vet, go fix -diff, tests with -race, ADR and capability map checks
make e2e      # builds the binary and runs it end to end, in a pseudo terminal for the interface
```

- `CLAUDE.md`: the rules for writing code and docs here.
- `docs/adr/`: why things are the way they are.
- `docs/capability-map.md`: what each part owns and what it isn't.
- `docs/RESEARCH.md`: the research the project started from.
