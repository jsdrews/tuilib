---
type: Anti-pattern
title: Don't leave a streaming buffer uncapped
description: Don't leave a streaming buffer uncapped.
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

# Don't leave a streaming buffer uncapped

**Don't leave a streaming buffer uncapped.** `pkg/logview` defaults to
`DefaultMaxLines = 10000`. Override only when you have a real reason —
passing `-1` opts out of the cap entirely and makes the buffer grow
with the stream.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
