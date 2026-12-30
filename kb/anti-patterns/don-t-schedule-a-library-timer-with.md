---
type: Anti-pattern
title: Don't schedule a library timer with `tea.Tick`
description: Don't schedule a library timer with `tea.Tick`.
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

# Don't schedule a library timer with `tea.Tick`

**Don't schedule a library timer with `tea.Tick`.** It starts its timer
when the command is *created*, so running the same command twice blocks
forever — which is exactly what a test helper that re-runs a batch does.
Library code schedules through `internal/tick.After`, which starts the
wait when the command runs. Tests call `tick.Instant(t)` so debounces,
settles, polls and spinner frames cost nothing, and run commands with
`internal/cmdtest.Run`, which drops timers from other libraries (bubbles'
cursor blink) instead of waiting them out. The eventlog suite went from
21s to 1s on exactly this.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
