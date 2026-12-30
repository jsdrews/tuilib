---
type: Anti-pattern
title: Don't offer marking on anonymous rows
description: Don't offer marking on anonymous rows.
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

# Don't offer marking on anonymous rows

**Don't offer marking on anonymous rows.** `Options.Markable` with
`SetRows` / `SetItems` renders a gutter the user can click and a `space`
binding that does nothing, because marks need keys. Either key the data
(`SetKeyedRows` / `SetKeyedItems`) or leave `Markable` off — a visible
affordance that silently no-ops reads as a broken component.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
