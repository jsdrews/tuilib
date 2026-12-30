---
type: Go Package
title: internal/remoteview
description: 'Package remoteview is the machinery pkg/table and pkg/eventlog share for showing data that lives behind a slow remote source: which query the items on screen answer, whether that is still the one the user committed, what failed, what the border says about it, and — in Range — which items are reside…'
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/internal/remoteview
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-internal-remoteview-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/internal/remoteview
  title: github.com/jsdrews/tuilib/internal/remoteview source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/internal/remoteview
---

# internal/remoteview

Package `github.com/jsdrews/tuilib/internal/remoteview`.

## Package documentation

Package remoteview is the machinery pkg/table and pkg/eventlog share for showing
data that lives behind a slow remote source: which query the items on screen
answer, whether that is still the one the user committed, what failed, what the
border says about it, and — in Range — which items are resident at all.

It holds state and answers questions; it renders nothing and owns no component.
Each host keeps its own cursor, rendering and query model, and asks this
package the questions that must be answered the same way in every component
that shows remote data: are these items stale, what does the border suffix read,
is a spinner due.

## Dependencies

It imports [internal/tick](/packages/internal-tick.md), [pkg/focus](/packages/pkg-focus.md). Third-party imports: [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md). Imported by [pkg/eventlog](/packages/pkg-eventlog.md), [pkg/remote](/packages/pkg-remote.md), [pkg/table](/packages/pkg-table.md).

## Exported API

```go
const FrameEvery = 90 * time.Millisecond
var Frames = []string{ ... }
type Answer struct{ ... }
type Missing struct{ ... }
type Range[T any] struct{ ... }
    func NewRange[T any]() Range[T]
    func NewSpan[T any]() Range[T]
type Status struct{ ... }
type TickMsg struct{ ... }
```

Source: [internal/remoteview](https://github.com/jsdrews/tuilib/tree/v0.49.0/internal/remoteview) at v0.49.0.
