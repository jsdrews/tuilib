---
type: Go Package
title: internal/cmdtest
description: Package cmdtest runs tea commands in tests without waiting on timers.
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/internal/cmdtest
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-internal-cmdtest-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/internal/cmdtest
  title: github.com/jsdrews/tuilib/internal/cmdtest source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/internal/cmdtest
---

# internal/cmdtest

Package `github.com/jsdrews/tuilib/internal/cmdtest`.

## Package documentation

Package cmdtest runs tea commands in tests without waiting on timers.

A component's Update returns commands of two kinds: work that answers at once (a
query, a focus request, a message) and timers that sleep first (a cursor blink,
a spinner frame). Tests want the first and not the second. tuilib's own timers
go through internal/tick, which tick.Instant makes return at once; timers from
other libraries — bubbles' cursor blink — cannot be reached that way, so Run
gives each command a moment and drops the ones still sleeping.

## Dependencies

Third-party imports: [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md).

## Guidance

- Anti-pattern: [Don't schedule a library timer with `tea.Tick`](/anti-patterns/don-t-schedule-a-library-timer-with.md)

## Exported API

```go
const Grace = 20 * time.Millisecond
func Run(cmd tea.Cmd) []tea.Msg
```

Source: [internal/cmdtest](https://github.com/jsdrews/tuilib/tree/v0.49.0/internal/cmdtest) at v0.49.0.
