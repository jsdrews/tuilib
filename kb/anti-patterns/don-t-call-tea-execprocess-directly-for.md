---
type: Anti-pattern
title: Don't call `tea.ExecProcess` directly for subprocesses
description: Don't call `tea.ExecProcess` directly for subprocesses.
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

# Don't call `tea.ExecProcess` directly for subprocesses

**Don't call `tea.ExecProcess` directly for subprocesses.** Use
`runner.Run(*exec.Cmd)` — it sets `Stdin/Stdout/Stderr` + `LINES`/
`COLUMNS` and returns a typed `runner.Result` your `Update` can match
on. Bypassing it loses those defenses and the consistent result type.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
