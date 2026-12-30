---
type: Go Package
title: pkg/ansi
description: Package ansi holds small, dependency-free ANSI helpers for the corners of the library where lipgloss's full \x1b[0m reset is the wrong tool — most notably cells inside a styled row (e.g.
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/ansi
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-ansi-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/ansi
  title: github.com/jsdrews/tuilib/pkg/ansi source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/ansi
---

# pkg/ansi

Package `github.com/jsdrews/tuilib/pkg/ansi`.

## Package documentation

Package ansi holds small, dependency-free ANSI helpers for the corners of the
library where lipgloss's full \x1b[0m reset is the wrong tool — most notably
cells inside a styled row (e.g. pkg/table's selected row) where an inner reset
would clobber the row's background.

Fill (and RenderFill, its lipgloss-friendly form) is the general answer:
it wraps content in a highlight and re-opens whatever the content's own escapes
turn off, so a selected row's background spans the row. Every component that
paints a selected row goes through it.

Components that own their own pane (pkg/list, pkg/tree, pkg/logview, …) render
with their own per-row styling and you can keep using lipgloss inside them.
Reach for this package only when downstream rendering will wrap your content in
its own SGR with a background you want preserved.

## Dependencies

Imported by [pkg/app](/packages/pkg-app.md), [pkg/eventlog](/packages/pkg-eventlog.md), [pkg/inspector](/packages/pkg-inspector.md), [pkg/list](/packages/pkg-list.md), [pkg/logview](/packages/pkg-logview.md), [pkg/menu](/packages/pkg-menu.md), [pkg/metrics](/packages/pkg-metrics.md), [pkg/pane](/packages/pkg-pane.md), [pkg/table](/packages/pkg-table.md), [pkg/textview](/packages/pkg-textview.md), [pkg/theme](/packages/pkg-theme.md), [pkg/tree](/packages/pkg-tree.md). Used by the examples [examples/liveops](/examples/liveops.md), [examples/workbench](/examples/workbench.md).

## Exported API

```go
func CellColor(n int, text string) string
func CellColorRGB(r, g, b uint8, text string) string
func ExtractHyperlink(s string) (url, text string, ok bool)
func Fill(s, open string) string
func Hyperlink(url, text string) string
func RenderFill(render func(...string) string, s string) string
```

Source: [pkg/ansi](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/ansi) at v0.49.0.
