---
type: Anti-pattern
title: Don't write `m.h - 2` / `m.h - 5` math inside a screen's `Layout()`
description: Don't write `m.h - 2` / `m.h - 5` math inside a screen's `Layout()`.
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

# Don't write `m.h - 2` / `m.h - 5` math inside a screen's `Layout()`

**Don't write `m.h - 2` / `m.h - 5` math inside a screen's `Layout()`.**
Use `Fixed`/`Flex` siblings. The body gets whatever's left; it doesn't
need to know about sibling sizes.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
