# Fetch local holidays once a year into a reviewed file

## Status

Accepted

## Context

Holidays depend on where each worker lives. In September 2026, Diego Rocha had Nossa Senhora da Graça (08/sep) off, a city holiday the others didn't have. No library or API we found covers Brazilian city holidays, and state coverage is partial. Typing them by hand every year works, but it's easy to miss one.

An AI agent with web search can find them on city hall sites and in municipal laws, but it can also return a wrong date with confidence.

## Decision

`report holidays fetch <year>` runs an AI agent once per unique (state, city) pair among the workers. It writes `holidays/<year>.yml` with a source URL for every entry. A person reviews the file and commits it.

The monthly report never calls the AI. It reads the committed file, so it runs offline and gives the same PDF every time it runs for a given month.

The code validates the agent's output before writing it: every date falls in the requested year, no name is empty, nothing repeats, and any national holiday matches the computed date.

We rejected calling the AI during each monthly run. It would make reports depend on an API key and the network, and two runs for the same month could disagree.

## Consequences

- Local holidays need one fetch and one review per year, plus a new fetch when a worker in a new city joins.
- A wrong date the reviewer misses ends up in the report. The source URLs make the review quick.
- The fetcher sits behind an interface, so tests use a fake and never reach the network.
