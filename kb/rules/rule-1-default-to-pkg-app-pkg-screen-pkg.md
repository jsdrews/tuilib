---
type: Library Rule
title: 'Rule 1: Default to `pkg/app` + `pkg/screen` + `pkg/layout`'
description: Default to `pkg/app` + `pkg/screen` + `pkg/layout`
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-01-default-to-pkg-app-pkg-screen-pkg-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/01-default-to-pkg-app-pkg-screen-pkg.md
  title: 'tuilib: .agents/rules/01-default-to-pkg-app-pkg-screen-pkg.md @ v0.50.0'
---

# Rule 1: Default to `pkg/app` + `pkg/screen` + `pkg/layout`

A tuilib TUI is a
root `screen.Screen` handed to `app.New(app.Options{...})`. The shell
owns breadcrumb + statusbar + theme cycling + global-key routing +
auto-esc-pop. Your screen declares a `layout.Node` tree in `Layout()`
and handles its own state in `Update`. Only drop to a bare
`tea.Model` + manual layout when you genuinely need something outside
the shell's shape (rare). See `examples/navigation/stack/stack.go` and
`examples/appearance/layouts/layouts.go`.

From [.agents/rules/01-default-to-pkg-app-pkg-screen-pkg.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/01-default-to-pkg-app-pkg-screen-pkg.md).
