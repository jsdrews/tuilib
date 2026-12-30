---
type: Go Package
title: pkg/statusbar
description: Package statusbar renders a one-line status strip with left/center/right slots, modeled on pug's footer.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/statusbar
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-statusbar-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/statusbar
  title: github.com/jsdrews/tuilib/pkg/statusbar source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/statusbar
---

# pkg/statusbar

Package `github.com/jsdrews/tuilib/pkg/statusbar`.

## Package documentation

Package statusbar renders a one-line status strip with left/center/right slots,
modeled on pug's footer.

The left and right slots are static (e.g. a "? help" hint, a version string).
The center is a message region with three states — neutral (empty), info,
and error — each with its own style preset. Call SetInfo / SetError to show
a message; call ClearMessage (or forward tea messages through Update, which
auto-clears on any KeyMsg) to wipe it.

## Dependencies

It imports [pkg/geom](/packages/pkg-geom.md). Third-party imports: [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [pkg/app](/packages/pkg-app.md), [pkg/theme](/packages/pkg-theme.md).

## Guidance

- Component guide: [Breadcrumb and statusbar](/docs/components/bars.md)

## Exported API

```go
type MessageKind int
    const MessageNone MessageKind = iota ...
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
```

Source: [pkg/statusbar](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/statusbar) at v0.50.0.
