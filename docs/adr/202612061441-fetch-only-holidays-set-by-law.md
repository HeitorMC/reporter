# Fetch only holidays set by law

## Status

Accepted

## Context

The first fetch prompt asked for state and city holidays and for the pontos facultativos that state and city governments declare by decree. A live run in December 2026 returned 12 decree days for Santa Catarina alone, mostly bridge days the state gave its own employees: 20/apr, 05/jun, 21–23/dec, 28–30/dec. Under 202612011501-ask-about-each-ponto-facultativo, the report would ask about each of them every year, for every state a worker lives in.

The team does get local holidays set by law. In September 2026 one worker had Nossa Senhora da Graça (08/sep), a city holiday, and another had a state evangelical day on 30/nov. Whether the company also follows decree bridge days isn't settled. The user chose to leave them out for now and revisit if needed.

## Decision

`report holidays fetch` asks only for holidays set by state or city law. Decree pontos facultativos are left out, and the checks drop any that come back, with a note.

A city holiday that falls on a national ponto facultativo date is kept. Corpus Christi is a ponto facultativo nationally but a holiday by law in some cities, like Curitiba. Only entries on national holidays are dropped, since the report already counts those.

The national pontos facultativos are unchanged: the CLI still asks about each one.

## Consequences

- Local holidays by law count as days off with no questions asked.
- A decree day the team does take off has to be added to `time_off.yml` like PTO.
- If the company turns out to follow state decrees, a new ADR can bring them back. The file format and the per-date questions already support `ponto_facultativo` entries.
