# Capability Map

> One entry per capability of `report`, the CLI that builds the monthly hours worked report for the Globex client. Each entry has the same fields: what it is, the words it uses, what it owns, its contracts, who acts on it, what it is _not_, where its code lives, the decisions that bind it, and its state. Read it before opening the code. There is no glossary yet: the words come from the September 2026 report and `docs/RESEARCH.md`. Decisions are cited by file name from `docs/adr/README.md`. Paths are relative to the repository root.

# Team

Who is on the client team, where they live, and the days each of them took off.

## workers

**One line:** the people billed to the client, each with a location and the dates they joined or left the team.
**Language:** worker, name, state, city, start date, end date (the last day; a worker who left the team), leave, delete (only for a worker added by mistake).
**Owns:** the worker list in `config.yml`. Names are unique. Every worker has a state and a city. A worker counts only between their start and end dates. Someone who leaves gets an end date (`leave`), so months they worked keep them; deleting a worker is only for one added by mistake, since every month computed afterwards loses them. Order in the file doesn't matter: reports sort by name.
**Contracts:** `config.yml` (`workers:` list), read by `monthly-report` and `local-holidays`; `report init`, `report worker add|leave|list`, `report intake "<text>"` (names with "from <city> <UF>"); the Team tab of the full-screen interface (`report` alone in a terminal), which also starts a client in an empty folder. Every write goes through `internal/store`, which shows the change and asks first; the MCP tools `get_team`, `add_workers` and `leave_team` (`report mcp`; writes only with `confirm: true`).
**Who acts:** the report author, with the commands or by editing the file. No permissions.
**Is not:** the days a worker took off (`time-off`), or the holidays a location has (`local-holidays`).
**Lives in:** `config.yml` (gitignored), `config.example.yml`, `internal/config/` (loading), `internal/store/` (writing), `internal/intake/` (reading typed text), `internal/tui/` (Team tab, start questions), `internal/cli/` (`init`, `worker`, `intake`), `internal/mcpserver/` (MCP tool).
**Decisions:** 202611292320-build-the-report-as-a-go-cli (YAML config) · 202612011500-keep-worker-data-out-of-git (real data stays local) · 202612111628-write-data-files-through-one-store-proposing-before-applying (one writer, propose then apply) · 202612111709-read-typed-text-with-a-grammar-first-a-model-only-as-fallback (typed text) · 202612111916-open-a-tui-when-report-runs-alone-in-a-terminal (full-screen interface) · 202612290934-serve-the-client-folder-to-agents-over-mcp-writes-proposed-then-confirmed (agents over MCP).
**State:** built: loaded and validated in `internal/config/`, written by `internal/store/`. A config with no workers loads; building a report needs one.

## time-off

**One line:** days a worker didn't work that no calendar can predict, like PTO.
**Language:** PTO, day off, label, date range, ponto facultativo off or worked.
**Owns:** `time_off.yml`. Each entry names a worker from `workers`, a label and one date or a range. Weekends inside a range don't count. It also holds the team's off or worked answer for each ponto facultativo.
**Contracts:** `time_off.yml`; `report off add|list|remove` (entries numbered in file order); `report intake "<text>"` ("alex off dec 4 and 7", "todos de férias de 23/12 a 03/01"); the Time off tab of the full-screen interface, with typed dates read as they're typed and a calendar that marks holidays, pontos facultativos and days already off; the `e` key in the preview opens it in `$EDITOR`; the CLI asks for a missing ponto facultativo answer and writes it here. Every write goes through `internal/store`; the MCP tools `list_time_off`, `add_time_off`, `remove_time_off`, `answer_ponto` and `intake` (`report mcp`; writes only with `confirm: true`).
**Who acts:** the report author, every month.
**Is not:** holidays, national or local (`national-holidays`, `local-holidays`). It doesn't compute worked days (`monthly-report`).
**Lives in:** `time_off.yml` (gitignored), `time_off.example.yml`, `internal/config/` (loading), `internal/store/` (writing), `internal/intake/` (reading typed text), `internal/tui/` (Time off tab, date field, calendar), `internal/cli/` (`off`, `intake`, ponto prompt), `internal/mcpserver/` (MCP tool).
**Decisions:** 202612011500-keep-worker-data-out-of-git (real data stays local) · 202612011501-ask-about-each-ponto-facultativo (per-date answers) · 202612111628-write-data-files-through-one-store-proposing-before-applying (one writer, propose then apply) · 202612111709-read-typed-text-with-a-grammar-first-a-model-only-as-fallback (typed text) · 202612111916-open-a-tui-when-report-runs-alone-in-a-terminal (full-screen interface) · 202612290934-serve-the-client-folder-to-agents-over-mcp-writes-proposed-then-confirmed (agents over MCP).
**State:** built: loading, validation, and the prompt that saves ponto facultativo answers. Typed text knows the labels PTO, Vacation and Sick leave; `--label` takes any other.

# Calendar

Which weekdays are holidays, and for whom.

## national-holidays

**One line:** the Brazilian national holidays every worker has off.
**Language:** holiday (feriado), ponto facultativo, Easter-based date.
**Owns:** the holiday rules: 9 fixed dates plus Sexta-feira Santa, and Carnaval, Quarta-feira de Cinzas, Corpus Christi, 24/dec and 31/dec as pontos facultativos. It doesn't decide whether a ponto facultativo is a day off: `time-off` holds that answer.
**Contracts:** a Go function that returns the holidays of a year; used by `monthly-report` and to validate `local-holidays` output.
**Who acts:** nobody at runtime. A law change means a code change.
**Is not:** state or city holidays (`local-holidays`).
**Lives in:** `internal/calendar/`.
**Decisions:** 202611292321-compute-national-holidays-in-code (rules in code, no library) · 202612011501-ask-about-each-ponto-facultativo (no global setting).
**State:** built. Lists pontos facultativos without deciding them; `time-off` holds the answers.

## local-holidays

**One line:** state and city holidays for the places workers live, fetched once a year and reviewed.
**Language:** state holiday, city holiday (both set by law), source URL, fetch, review.
**Owns:** `holidays/<year>.yml`. Every entry has a date, name, scope, kind and source URL. Dates fall in the file's year and nothing repeats. Only holidays set by law are fetched: decree pontos facultativos and entries on national holidays are dropped with a note; a city holiday on a national ponto facultativo date (Curitiba's Corpus Christi) is kept.
**Contracts:** `report holidays fetch [YYYY] [--force] [--model] [--trace DIR]` (a JSON trace per place: research, raw answer, normalized entries, kept, dropped with reason codes; `traces/` is gitignored); Ollama Cloud `/api/chat`, `/api/web_search`, `/api/web_fetch` with `OLLAMA_API_KEY` from the environment or a gitignored `.env`; `REPORT_OLLAMA_URL` overrides the base URL; the MCP tools `list_holidays`, `remove_holiday` and `fetch_holidays`, which spends the key and always asks first (`report mcp`; writes only with `confirm: true`).
**Who acts:** the report author, once a year and when a worker in a new city joins. The author reviews the file before the report uses it.
**Is not:** called during a monthly report (`monthly-report` reads the reviewed file). Not national holidays (`national-holidays`). Not decree days off; one the team takes goes in `time-off`.
**Lives in:** `internal/store/` (removing one holiday by hand), `internal/tui/` (Holidays tab: fetch after asking, open a source, remove), `internal/holidays/` (file; `Updater`, the fetch loop the command and the interface share; research and answer steps; `Normalize`, which maps the model's own field names, dates and labels to ours; checks with reason codes), `internal/ollama/` (HTTP client), `internal/cli/fetch.go`, `holidays/` (gitignored), `holidays.example.yml`, `internal/mcpserver/` (MCP tool).
**Decisions:** 202611292322-fetch-local-holidays-once-a-year-into-a-reviewed-file (offline reports) · 202611292323-use-ollama-cloud-for-the-holiday-fetch (provider) · 202612061439-research-with-tools-then-answer-in-forced-json (two steps) · 202612061440-use-glm-5-4-as-the-default-holiday-model (default model) · 202612061441-fetch-only-holidays-set-by-law (no decree days) · 202612011500-keep-worker-data-out-of-git (the file isn't committed) · 202612111628-write-data-files-through-one-store-proposing-before-applying (the store removes entries; the fetch still writes the whole file) · 202612290934-serve-the-client-folder-to-agents-over-mcp-writes-proposed-then-confirmed (agents over MCP).
**State:** built. The fetch saves after each place; entries that fail the checks are dropped with a note, and a place whose entries were all dropped isn't saved, so the next fetch retries it. Live runs with `gpt-oss:120b` led to the two-step design. A live run with `glm-5.4` on 2026-12-06 returned Curitiba's two city holidays by law (04/jun, 08/sep) in 59 seconds.

# Reporting

The monthly report: the numbers, the preview and the PDF.

## monthly-report

**One line:** for one month, each worker's worked days and hours, and the list of their hours off.
**Language:** month, Hours Worked Report, worked days, worked hours, Hours Off Report, description, days, hours.
**Owns:** the calculation. Worked days are weekdays minus holidays on weekdays minus time off, within the worker's start and end dates. Hours are days times `hours_per_day` (8). Rows are sorted by name. Hours-off lines: one per holiday, `<name> (<dd>/<mon>)`, and one per time off entry clipped to the month, `<label> (<dd>/<mon> - <dd>/<mon>)`; a holiday inside time off isn't listed, and every weekday off counts once.
**Contracts:** `report [YYYY-MM]`; with no month, the current month from the system clock.
**Who acts:** the report author.
**Is not:** how the result is shown (`report-preview`, `report-pdf`). It doesn't decide which days are holidays (`national-holidays`, `local-holidays`).
**Lives in:** `internal/report/`, `internal/month/` (loads a month's time off and holidays for the command line and the interface), `internal/cli/`, `cmd/report/`.
**Decisions:** 202611292320-build-the-report-as-a-go-cli (CLI, current month by default) · 202612071255-list-time-off-as-one-line-per-period (periods cover holidays) · 202612081635-skip-ponto-questions-when-everyone-is-off (no question when everyone is off).
**State:** built. A test reproduces September 2026 (21, 21, 21 and 19 days). Refuses to build while a ponto facultativo in the month has no answer, unless everyone on the team that day already has time off.

## report-preview

**One line:** the report drawn in the terminal, with a prompt to write the PDF, quit, or edit time off.
**Language:** preview, dry run, confirm.
**Owns:** the terminal tables and the `[Y/n/e]` prompt. Nothing is written before the author confirms.
**Contracts:** `report YYYY-MM`, `report --dry-run`, `report -y`; the Month tab of the full-screen interface (`report` alone in a terminal), which asks about each ponto facultativo with y or n, shows the same preview, and moves between months with `[`, `]` or `m`; the MCP tool `preview_month` (`report mcp`), with the rows as data and the text preview.
**Who acts:** the report author.
**Is not:** the PDF (`report-pdf`), or the numbers (`monthly-report`).
**Lives in:** `internal/preview/` (drawn with Lip Gloss v2), `internal/cli/`, `internal/tui/` (Month tab), `internal/mcpserver/` (MCP tool).
**Decisions:** 202612111916-open-a-tui-when-report-runs-alone-in-a-terminal (full-screen interface) · 202612290934-serve-the-client-folder-to-agents-over-mcp-writes-proposed-then-confirmed (agents over MCP).
**State:** built. Without a terminal it needs `-y` or `--dry-run`; it asks about pontos facultativos only when it may write files.

## report-pdf

**One line:** the one-page A4 PDF sent to the boss, matching the Google Docs layout.
**Language:** PDF, `YYYY-MM_Globex.pdf`.
**Owns:** the layout: bold title, month, two bordered tables with numbers aligned right, in Arial or the embedded Liberation Sans fallback.
**Contracts:** writes `YYYY-MM_Globex.pdf`; `--open` opens it with `xdg-open`; in the Month tab, `w` writes it and `o` writes and opens it; the MCP tool `write_pdf`, which writes only inside the client folder and only with `confirm: true`.
**Who acts:** the report author.
**Is not:** sending the PDF anywhere. The author emails it.
**Lives in:** `internal/pdf/` (Liberation Sans and its license in `internal/pdf/fonts/`), `cmd/report/`, `internal/mcpserver/` (MCP tool).
**Decisions:** 202611292324-draw-the-pdf-with-go-pdf-fpdf (fpdf, font fallback) · 202612290934-serve-the-client-folder-to-agents-over-mcp-writes-proposed-then-confirmed (agents over MCP).
**State:** built. Text positions match the hand-made September PDF to within 0.01pt; falls back to the embedded Liberation Sans when Arial isn't installed.

# Declared, not built

Nothing is built yet. Every capability above is planned.

# Where the words still disagree

- **Hours off** (the report's heading), **time off** (`time_off.yml`) and **PTO** (one label) overlap. The PDF keeps "Hours Off Report". Whether the file should be named after the report's words is open.
- **Worker** is the code's word. The report only says **Name**. Open whether the team or the boss uses another word.

# Seams worth knowing

- **What counts as a day off** is split: holidays come from `national-holidays` and `local-holidays`, other days from `time-off`, and `monthly-report` merges them. A day that is both a holiday and PTO must count once.
- **National dates** live in `national-holidays`, and `local-holidays` validates against them. A change to one needs a look at the other.

---

> **How to keep this page true.** A pull request that moves a boundary (a new capability, code moving between capabilities, a change to what one owns) updates the entry in the same diff; the **Is not** line is the one to check. A new word goes into the glossary first, then into a **Language** line. A superseded decision comes off **Decisions**.
