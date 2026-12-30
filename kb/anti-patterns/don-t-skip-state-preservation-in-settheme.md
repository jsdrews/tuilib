---
type: Anti-pattern
title: Don't skip state preservation in `SetTheme`
description: Don't skip state preservation in `SetTheme`.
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

# Don't skip state preservation in `SetTheme`

**Don't skip state preservation in `SetTheme`.** Take `State()` before
the rebuild and `Restore` it after (rule 4); forgetting it resets the
user's cursor, filter, marks and loaded data on every theme swap.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
