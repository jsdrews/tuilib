---
type: Example Program
title: examples/remotedata
description: 'Package remotedata is the remote-data showcase: data too large for one request, one tab per shape (rule 34), each read from demoapi over HTTP the way the real API is read.'
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/remotedata
tags:
- example
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-examples-remotedata
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/remotedata
  title: tuilib examples/remotedata @ v0.50.0
---

# examples/remotedata

Package remotedata is the remote-data showcase: data too large for one request,
one tab per shape (rule 34), each read from demoapi over HTTP the way the real
API is read.

    Records       a table over a paged API — Seekable records, bound with
                  pkg/remote; scrolling is the pagination (rule 29)
    Events        an AWX job's events, still arriving — Seekable, Growing,
                  in pkg/eventlog, with an inspector one enter away
    Finished job  the same job once it has ended, so nothing follows
    Anchored      an Elasticsearch-style log index read with search_after —
                  no offsets, no total, a search that re-anchors
    Pod logs      a Kubernetes pod's log — Streamed, a tail then a follow,
                  in pkg/logview with pkg/resume keeping reconnects exact

The tabs are pkg/tab (rule 21): shift+←/→ or 1–5 switch, keys and the mouse
reach the active tab only, and every other message reaches all of them,
so a tab you are not looking at keeps following its stream. Three of the bodies
are pkg/remote bindings sharing that one message stream; each acts only on its
own view's viewport and filter, which the views name by token.

Each tab is its own package beside this one, so it can be read, copied and
tested alone.

It builds on [pkg/help](/packages/pkg-help.md), [pkg/layout](/packages/pkg-layout.md), [pkg/screen](/packages/pkg-screen.md), [pkg/tab](/packages/pkg-tab.md), [pkg/theme](/packages/pkg-theme.md).

Run it with `go run ./examples/remotedata` from the tuilib repo. Files: [remotedata.go](https://github.com/jsdrews/tuilib/blob/v0.50.0/examples/remotedata/remotedata.go).
