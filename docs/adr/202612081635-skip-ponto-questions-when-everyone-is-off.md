# Skip ponto questions when everyone is off

## Status

Accepted

## Context

202612011501-ask-about-each-ponto-facultativo makes the report ask, for each ponto facultativo in the month, whether the team took it off, and it refuses to build until every one has an answer.

The first real round, December 2026, had collective vacation from 23/dec to 03/jan for the whole team. 24/dec and 31/dec are pontos facultativos, and both fell inside everyone's time off. Since 202612071255-list-time-off-as-one-line-per-period, time off covers any holiday or ponto facultativo inside it, so the answer couldn't change a single number. The report still refused to build until both dates were answered.

## Decision

A ponto facultativo doesn't need an answer when every worker on the team that day has time off covering it. The report leaves it out of the questions and builds without it.

When even one worker on the team that day isn't covered, the question is asked as before. Workers who weren't on the team that day don't count either way.

The rest of 202612011501-ask-about-each-ponto-facultativo stands.

## Consequences

- A month where the whole team is on vacation over a ponto facultativo builds with no questions, also with `-y` or without a terminal.
- `time_off.yml` gets no answer saved for those dates. If someone's time off changes later so they're working that day, the question comes back.
