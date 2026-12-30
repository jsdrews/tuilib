---
type: Anti-pattern
title: Don't set `Width`/`Height` on a component you're wrapping in `layout.Sized`
description: Don't set `Width`/`Height` on a component you're wrapping in `layout.Sized`.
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

# Don't set `Width`/`Height` on a component you're wrapping in `layout.Sized`

**Don't set `Width`/`Height` on a component you're wrapping in
`layout.Sized`.** The engine will overwrite it — passing literal sizes
just misleads the reader.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
