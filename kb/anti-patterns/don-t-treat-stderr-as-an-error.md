---
type: Anti-pattern
title: Don't treat stderr as an error level
description: Don't treat stderr as an error level.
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

# Don't treat stderr as an error level

**Don't treat stderr as an error level.** Plenty of well-behaved tools
write progress there (`go build`, `git`, `curl`), so mapping stderr onto
`LevelError` leaves the console badge permanently red and the tint stops
meaning anything. Severity comes from the run's exit status;
`Record.Stderr` carries the stream distinction on its own.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
