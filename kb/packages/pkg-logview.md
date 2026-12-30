---
type: Go Package
title: pkg/logview
description: Package logview is a streaming text viewer with incremental search and keyboard navigation, wrapped in a pane.
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/logview
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-logview-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/logview
  title: github.com/jsdrews/tuilib/pkg/logview source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/logview
---

# pkg/logview

Package `github.com/jsdrews/tuilib/pkg/logview`.

## Package documentation

Package logview is a streaming text viewer with incremental search and keyboard
navigation, wrapped in a pane.

Use it for tailing logs, command output, or any append-mostly text where
the user wants to scroll back, search for a substring, and jump between
matches without losing the live tail. The body is a pkg/pane.Pane (so
pgup/pgdn/arrows/mouse-wheel scrolling work out of the box) plus a
pkg/filter.Model for the "/-to-search" overlay.

Features:
  - Append / AppendLines / Clear streaming API
  - MaxLines ring-buffer cap (0 = unbounded)
  - Auto-follow: stays glued to the bottom while parked there; pauses when the
    user scrolls up; "G" jumps to bottom and re-engages follow
  - "/" focuses an embedded filter input; typing highlights case-insensitive
    substring matches inline; enter blurs (keeps the query active for n/N);
    esc clears
  - n / N step to the next / previous match
  - g / G jump to top / bottom
  - "\" toggles filter mode: when on (and a query is active), only lines
    containing the query are shown — highlights and n/N jumping still work
  - Pane bottom-left status: "FOLLOWING" or "PAUSED", plus "m/n" while a query
    is active, plus "filter" while filter mode is on

Items pushed in are plain strings, one per line. Render the highlight in place
by setting MatchStyle (or via theme.Logview()).

## Dependencies

It imports [pkg/ansi](/packages/pkg-ansi.md), [pkg/filter](/packages/pkg-filter.md), [pkg/focus](/packages/pkg-focus.md), [pkg/geom](/packages/pkg-geom.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/help](/packages/pkg-help.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/pane](/packages/pkg-pane.md), [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md). Imported by [pkg/output](/packages/pkg-output.md), [pkg/theme](/packages/pkg-theme.md). Used by the examples [examples/liveops](/examples/liveops.md), [examples/navigation/tabs](/examples/navigation-tabs.md), [examples/processes](/examples/processes.md), [examples/remotedata/podlogs](/examples/remotedata-podlogs.md).

## Guidance

- Component guide: [LogView](/docs/components/logview.md)
- Library Rule: [Rule 9: Components own their pane](/rules/rule-9-components-own-their-pane.md)
- Library Rule: [Rule 13: Cap streaming buffers](/rules/rule-13-cap-streaming-buffers.md)
- Anti-pattern: [Don't leave a streaming buffer uncapped](/anti-patterns/don-t-leave-a-streaming-buffer-uncapped.md)
- Anti-pattern: [Don't roll your own log viewer](/anti-patterns/don-t-roll-your-own-log-viewer.md)
- Anti-pattern: [Don't use `pkg/logview` for static text](/anti-patterns/don-t-use-pkg-logview-for-static.md)

## Exported API

```go
const DefaultMaxLines = 10000
type Keys struct{ ... }
    func DefaultKeys() Keys
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
type State struct{ ... }
```

Source: [pkg/logview](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/logview) at v0.49.0.
