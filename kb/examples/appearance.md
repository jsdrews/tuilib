---
type: Example Program
title: examples/appearance
description: 'Package appearance is the look showcase: palettes, surfaces, glyphs and the components whose subject is how they are drawn, so a change that breaks an older look shows up where you can see it.'
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/appearance
tags:
- example
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-examples-appearance
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/appearance
  title: tuilib examples/appearance @ v0.50.0
---

# examples/appearance

Package appearance is the look showcase: palettes, surfaces, glyphs and the
components whose subject is how they are drawn, so a change that breaks an older
look shows up where you can see it.

    Look     palette, surface and glyph pickers that redraw the whole app
             live (rule 35), beside what each kind of component is handed —
             a list (the surface), an input and a toggle (its field form), a
             modal (its overlay form), and a pane pinned to Outlined
    Form     a pkg/form wizard holding every field kind on one card: notes,
             validation on leaving a step, a select that must be picked, a
             multi-select, a text area, and typed values in wells
    Text     pkg/textview: a document to read, search and wrap
    Panes    border styles, title positions and slot brackets side by side
    Layouts  pkg/layout trees — VStack, HStack, ZStack, Center, Fixed, Flex —
             each pushed as its own screen (rule 2)

The tabs are pkg/tab (rule 21): shift+←/→ or 1–5 switch. Each tab is its own
package beside this one.

It builds on [pkg/help](/packages/pkg-help.md), [pkg/layout](/packages/pkg-layout.md), [pkg/palette](/packages/pkg-palette.md), [pkg/screen](/packages/pkg-screen.md), [pkg/surface](/packages/pkg-surface.md), [pkg/tab](/packages/pkg-tab.md), [pkg/theme](/packages/pkg-theme.md).

Run it with `go run ./examples/appearance` from the tuilib repo. Files: [appearance.go](https://github.com/jsdrews/tuilib/blob/v0.50.0/examples/appearance/appearance.go).
