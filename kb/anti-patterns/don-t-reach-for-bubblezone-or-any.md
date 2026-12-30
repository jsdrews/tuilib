---
type: Anti-pattern
title: Don't reach for bubblezone or any marker-injection scheme
description: Don't reach for bubblezone or any marker-injection scheme.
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

# Don't reach for bubblezone or any marker-injection scheme

**Don't reach for bubblezone or any marker-injection scheme.** Markers
encode position *inside the rendered string*, and this library rewrites
strings freely — `pane` truncates with `ansi.Cut`, `table` cuts cells,
`ZStack` splices three fragments per row. `layout` already computes
every rect; use it (rule 28). ZStack in particular duplicates any
escape it carries across the splice, so a marked region on a row
crossed by a modal registers twice and the wrong copy wins.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
