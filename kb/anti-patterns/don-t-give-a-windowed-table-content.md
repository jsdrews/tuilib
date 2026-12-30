---
type: Anti-pattern
title: Don't give a windowed table content-auto column widths
description: Don't give a windowed table content-auto column widths.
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

# Don't give a windowed table content-auto column widths

**Don't give a windowed table content-auto column widths.** Widths are
computed from the resident window, so every swap reflows the columns
under the user. Use fixed `Width` or `Flex` when the rows are paged in.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
