---
type: Anti-pattern
title: Don't route mouse events to the focused component only
description: Don't route mouse events to the focused component only.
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

# Don't route mouse events to the focused component only

**Don't route mouse events to the focused component only.** Keys go to
the focused one; mouse goes to *all* of them (rule 6). This is the
single easiest thing to get wrong when writing a screen, because the
keyboard version is right there and looks symmetric — it was wrong in
three shipped examples after the rule was already written down. The
symptom is misleading: the component under the pointer never receives
the press, so it can't take focus or release its filter, and it reads
as a broken component rather than a routing mistake. Documentation did
not prevent this; `internal/componenttest/screenrouting_test.go` does,
by driving real screens and asserting a press somewhere lands.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
