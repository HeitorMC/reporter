# Draw the PDF with go-pdf/fpdf

## Status

Accepted

## Context

The PDF has to look like the one exported from Google Docs: one A4 page in Arial, a bold title, the month, and two bordered tables with numbers aligned right. The boss already receives it in this format.

We considered two ways to build it:

- render an HTML template with headless Chromium (Playwright's Chromium was already installed);
- draw it directly with a Go PDF library.

## Decision

Draw it with `go-pdf/fpdf`, the maintained fork of gofpdf. Load Arial from `/usr/share/fonts/truetype/msttcorefonts/` when it's installed. Otherwise fall back to Liberation Sans, embedded in the binary: it has the same character widths as Arial and its license allows shipping it.

We rejected headless Chromium because the CLI would then need a browser at runtime, which goes against shipping a single binary (see the Go CLI ADR).

## Consequences

- No browser and no external process. The layout is code we can test.
- Layout changes are made in Go code, not in HTML and CSS.
- The fallback font is close to Arial but not identical in shape.
