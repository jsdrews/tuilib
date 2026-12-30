---
type: Anti-pattern
title: Don't roll your own confirm modal
description: Don't roll your own confirm modal.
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

# Don't roll your own confirm modal

**Don't roll your own confirm modal.** `pkg/confirm` already handles
selection movement, y/n/esc shortcuts, message-driven results, and
theme-aware styling. Hand-rolling a `pane.Pane` + `toggle.Model` +
ZStack tree skips theme swap robustness and the typed result messages
the rest of the codebase expects.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
