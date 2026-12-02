# Use Ollama Cloud for the holiday fetch

## Status

Accepted

## Context

The holiday fetch needs a model that can call tools, plus web search and page fetching. The first design followed geeksilva97/bethoven, which uses the Anthropic SDK with Anthropic's server-side web search. We have no Anthropic API key. We have an Ollama key (October 2026).

Ollama Cloud offers `/api/chat` (tool calling, and `format` for JSON output that follows a schema), `/api/web_search` and `/api/web_fetch`, all authenticated with `Authorization: Bearer $OLLAMA_API_KEY`.

## Decision

Use Ollama Cloud. Our code runs the tool loop: it sends `web_search`, `web_fetch` and `submit_holidays` as tools, runs each search or fetch the model asks for, and stops when the model calls `submit_holidays`. The loop is capped at about 8 rounds and 5 searches.

The client is plain `net/http`. The official `ollama/ollama/api` package pulls in the whole Ollama module for three calls.

The default model is `gpt-oss:120b`, which Ollama's docs suggest for search with tools. `--model` overrides it.

## Consequences

- No new account or key is needed.
- We own the tool loop: about 150 lines, with the round cap and error handling.
- Open models make more mistakes in search-then-extract work than the model bethoven uses. The output validation and the yearly review (see the ADR on fetching local holidays) catch them.
- Moving to another provider means writing a new implementation of the fetcher interface.
