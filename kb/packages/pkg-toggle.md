---
type: Go Package
title: pkg/toggle
description: Package toggle provides a yes/no (boolean) selector wrapped in a pane — two labelled buttons rendered side-by-side with the active side highlighted, inside a bordered titled box.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/toggle
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-toggle-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/toggle
  title: github.com/jsdrews/tuilib/pkg/toggle source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/toggle
---

# pkg/toggle

Package `github.com/jsdrews/tuilib/pkg/toggle`.

## Package documentation

Package toggle provides a yes/no (boolean) selector wrapped in a pane — two
labelled buttons rendered side-by-side with the active side highlighted,
inside a bordered titled box.

Like every other tuilib component (input, filter, list, …), toggle owns its own
pane: View() returns the bordered render. Don't wrap a toggle in another pane —
set Options.Title to put the label on the border instead.

While focused, left/right/h/l/space toggle, and y/n set explicitly:

    tg := toggle.New(theme.New(palette.Dark()).Toggle())
    tg.SetTitle("Send notifications?")
    // in your screen's Update: tg, _ = tg.Update(msg)
    // later: send := tg.Value()

## Dependencies

It imports [pkg/focus](/packages/pkg-focus.md), [pkg/geom](/packages/pkg-geom.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/help](/packages/pkg-help.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/pane](/packages/pkg-pane.md), [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [pkg/theme](/packages/pkg-theme.md). Used by the examples [examples/appearance/look](/examples/appearance-look.md).

## Guidance

- Component guide: [Toggle](/docs/components/toggle.md)
- Library Rule: [Rule 9: Components own their pane](/rules/rule-9-components-own-their-pane.md)

## Exported API

```go
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
type State struct{ ... }
```

Source: [pkg/toggle](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/toggle) at v0.50.0.
