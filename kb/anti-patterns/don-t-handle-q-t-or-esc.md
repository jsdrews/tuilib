---
type: Anti-pattern
title: Don't handle `q`, `t`, or esc-pop inside a screen
description: Don't handle `q`, `t`, or esc-pop inside a screen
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

# Don't handle `q`, `t`, or esc-pop inside a screen

**Don't handle `q`, `t`, or esc-pop inside a screen** when running under
`pkg/app`. The shell routes those. Return them from `Help()` so they
appear in the hints, but don't re-implement them.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
