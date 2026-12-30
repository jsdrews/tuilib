---
type: Anti-pattern
title: Don't branch on `Marks()` vs. the cursor by hand
description: Don't branch on `Marks()` vs.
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

# Don't branch on `Marks()` vs. the cursor by hand

**Don't branch on `Marks()` vs. the cursor by hand.** Writing
`if ks := t.Marks(); len(ks) > 0 { … } else { … }` at every call site is
easy to get right once and easy to forget the second time, and what a
forgotten branch does is act on one row when the user marked six.
`Selection()` is that branch, already written. Reach for `Marks()` only
when you specifically need "marked, and not the cursor fallback".

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
