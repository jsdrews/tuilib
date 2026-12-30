---
type: Anti-pattern
title: Don't paginate by swapping `SetRows` per page
description: Don't paginate by swapping `SetRows` per page.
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

# Don't paginate by swapping `SetRows` per page

**Don't paginate by swapping `SetRows` per page.** That is a page
control bolted onto a component that already scrolls: two navigation
models, `n`/`p` colliding with keys rule 25 reserves, and a cursor that
resets to the top on every page. `SetWindow` makes scrolling *be* the
pagination — the wire protocol stays offset/limit, but the user just
scrolls and windows arrive under them. Discrete pages are the special
case (a window that never prefetches), not the default.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
