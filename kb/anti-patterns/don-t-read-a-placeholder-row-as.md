---
type: Anti-pattern
title: Don't read a placeholder row as data
description: Don't read a placeholder row as data.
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

# Don't read a placeholder row as data

**Don't read a placeholder row as data.** Under `SetWindow`, `Selected`
returns `ok=false` for an index the window doesn't hold, and
double-click emits no `ActivatedMsg` there — check the bool rather than
indexing the row, or a drilldown will happily open `·`. `RowFocusedMsg`
reports `Empty` for the same reason: nothing is focused until the row
actually arrives.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
