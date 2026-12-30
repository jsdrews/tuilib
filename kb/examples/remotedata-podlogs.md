---
type: Example Program
title: examples/remotedata/podlogs
description: 'Package podlogs demonstrates Streamed data: a pod''s log, read the way the Kubernetes API offers it — a tail, then a follow, and nothing else.'
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/remotedata/podlogs
tags:
- example
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-examples-remotedata-podlogs
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/remotedata/podlogs
  title: tuilib examples/remotedata/podlogs @ v0.50.0
---

# examples/remotedata/podlogs

Package podlogs demonstrates Streamed data: a pod's log, read the way the
Kubernetes API offers it — a tail, then a follow, and nothing else. There is no
pagination and no offset, so it goes in a pkg/logview, with pkg/resume keeping
reconnects exact (rule 34).

The fake kubelet here behaves like the real one where it matters:

  - It writes four lines a second, and "since" is truncated to the second,
    so a naive reconnect repeats up to three lines. resume.Tracker remembers how
    many it saw in the last second and drops exactly those.
  - The connection drops every 20 seconds. Each reconnect is marked in the log
    — lines written while it was down are fetched, but anything the kubelet
    rotated away in the meantime would be lost silently, and nothing can tell,
    so the marker says so rather than guessing.
  - The container restarts every 100 seconds. Follow ends with it; the new
    container's lines continue after a marker, and P opens the previous run on
    its own, never interleaved.
  - Only the newest minute (240 lines) is retained. O loads older lines by
    asking for a longer tail — which re-sends every newer line, so it is a key
    you press, never something scrolling does — until the start is reached.

It builds on [pkg/app](/packages/pkg-app.md), [pkg/help](/packages/pkg-help.md), [pkg/layout](/packages/pkg-layout.md), [pkg/logview](/packages/pkg-logview.md), [pkg/resume](/packages/pkg-resume.md), [pkg/screen](/packages/pkg-screen.md), [pkg/theme](/packages/pkg-theme.md).

Run it with `go run ./examples/remotedata/podlogs` from the tuilib repo. Files: [podlogs.go](https://github.com/jsdrews/tuilib/blob/v0.50.0/examples/remotedata/podlogs/podlogs.go).
