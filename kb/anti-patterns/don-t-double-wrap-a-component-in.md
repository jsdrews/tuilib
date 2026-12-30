---
type: Anti-pattern
title: Don't double-wrap a component in another `pane.Pane`
description: Don't double-wrap a component in another `pane.Pane`.
tags:
- anti-pattern
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-anti-patterns-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md
  title: 'tuilib: .agents/rules/anti-patterns.md @ v0.49.0'
---

# Don't double-wrap a component in another `pane.Pane`

**Don't double-wrap a component in another `pane.Pane`.** Every
interactive component already owns one. If you find yourself writing
`pane.New(…).SetContent(list.View())`, set the component's `Title` instead
and place it directly via `layout.Sized(&c)`.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
