---
type: Anti-pattern
title: Don't write per-component reset codes
description: Don't write per-component reset codes.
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

# Don't write per-component reset codes

**Don't write per-component reset codes.** If bar colors drift between
embedded segments, the fix is usually "make sure every embedded style
sets the same `Background()`," not a manual `\x1b[0m`.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
