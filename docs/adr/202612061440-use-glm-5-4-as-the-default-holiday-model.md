# Use glm-5.4 as the default holiday model

## Status

Accepted

## Context

202611292323-use-ollama-cloud-for-the-holiday-fetch set `gpt-oss:120b` as the default model, following Ollama's docs. In December 2026 the API key could use 27 cloud models (`GET /api/tags`), and `gpt-oss:120b` was the oldest of them, from August 2025.

`glm-5.4` was Zhipu's flagship, released around 23 November 2026. As of 2026-12-06 there were no official benchmarks. Third-party reviews ranked it upper-middle on coding, reported a 31/31 pass rate on strict tool schemas, and called it slow. The user chose GLM.

## Decision

Make `glm-5.4` the default for `report holidays fetch`. `--model` still picks any other model.

This replaces the default model named in 202611292323-use-ollama-cloud-for-the-holiday-fetch. The rest of that decision stands.

## Consequences

- Fetches use a newer model by default. Being slow matters little for a fetch that runs once a year.
- If `glm-5.4` leaves Ollama Cloud or stops supporting `format`, fetches fail until the default changes. `glm-5.3` is the first fallback to try.
- The claims behind this choice come from third-party reviews, not benchmarks. A live comparison on a place with a known answer would settle it.
