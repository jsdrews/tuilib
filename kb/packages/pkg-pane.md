---
type: Go Package
title: pkg/pane
description: Package pane provides a bordered, titled, scrollable region for Bubble Tea TUIs.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/pane
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-pane-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/pane
  title: github.com/jsdrews/tuilib/pkg/pane source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/pane
---

# pkg/pane

Package `github.com/jsdrews/tuilib/pkg/pane`.

## Package documentation

Package pane provides a bordered, titled, scrollable region for Bubble Tea TUIs.
A Pane owns a viewport and renders a vertical scrollbar along its right edge.
Any string content can be placed inside — render a child model to a string
via its View() method and pass it to SetContent. While SetLoading(true) is in
effect, the body is replaced by a centered spinner (with optional LoadingLabel)
until SetLoading(false) restores the content.

## Dependencies

It imports [pkg/ansi](/packages/pkg-ansi.md), [pkg/geom](/packages/pkg-geom.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbles/spinner`](/external/bubbles.md), [`github.com/charmbracelet/bubbles/viewport`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [pkg/action](/packages/pkg-action.md), [pkg/alert](/packages/pkg-alert.md), [pkg/confirm](/packages/pkg-confirm.md), [pkg/eventlog](/packages/pkg-eventlog.md), [pkg/filter](/packages/pkg-filter.md), [pkg/form](/packages/pkg-form.md), [pkg/help](/packages/pkg-help.md), [pkg/input](/packages/pkg-input.md), [pkg/inspector](/packages/pkg-inspector.md), [pkg/list](/packages/pkg-list.md), [pkg/logview](/packages/pkg-logview.md), [pkg/menu](/packages/pkg-menu.md), [pkg/table](/packages/pkg-table.md), [pkg/textview](/packages/pkg-textview.md), [pkg/theme](/packages/pkg-theme.md), [pkg/toggle](/packages/pkg-toggle.md), [pkg/tree](/packages/pkg-tree.md). Used by the examples [examples/appearance/form](/examples/appearance-form.md), [examples/appearance/layouts](/examples/appearance-layouts.md), [examples/appearance/look](/examples/appearance-look.md), [examples/appearance/pane](/examples/appearance-pane.md), [examples/navigation/drilldown](/examples/navigation-drilldown.md), [examples/navigation/prescreen](/examples/navigation-prescreen.md), [examples/navigation/stack](/examples/navigation-stack.md), [examples/navigation/tabs](/examples/navigation-tabs.md).

## Guidance

- Component guide: [Pane](/docs/components/pane.md)
- Library Rule: [Rule 25: Reserve arrows + hjkl for scroll, library-wide](/rules/rule-25-reserve-arrows-hjkl-for-scroll-library-wide.md)

## Exported API

```go
const SlotBracketsNone = surface.BracketsNone ...
const ScrollbarWidth = 1 ...
const HScrollStep = 4
const WheelStep = 3
func Borderize(content string, border lipgloss.Border, color lipgloss.TerminalColor, ...) string
func HScrollbar(width, total, visible, offset int) string
func HScrollbarWith(width, total, visible, offset int, g glyph.Set) string
func Scrollbar(height, total, visible, offset int) string
func ScrollbarWith(height, total, visible, offset int, g glyph.Set) string
type BorderPosition int
    const TopLeftBorder BorderPosition = iota ...
type Keys struct{ ... }
    func DefaultKeys() Keys
type Options struct{ ... }
type Pane struct{ ... }
    func New(opts Options) Pane
type SlotBracketStyle = surface.Brackets
```

Source: [pkg/pane](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/pane) at v0.50.0.
