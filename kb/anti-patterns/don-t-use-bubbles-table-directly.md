---
type: Anti-pattern
title: Don't use `bubbles/table` directly
description: Don't use `bubbles/table` directly.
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

# Don't use `bubbles/table` directly

**Don't use `bubbles/table` directly.** Use `pkg/table` — it owns the
pane, has ANSI-aware cell truncation (so `Column.Width` is the visible
width, no escape-byte padding), pins the header at line 0 while still
scrolling horizontally with the body, and mirrors `pkg/list`'s
ergonomics (cursor, filterable, `g`/`G`/`ctrl+u/d` nav, `SetLoading`,
`SetTheme`-friendly setters). See `examples/workbench`.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
