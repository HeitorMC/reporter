# Read typed text with a grammar first, a model only as fallback

## Status

Accepted

## Context

In December 2026 we decided coworkers should set up a client and record time off by typing what they mean ("3 workers. João and Lucas from Natal RN, Marina from Salvador BA", "alex off dec 4 and 7, everyone off from dec 23 to jan 3") and confirming what the tool understood, instead of editing YAML. Something has to turn that text into workers and time off entries.

The sentences people type for this are few and regular: names, a city with a state code, days and ranges of days, a label. Most coworkers won't have an Ollama key, and the monthly report already works fully offline. The holiday fetch showed how models behave here: `glm-5.4` ignores the `format` schema and needs lenient parsing (202612061439-research-with-tools-then-answer-in-forced-json).

## Decision

`internal/intake` reads text with a small grammar first. It knows names joined by "and", "e" and commas; "from", "de", "do" and "da" before a city and a state code; counts like "3 workers"; dates as 2027-02-15, 15/02, "15 feb", "dec 4", "4 de dezembro", bare days that take the month next to them, and ranges with "to", "a", "até" or "-"; and the labels PTO, vacation, férias and sick. People in time off are matched against the team by full name, first name or the start of a first name, and "everyone" or "todos" means everyone on the team on those days. A missing year is the one closest to today.

When the grammar can't read part of the text, it says which part and why. If `OLLAMA_API_KEY` is set, the whole text then goes to a model (`glm-5.4` by default, `--model` to change it) with the team and today's date. Its answer is read leniently, names are matched the same way, and the store checks the result like any other change. Without a key, the person gets the parts the grammar couldn't read and nothing is written. Either way, nothing is written before the person confirms.

Alternatives considered:

- A model only. Rejected: it needs a key and the network for every edit, answers differ run to run, and tests would depend on a model.
- A grammar only. Rejected for now: people will type things it doesn't know ("the friday after next"), and a model is a cheap way to cover those for whoever has a key.

## Consequences

- Most edits work offline, instantly and the same way every time, and the grammar is tested with tables of real phrasings.
- A phrasing the grammar misses is a test case to add, not a prompt to tune.
- City names aren't checked against a list; the holiday fetch notices a city that doesn't exist.
- A name with "de" can be read wrong ("Pedro de Rio de Janeiro" reads the city as "Janeiro"); "do" and "from" win over "de", and the confirm step shows the result before anything is saved.
