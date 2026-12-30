---
type: Example Program
title: examples/launcher
description: 'Launcher: the single entry point for tuilib''s examples.'
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/launcher
tags:
- example
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-examples-launcher
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/launcher
  title: tuilib examples/launcher @ v0.50.0
---

# examples/launcher

Launcher: the single entry point for tuilib's examples. It lists the showcases
— screens that each put many features together, so a change that breaks an older
feature shows up where you can see it — and enter pushes the one highlighted
onto the app stack; esc pops back.

The list is a pkg/menu (rule 36): a set of places to go. Its items name no
groups, so it draws flat.

It builds on [pkg/app](/packages/pkg-app.md), [pkg/help](/packages/pkg-help.md), [pkg/layout](/packages/pkg-layout.md), [pkg/menu](/packages/pkg-menu.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/screen](/packages/pkg-screen.md), [pkg/textview](/packages/pkg-textview.md), [pkg/theme](/packages/pkg-theme.md).

Run it with `go run ./examples/launcher` from the tuilib repo. Files: [main.go](https://github.com/jsdrews/tuilib/blob/v0.50.0/examples/launcher/main.go).
