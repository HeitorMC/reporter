# Compute national holidays in code

## Status

Accepted

## Context

Every worker loses the same national holidays, and the report lists them by name, like `Dia da Independência (07/sep)`. Brazil's national holidays are 9 fixed dates plus Sexta-feira Santa, which falls two days before Easter. Carnaval and Corpus Christi also move with Easter, but they are pontos facultativos, not holidays.

The Go libraries we looked at in October 2026 cover Brazil only partly, and we couldn't tell how they are maintained.

## Decision

Compute national holidays in our own code: the fixed dates, plus Easter with the standard algorithm and the dates that depend on it. Pontos facultativos are their own kind, and a config setting decides whether they count as days off.

## Consequences

- The rules are about 60 lines we own and test. They don't depend on a library or the network.
- When a federal law adds or moves a holiday, we change the code. The 20/nov holiday (Consciência Negra) became national in 2024, so this does happen.
- The same dates serve as a reference to validate anything the AI fetch returns for national holidays.
