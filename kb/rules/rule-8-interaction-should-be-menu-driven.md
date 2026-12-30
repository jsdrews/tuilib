---
type: Library Rule
title: 'Rule 8: Interaction should be menu-driven'
description: Interaction should be menu-driven
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-08-interaction-should-be-menu-driven-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/08-interaction-should-be-menu-driven.md
  title: 'tuilib: .agents/rules/08-interaction-should-be-menu-driven.md @ v0.50.0'
---

# Rule 8: Interaction should be menu-driven

Prefer lists + enter over letter
shortcuts for per-screen actions (`d` delete, `r` run, etc.). Reserve
single-letter keys for app-wide affordances (`q`, `t`, `/`, `?`,
`esc`). `?` opens the app shell's key overlay (see the help entry
under "Where to learn more"). This keeps `Help()` honest and avoids
shortcut collisions across screens.

From [.agents/rules/08-interaction-should-be-menu-driven.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/08-interaction-should-be-menu-driven.md).
