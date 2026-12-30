---
type: Anti-pattern
title: Don't scroll a cursor-owning component by moving its viewport
description: Don't scroll a cursor-owning component by moving its viewport.
tags:
- anti-pattern
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-anti-patterns-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md
  title: 'tuilib: .agents/rules/anti-patterns.md @ v0.50.0'
---

# Don't scroll a cursor-owning component by moving its viewport

**Don't scroll a cursor-owning component by moving its viewport.**
`refresh` re-asserts "the cursor is visible" and `layout.Sized` calls
`SetRect` — hence `refresh` — on every render, so a viewport moved on
its own is undone one frame later and the view snaps back to wherever
the cursor still was. Move the cursor as well: `list`, `table`, `tree`
and `inspector` all expose `scrollTo(row)`, which sets the cursor *and*
the window start so the next frame's cursor-visible pass is a no-op.
The wheel already worked this way (rule 25); the scrollbar had to
follow.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
