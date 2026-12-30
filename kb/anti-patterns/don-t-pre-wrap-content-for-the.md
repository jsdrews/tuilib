---
type: Anti-pattern
title: Don't pre-wrap content for the pane
description: Don't pre-wrap content for the pane.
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

# Don't pre-wrap content for the pane

**Don't pre-wrap content for the pane.** Pane already truncates lines
to its inner width (so terminal wrap can't break row counting) and
offers horizontal scroll. Pre-wrapping with `wordwrap.WrapString` or
manual `\n` insertion just makes content harder to read at narrow
widths. Pre-wrap only when the content is genuinely paragraph prose.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
