---
type: Anti-pattern
title: Don't build the indicator into the row cells
description: Don't build the indicator into the row cells.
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

# Don't build the indicator into the row cells

**Don't build the indicator into the row cells.** Substituting it in place
means the next observation runs the predicate against the spinner instead of
the status — the one way this feature can feed back into its own input.
`withActivity` copies before writing for exactly this reason; anything that
decorates rows on the way into `SetKeyedRows` reintroduces it.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
