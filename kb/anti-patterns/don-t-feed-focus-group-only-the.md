---
type: Anti-pattern
title: Don't feed `focus.Group` only the keys it cycles on
description: Don't feed `focus.Group` only the keys it cycles on.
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

# Don't feed `focus.Group` only the keys it cycles on

**Don't feed `focus.Group` only the keys it cycles on.** It needs
*every* message (rule 27), because click-to-focus works by a
`focus.RequestMsg` the clicked component sends back — a screen that
calls `Group.Update` inside its tab branch alone silently drops those.
The symptom is nasty: the clicked pane lights up, because the component
sets its own border directly, while every keystroke keeps going to the
pane focus never left. Typing into a filter and watching the characters
appear in a different pane is what this looks like.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
