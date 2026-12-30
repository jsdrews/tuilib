---
type: Anti-pattern
title: Don't instantiate `textinput.New()` directly
description: Don't instantiate `textinput.New()` directly.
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

# Don't instantiate `textinput.New()` directly

**Don't instantiate `textinput.New()` directly.** Use `input.Model` for a
bare bordered text field, `filter.Model` for the "/-to-focus, enter-commits"
pattern, or `list.Model` with `Filterable=true` for a filtered list.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
