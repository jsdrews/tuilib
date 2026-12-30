---
type: Anti-pattern
title: Force a colour profile in any test that asserts on styling
description: Force a colour profile in any test that asserts on styling.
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

# Force a colour profile in any test that asserts on styling

**Force a colour profile in any test that asserts on styling.**
Without a TTY lipgloss falls back to the Ascii profile and strips every
style, so a render comparison silently passes no matter what the code
does. `lipgloss.SetColorProfile(termenv.TrueColor)` in TestMain.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
