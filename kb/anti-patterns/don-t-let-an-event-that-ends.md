---
type: Anti-pattern
title: Don't let an event that ends a gesture report a position
description: Don't let an event that ends a gesture report a position.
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

# Don't let an event that ends a gesture report a position

**Don't let an event that ends a gesture report a position.** A mouse
release finishes a scrollbar drag; it does not move anything.
`pane.HandleScrollbar` returns the *current* offset on release rather
than zero, because a caller that scrolls to the reported row would
slam back to the top the instant the button came up.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
