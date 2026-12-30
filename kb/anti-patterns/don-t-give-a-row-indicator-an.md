---
type: Anti-pattern
title: Don't give a row indicator an outcome glyph
description: Don't give a row indicator an outcome glyph.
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

# Don't give a row indicator an outcome glyph

**Don't give a row indicator an outcome glyph.** When `running` becomes
`failed` the cell goes back to rendering the row's own value, which already
says `failed` in the app's own colours. A `✗` over the top of it is the
library restating the data less precisely than the data states itself, in a
vocabulary the app didn't choose.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
