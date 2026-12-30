---
type: Library Rule
title: 'Rule 34: Choose the component by the data''s shape'
description: Choose the component by the data's shape
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-34-choose-the-component-by-the-data-s-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/34-choose-the-component-by-the-data-s.md
  title: 'tuilib: .agents/rules/34-choose-the-component-by-the-data-s.md @ v0.49.0'
---

# Rule 34: Choose the component by the data's shape

When remote data may
be too large for one request, classify it before writing a screen:
what an item is — a **Record** (fields compared across items), an
**Event** (fields in a timeline read in order), or a **Line** (raw
text read in order) — and how an item is reached — **Seekable**
(item N fetchable directly, with a total), **Anchored** (walked
forwards or backwards from an anchor, no reliable total), or
**Streamed** (only the tail, then what arrives). **Growing** data
gains items while the user watches. The terms are in `CONTEXT.md`.

| | Seekable | Anchored | Streamed |
|---|---|---|---|
| **Record** | `table` + `SetWindow` + `source.Model` | `table` (`Anchored`) + `source.Anchored` | `table` + `SetKeyedRows` from a watch |
| **Event** | `eventlog` + `source.Model` (`MaxHeld`) + `inspector` on enter | `eventlog` (`Anchored`) + `source.Anchored` + `inspector` | `logview` + `inspector` |
| **Line** | `eventlog` + `source.Model` (`MaxHeld`) | `eventlog` (`Anchored`) + `source.Anchored` | `logview` + `pkg/resume` |

Bind them with `pkg/remote` (`NewEventlog` / `NewTable` over a
`Seekable` or `Anchored` shape): the screen supplies the fetch
functions and forwards `Update`, and the binding owns the routing —
paging, mirroring what is held, landing search hits, re-anchoring,
and keeping state across `Restyle`. **Growing** data is one call,
`SetGrowing(true)`: the source polls every `Follow`, and the view
pins the newest item and counts what arrives once the user scrolls
away.
Several bound views can share a screen, or sit in `pkg/tab` bodies that
all receive the same messages: `ViewportChangedMsg` and
`QueryChangedMsg` carry the view's `Token`, and a binding acts only on
its own. A screen driving `pkg/source` by hand over two views must check
`Token` the same way, or each view fetches what the other scrolled to.
`examples/remotedata` holds four bound views behind one tab strip.
`examples/remotedata/events` is the whole Seekable loop,
`examples/remotedata/anchored` the Anchored one (`Query.FromAnchor`
starts a view; every other request extends an edge, and a search hit
re-anchors with `log.Reanchor()` + `src.SetAnchor(source.At(hit))`),
and `examples/remotedata/podlogs` the Streamed one.

- **If it fits in one request, don't page it**: a `textview`, or
  `SetRows`. Paging machinery is for data that doesn't fit.
- **Events never go in a table.** A timeline has one order; a
  table's reasons to exist are sorting and comparing across rows.
  Put the fields one enter away, in an `inspector` (rule 16).
- **Search jumps, filter narrows.** A filter is part of the query
  and returns fewer items; search moves the view to the next match
  and keeps its context. They are separate controls — a filtered
  result loses exactly the surrounding lines a reader needed.
- **Push channels are hints.** AWX's and Prefect's websockets drop
  messages under load and can't resume; poll for the data and let a
  push only make the next poll sooner.

Per-source classification (Prefect runs and logs, AWX job events,
Elasticsearch, pod logs, generic REST), and the API facts behind
each, are in `docs/remote-data.md`.

From [.agents/rules/34-choose-the-component-by-the-data-s.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/34-choose-the-component-by-the-data-s.md).
