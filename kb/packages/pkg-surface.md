---
type: Go Package
title: pkg/surface
description: Package surface describes how a component's edge and body are drawn — a line border, a filled card, a header band, a drop shadow — as data, and derives the colours that data needs from a palette.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/surface
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-surface-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/surface
  title: github.com/jsdrews/tuilib/pkg/surface source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/surface
---

# pkg/surface

Package `github.com/jsdrews/tuilib/pkg/surface`.

## Package documentation

Package surface describes how a component's edge and body are drawn — a line
border, a filled card, a header band, a drop shadow — as data, and derives the
colours that data needs from a palette.

A Surface never holds a colour. It names roles (Card, Shadow, EdgeActive, …),
and a palette supplies them through Derive, so any surface can be drawn in
any palette. Resolve pairs a surface with derived colours and the terminal's
capabilities, following the surface's fallback chain until it reaches one the
terminal can draw, and that resolved value is what a pane renders.

The package imports nothing from tuilib: palettes, themes and panes all depend
on it, and it depends on none of them. See docs/surfaces.md.

## Dependencies

Third-party imports: [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/lucasb-eyer/go-colorful`](/external/go-colorful.md), [`github.com/muesli/termenv`](/external/termenv.md). Imported by [internal/grouping](/packages/internal-grouping.md), [pkg/action](/packages/pkg-action.md), [pkg/alert](/packages/pkg-alert.md), [pkg/app](/packages/pkg-app.md), [pkg/confirm](/packages/pkg-confirm.md), [pkg/eventlog](/packages/pkg-eventlog.md), [pkg/filter](/packages/pkg-filter.md), [pkg/form](/packages/pkg-form.md), [pkg/help](/packages/pkg-help.md), [pkg/input](/packages/pkg-input.md), [pkg/inspector](/packages/pkg-inspector.md), [pkg/list](/packages/pkg-list.md), [pkg/logview](/packages/pkg-logview.md), [pkg/menu](/packages/pkg-menu.md), [pkg/palette](/packages/pkg-palette.md), [pkg/pane](/packages/pkg-pane.md), [pkg/table](/packages/pkg-table.md), [pkg/textview](/packages/pkg-textview.md), [pkg/theme](/packages/pkg-theme.md), [pkg/toggle](/packages/pkg-toggle.md), [pkg/tree](/packages/pkg-tree.md). Used by the examples [examples/appearance](/examples/appearance.md), [examples/appearance/look](/examples/appearance-look.md).

## Exported API

```go
var Outlined = OutlinedWith(lipgloss.NormalBorder()) ...
func Contrast(a, b lipgloss.TerminalColor) float64
func EnsureContrast(fg, bg lipgloss.TerminalColor, ratio float64) lipgloss.TerminalColor
func Legible(fg, bg lipgloss.TerminalColor) bool
type Brackets int
    const BracketsNone Brackets = iota ...
type Caps struct{ ... }
type Cell struct{ ... }
type Colours struct{ ... }
    func Derive(s Seeds, overrides map[Role]lipgloss.TerminalColor, profile termenv.Profile) Colours
type DividerStyle struct{ ... }
type Insets struct{ ... }
type Needs struct{ ... }
type Resolved struct{ ... }
    func Resolve(s Surface, c Colours, caps Caps) Resolved
type Ring struct{ ... }
type Role int
    const None Role = iota ...
type Seeds struct{ ... }
type SelectionStyle struct{ ... }
type Side struct{ ... }
type Surface struct{ ... }
    func Builtins() []Surface
    func OutlinedWith(border lipgloss.Border) Surface
```

Source: [pkg/surface](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/surface) at v0.50.0.
