---
type: Anti-pattern
title: Don't forget the `OutputClosed` guard in `OnEnter`
description: Don't forget the `OutputClosed` guard in `OnEnter`.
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

# Don't forget the `OutputClosed` guard in `OnEnter`

**Don't forget the `OutputClosed` guard in `OnEnter`.** A screen that
fetches on activation will silently refetch every time the user glances
at the console, because `screen.Pop` fires `OnEnter` either way and
nothing else distinguishes the two. It is one branch (rule 14) and the
symptom — an invisible, possibly slow, possibly billable refresh — is
the kind you find in a bill rather than in a test.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
