---
type: Library Rule
title: 'Rule 3: Always start from a `theme` builder'
description: Always start from a `theme` builder
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-03-always-start-from-a-theme-builder-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/03-always-start-from-a-theme-builder.md
  title: 'tuilib: .agents/rules/03-always-start-from-a-theme-builder.md @ v0.50.0'
---

# Rule 3: Always start from a `theme` builder

Every component has a
`th.Component()` method on `Theme` that returns a pre-styled `Options`.
Set the task-specific fields (`Title`, data, `Filterable`, …) and pass
it to `component.New()`. Don't set colors inline unless you're
deliberately overriding one. Don't set `Width`/`Height` on components
you're going to hand to `layout.Sized` — the layout engine sizes them.

From [.agents/rules/03-always-start-from-a-theme-builder.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/03-always-start-from-a-theme-builder.md).
