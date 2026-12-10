# List time off as one line per period

## Status

Accepted

## Context

The Hours Off table had one line per day off, like the hand-made September 2026 report: "PTO (04/sep)". When a day had both a holiday and time off, the holiday won the label.

A review run on 2026-12-07 showed what that does to a month with vacations. Four workers on vacation from 01/dec to 18/dec made the table taller than the A4 page, and the PDF cut off the last rows without any error: one worker's hours off were missing from the PDF the boss gets.

The user decided how vacations and PTO should read: as one period, and a holiday inside the period is covered by it, not listed.

## Decision

Each time off entry is one line, with its dates clipped to the month and to the worker's days on the team:

- a period: "Vacation (01/dec - 18/dec)", the style of the hand-made November 2026 report;
- a single day: "PTO (04/sep)", as before.

A holiday or a ponto facultativo taken off that falls inside a worker's time off isn't listed: the time off covers the day, and the day counts once. A vacation from 01/dec to 31/dec shows one line, with no separate line for Natal. Holidays outside time off still get one line each.

This reverses the earlier rule that a holiday wins the label over PTO on the same day.

The day count and hours don't change: they still count every weekday off once.

The PDF also refuses to write a page whose content runs past the bottom margin, with an error, instead of cutting rows.

## Consequences

- A long vacation takes one line, so the report fits on one page except with dozens of workers, and then it fails loud.
- The Days column can be larger than the number of lines in Description.
- A single PTO day on a holiday now reads "PTO (07/sep)", not the holiday's name.
- Two time off entries that touch (for example 01–15/dec and 16–31/dec) stay two lines.
