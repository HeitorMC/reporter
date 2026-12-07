# Research with tools, then answer in forced JSON

## Status

Accepted

## Context

202611292323-use-ollama-cloud-for-the-holiday-fetch had the model research with `web_search` and `web_fetch`, then end by calling a `submit_holidays` tool whose arguments followed a JSON Schema.

Three live runs in December 2026 (`gpt-oss:120b`, the example config's five cities) showed two problems:

- The model often kept searching until the round limit ran out and never submitted, even after a message saying the round was its last.
- When it did submit, it ignored the tool's schema. Ollama doesn't enforce tool parameter schemas. A Curitiba submission used `description` and `type: "municipal_holiday"` instead of `name`, `scope` and `kind`, with dates as `DD/MM/YYYY`, so every entry failed the checks.

The research itself was good: it found Curitiba's municipal holiday law and Paraná's 2026 decree.

## Decision

Split the fetch in two steps:

1. Research: the model gets only `web_search` and `web_fetch`, for at most 7 rounds, 5 searches and 5 page reads. It ends when the model replies without a tool call, or when the rounds run out.
2. Answer: one more chat call with no tools. It sets Ollama's `format` option to the holidays JSON Schema, and the prompt spells out the exact JSON shape with an example.

Ollama enforces `format` for some models but not all. In a live run, `glm-5.4` ignored it and answered with a bare array inside a Markdown code fence. So the answer is parsed leniently (a fenced or unfenced object or array), and the checks on every entry stay strict: an entry with a missing or wrong field is dropped with a note.

This replaces the `submit_holidays` tool from 202611292323-use-ollama-cloud-for-the-holiday-fetch. Ollama as the provider, the plain `net/http` client and the checks on the answer stand.

We considered keeping the tool and retrying invalid submissions, or mapping the model's own field names to ours. Retrying spends rounds on a problem the model keeps making, and mapping guesses at names that change between models and runs.

## Consequences

- The model can't keep searching forever: the answer step has no tools.
- Models that honor `format` always answer in the right shape. Others mostly do, given the example in the prompt, and the checks catch the rest.
- Lenient parsing takes the first JSON value in the reply. Text the model adds around it is ignored.
- The answer is only as good as the research that came before it. The yearly review of `holidays/<year>.yml` is still the safety net.
