---
type: Anti-pattern
title: Don't assume a one-cell border
description: Don't assume a one-cell border.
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

# Don't assume a one-cell border

**Don't assume a one-cell border.** A filled surface's edge is deeper
(Elevated takes a row above and two below, for its text row and shadow),
so `width-2`, `Y+1` and `height-2` put content in the wrong place and
clicks on the wrong row under every surface but Outlined. Ask the pane:
`ContentRect()` for the content, `InnerRect()` for the header row,
`Insets()` for the edge on each side.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
