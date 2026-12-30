---
type: Go Package
title: internal/tick
description: Package tick is the timer every tuilib component schedules through, and the seam tests use to stop waiting on real time.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/internal/tick
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-internal-tick-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/internal/tick
  title: github.com/jsdrews/tuilib/internal/tick source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/internal/tick
---

# internal/tick

Package `github.com/jsdrews/tuilib/internal/tick`.

## Package documentation

Package tick is the timer every tuilib component schedules through, and the seam
tests use to stop waiting on real time.

After replaces tea.Tick in library code for one reason beyond tests: tea.Tick
starts its timer when the command is created, so running the same command twice
blocks forever on the second run. After starts the wait when the command runs,
so a command is safe to run again.

Instant makes every After fire at once for the rest of a test — a debounce,
a settle delay, a poll interval or a spinner frame no longer costs its duration.
Code that feeds a timer's message straight back into Update and runs the next
one should not use it: a spinner that re-arms instantly never stops.

## Dependencies

Third-party imports: [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md). Imported by [internal/remoteview](/packages/internal-remoteview.md), [pkg/banner](/packages/pkg-banner.md), [pkg/eventlog](/packages/pkg-eventlog.md), [pkg/poll](/packages/pkg-poll.md), [pkg/source](/packages/pkg-source.md), [pkg/table](/packages/pkg-table.md).

## Guidance

- Anti-pattern: [Don't schedule a library timer with `tea.Tick`](/anti-patterns/don-t-schedule-a-library-timer-with.md)

## Exported API

```go
func After(d time.Duration, fn func(time.Time) tea.Msg) tea.Cmd
func Instant(t Cleaner)
type Cleaner interface{ ... }
```

Source: [internal/tick](https://github.com/jsdrews/tuilib/tree/v0.50.0/internal/tick) at v0.50.0.
