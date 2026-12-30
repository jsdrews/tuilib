---
type: Anti-pattern
title: Don't use the statusbar as a log
description: Don't use the statusbar as a log.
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

# Don't use the statusbar as a log

**Don't use the statusbar as a log.** Its center slot is one truncated
line and it is wiped by the next `tea.KeyMsg`. If the user might want to
read it twice, it belongs in `pkg/output` — `app.ErrorDetail` for a
summary plus a body, `app.ErrorOf` for a `%w` chain. Cramming a stack
trace into `app.Error` produces exactly the sliver-of-footer problem the
console exists to fix.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
