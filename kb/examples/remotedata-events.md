---
type: Example Program
title: examples/remotedata/events
description: 'Package events demonstrates pkg/eventlog over Seekable, Growing data: an AWX job''s events, read over HTTP from demoapi''s AWX-shaped endpoints (/api/v2/jobs/{id}/jobevents/).'
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/examples/remotedata/events
tags:
- example
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-examples-remotedata-events
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/examples/remotedata/events
  title: tuilib examples/remotedata/events @ v0.49.0
---

# examples/remotedata/events

Package events demonstrates pkg/eventlog over Seekable, Growing data:
an AWX job's events, read over HTTP from demoapi's AWX-shaped endpoints
(/api/v2/jobs/{id}/job_events/). Events are numbered by counter, carry 0 to n
lines of stdout, and — while the job runs — keep arriving, some of them saved
late. L cycles the server's latency.

The screen is bound with pkg/remote, so all it writes is the AWX client:
page and find, two ordinary functions taking a context and a typed request.
They are written the way a client of the real AWX would be:

  - Unfiltered, a page is a counter range (counter__gt / counter__lte), and the
    total is the highest counter, not count — counters missing from the range
    are events not saved yet, shown as holes.
  - Filtered, counters no longer line up with positions, so a page is AWX's page
    mode, and a search hit is turned into a position with one more request for
    count.
  - A search asks for "the first match past this counter" (stdout__icontains,
    counter__gt, page_size=1).
  - A running job is done when event_processing_finished says so, not when
    status does: the last events are saved after the job ends.

The routing between the view and its source — paging as you scroll, following,
landing search hits, dropping replies nobody waits for — is the binding's.

New is a running job: following is on while the view is on the newest event;
scroll up and it stops, the border counts what arrived since, and G returns.
NewFinished is a job that has already ended — the troubleshooting case — opened
at its first event: search (/, then n/N) walks the loaded events and, past them,
asks AWX for the next match. Enter opens an event's fields in an inspector.

It builds on [pkg/app](/packages/pkg-app.md), [pkg/eventlog](/packages/pkg-eventlog.md), [pkg/help](/packages/pkg-help.md), [pkg/inspector](/packages/pkg-inspector.md), [pkg/layout](/packages/pkg-layout.md), [pkg/remote](/packages/pkg-remote.md), [pkg/screen](/packages/pkg-screen.md), [pkg/theme](/packages/pkg-theme.md).

Run it with `go run ./examples/remotedata/events` from the tuilib repo. Files: [events.go](https://github.com/jsdrews/tuilib/blob/v0.49.0/examples/remotedata/events/events.go).
