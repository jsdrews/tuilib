---
type: Anti-pattern
title: Don't pick the wrong mode for a verb
description: Don't pick the wrong mode for a verb.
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

# Don't pick the wrong mode for a verb

**Don't pick the wrong mode for a verb.** A blocking request dispatched as
`activity.Observed` stops spinning at the first poll, which still reads the
pre-request status; a fire-and-forget POST dispatched as `activity.Held`
stops the instant the 202 lands. Ask who knows when the work ends (rule 33).

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
