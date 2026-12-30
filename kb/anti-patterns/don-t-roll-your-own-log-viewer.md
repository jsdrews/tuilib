---
type: Anti-pattern
title: Don't roll your own log viewer
description: Don't roll your own log viewer.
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

# Don't roll your own log viewer

**Don't roll your own log viewer.** Use `pkg/logview` for any append-
mostly text stream that needs search / jump / filter / auto-follow.
Wrapping `viewport.Model` directly skips the search highlight, current-
line indicator, and `MaxLines` cap that logview already gets right.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
