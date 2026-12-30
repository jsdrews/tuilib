---
type: Example Program
title: examples/appearance/layouts
description: Package layouts demonstrates that pkg/layout can describe arbitrary compositions without the caller doing "m.h-2" math.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/appearance/layouts
tags:
- example
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-examples-appearance-layouts
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/appearance/layouts
  title: tuilib examples/appearance/layouts @ v0.50.0
---

# examples/appearance/layouts

Package layouts demonstrates that pkg/layout can describe arbitrary compositions
without the caller doing "m.h-2" math. A home screen with a menu pushes each
sub-demo as a child screen, each with a different layout.Node tree.

It builds on [pkg/help](/packages/pkg-help.md), [pkg/layout](/packages/pkg-layout.md), [pkg/list](/packages/pkg-list.md), [pkg/pane](/packages/pkg-pane.md), [pkg/screen](/packages/pkg-screen.md), [pkg/theme](/packages/pkg-theme.md).

Run it with `go run ./examples/appearance/layouts` from the tuilib repo. Files: [layouts.go](https://github.com/jsdrews/tuilib/blob/v0.50.0/examples/appearance/layouts/layouts.go).
