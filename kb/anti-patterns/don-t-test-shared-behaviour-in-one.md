---
type: Anti-pattern
title: Don't test shared behaviour in one component's package
description: Don't test shared behaviour in one component's package.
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

# Don't test shared behaviour in one component's package

**Don't test shared behaviour in one component's package.** If
something must hold for every filterable component, assert it once in
`internal/componenttest` and run it across all of them. Testing the
component you just edited proves only that you edited it: the
click-to-blur behaviour was hand-written for `pkg/list`, rolled out to
the other five by a script that omitted it, and covered by a test that
lived in `pkg/list` — so five components shipped broken and the suite
stayed green.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
