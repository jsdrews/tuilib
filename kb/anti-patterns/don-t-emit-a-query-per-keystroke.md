---
type: Anti-pattern
title: Don't emit a query per keystroke
description: Don't emit a query per keystroke.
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

# Don't emit a query per keystroke

**Don't emit a query per keystroke.** A remote filter that fires on
every character is a request storm, and the responses race — the reply
to `eu` can land after the reply to `euro`. `pkg/table` reports on
commit, and a screen driving its own filter should debounce or wait
for enter rather than reacting to every `Value()` change.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
