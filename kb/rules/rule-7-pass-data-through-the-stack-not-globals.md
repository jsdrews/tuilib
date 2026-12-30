---
type: Library Rule
title: 'Rule 7: Pass data through the stack, not globals'
description: Pass data through the stack, not globals
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-07-pass-data-through-the-stack-not-globals-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/07-pass-data-through-the-stack-not-globals.md
  title: 'tuilib: .agents/rules/07-pass-data-through-the-stack-not-globals.md @ v0.49.0'
---

# Rule 7: Pass data through the stack, not globals

Parent → child: construct
the child with what it needs (`screen.Push(newDetail(city, s.t))`).
Child → parent: `screen.Pop(result)`. The newly-active parent receives
the value in `OnEnter(result any)` — that's where you rebuild UI that
depends on it. On the initial push `OnEnter` fires with `nil`.

From [.agents/rules/07-pass-data-through-the-stack-not-globals.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/07-pass-data-through-the-stack-not-globals.md).
