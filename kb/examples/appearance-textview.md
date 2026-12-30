---
type: Example Program
title: examples/appearance/textview
description: 'Package textview demonstrates pkg/textview: a read-only viewer for static text content with search, wrap toggle, and vim-style navigation.'
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/examples/appearance/textview
tags:
- example
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-examples-appearance-textview
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/examples/appearance/textview
  title: tuilib examples/appearance/textview @ v0.49.0
---

# examples/appearance/textview

Package textview demonstrates pkg/textview: a read-only viewer for static text
content with search, wrap toggle, and vim-style navigation.

Two synthetic documents cycle via `d` — a rendered README and a git diff.
`/` focuses the search bar, `n`/`N` step matches, `w` toggles word-wrap, `g`/`G`
and `ctrl+u/d` scroll. The bottom-left slot shows the current match position.

It builds on [pkg/help](/packages/pkg-help.md), [pkg/layout](/packages/pkg-layout.md), [pkg/screen](/packages/pkg-screen.md), [pkg/textview](/packages/pkg-textview.md), [pkg/theme](/packages/pkg-theme.md).

Run it with `go run ./examples/appearance/textview` from the tuilib repo. Files: [textview.go](https://github.com/jsdrews/tuilib/blob/v0.49.0/examples/appearance/textview/textview.go).
