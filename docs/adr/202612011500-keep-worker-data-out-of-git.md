# Keep worker data out of git

## Status

Accepted

## Context

The report needs each worker's name, state and city, their PTO dates, and the holidays of the cities they live in. That is personal data about real people, and the repository may be shared with people outside the team. The docs already use made-up names (Ana Souza, Bruno Lima, Carla Mendes, Diego Rocha) and a made-up client (Globex).

The ADR on fetching local holidays (202611292322-fetch-local-holidays-once-a-year-into-a-reviewed-file) says the reviewed holidays file gets committed. That file names every city a worker lives in.

## Decision

`config.yml`, `time_off.yml` and `holidays/` are gitignored. They live only on the machine that builds the report. The repo keeps `config.example.yml`, `time_off.example.yml` and `holidays.example.yml` with made-up data, to show the shape of each file.

The holidays file is still reviewed before use, but it is not committed. This replaces the "commits it" step in 202611292322-fetch-local-holidays-once-a-year-into-a-reviewed-file. The rest of that decision stands.

Tests and docs use made-up names only.

## Consequences

- Nothing in git history names a worker, their city or their days off.
- There is no history of the data. A lost machine means rebuilding the files, and the backup is on the report author.
- A new machine needs the three files copied over by hand.
- A change to a file's shape has to update its example in the same commit, or the example goes stale silently.
