---
type: Anti-pattern
title: Don't compute a component's scroll window in two places
description: Don't compute a component's scroll window in two places.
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

# Don't compute a component's scroll window in two places

**Don't compute a component's scroll window in two places.** If
rendering derives the visible range one way and hit-testing derives it
another, a click resolves to a different row than the one under the
pointer — and it only shows up once the content is long enough to
scroll. Extract the decision (`viewStart()`, `elideStart()`) and call
it from both.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
