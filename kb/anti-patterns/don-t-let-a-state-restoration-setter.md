---
type: Anti-pattern
title: Don't let a state-restoration setter look like a user action
description: Don't let a state-restoration setter look like a user action.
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

# Don't let a state-restoration setter look like a user action

**Don't let a state-restoration setter look like a user action.**
`SetSort` / `SetValue` exist so a `SetTheme` rebuild can replay state
onto a fresh model (rule 4); if they emitted `QueryChangedMsg` every
theme swap would refetch. They adopt their new state silently — call
`Query()` yourself when you set a filter or sort programmatically and
do want it fetched.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
