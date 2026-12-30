---
type: Anti-pattern
title: Don't animate a row by re-pushing the rows
description: Don't animate a row by re-pushing the rows.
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

# Don't animate a row by re-pushing the rows

**Don't animate a row by re-pushing the rows.** A screen that owns a
`spinner.Model` and calls `SetKeyedRows` on every tick is fighting whatever
else writes those rows — usually a `pkg/poll` refresh two seconds away — and
whichever ran last wins. `pkg/activity` is an overlay on render: the rows are
pushed when the data changes, and the component animates on top of them.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
