---
type: Anti-pattern
title: Don't hand-roll a focus index
description: Don't hand-roll a focus index.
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

# Don't hand-roll a focus index

**Don't hand-roll a focus index.** `focus.Group` (rule 27) owns
cycling, the blur-all-focus-one dance, click-to-focus grants, and
`IsCapturingKeys` delegation. An int plus an `applyFocus` helper gets
the first of those right and silently misses the rest — most visibly,
a clicked component has no way to tell the screen it wants focus.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
