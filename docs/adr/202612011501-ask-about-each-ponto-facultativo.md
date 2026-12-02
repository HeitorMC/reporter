# Ask about each ponto facultativo

## Status

Accepted

## Context

Pontos facultativos (Carnaval, Quarta-feira de Cinzas, Corpus Christi, 24/dec, 31/dec) are not holidays. Whether the team takes one off depends on the year and on what the company and the client agree on, so the answer for one date says nothing about the next.

The ADR on national holidays (202611292321-compute-national-holidays-in-code) planned one config setting that would decide for all of them at once. That can't express "Carnaval off, Corpus Christi worked".

## Decision

Decide per date. `time_off.yml` gets a `pontos_facultativos:` map from date to `off` or `worked`.

When the report's month has a ponto facultativo on a weekday with no entry in the map, the CLI asks whether the team took it off, and saves the answer to `time_off.yml`. With `-y`, or when nothing can answer the prompt, it stops and lists the dates to add instead of guessing.

The answer applies to every worker. A worker who worked a ponto facultativo the rest took off, or the other way around, is handled as time off.

This replaces the config setting in 202611292321-compute-national-holidays-in-code. The rest of that decision stands.

## Consequences

- No ponto facultativo is counted or skipped without someone deciding it.
- The first report of a month with one asks a question. Later runs read the saved answer.
- Scripts that run the report without a terminal must put the answers in `time_off.yml` first.
- Local pontos facultativos from the holiday fetch follow the same rule.
