---
type: Go Package
title: pkg/input
description: Package input provides a single-line text input wrapped in a pane — a theme-styled, bordered text field with a title slot on the border.
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/input
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-input-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/input
  title: github.com/jsdrews/tuilib/pkg/input source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/input
---

# pkg/input

Package `github.com/jsdrews/tuilib/pkg/input`.

## Package documentation

Package input provides a single-line text input wrapped in a pane — a
theme-styled, bordered text field with a title slot on the border.

Like every other tuilib component (filter, list, …), input owns its own pane:
View() returns the bordered render. Don't wrap an input in another pane — set
Options.Title to put the label on the border instead.

Use input as the building block for any text-entry need:

    in := input.New(theme.New(palette.Dark()).Input())
    in.SetTitle("Name")
    // in your screen's Update: in, cmd = in.Update(msg)
    // in your screen's View:   string := in.View()

Set Options.Echo to EchoMask for a password field. Masking is a display
property only — Value returns the real text — so a "reveal" affordance is just
SetEcho(input.EchoNormal) on a keypress. Reach for form.Password when the field
belongs to a pkg/form rather than standing on its own.

Reach for pkg/filter when you want the same input wired with the "/-to-focus,
enter-commits, esc-clears" key behavior.

## Dependencies

It imports [pkg/focus](/packages/pkg-focus.md), [pkg/geom](/packages/pkg-geom.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/help](/packages/pkg-help.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/pane](/packages/pkg-pane.md), [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbles/textinput`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md). Imported by [pkg/theme](/packages/pkg-theme.md). Used by the examples [examples/appearance/look](/examples/appearance-look.md).

## Guidance

- Component guide: [Input](/docs/components/input.md)
- Library Rule: [Rule 9: Components own their pane](/rules/rule-9-components-own-their-pane.md)

## Exported API

```go
const DefaultMaskChar = '•'
type EchoMode int
    const EchoNormal EchoMode = iota ...
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
type State struct{ ... }
```

Source: [pkg/input](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/input) at v0.49.0.
