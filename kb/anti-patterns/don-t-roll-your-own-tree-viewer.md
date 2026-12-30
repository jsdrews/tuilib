---
type: Anti-pattern
title: Don't roll your own tree viewer
description: Don't roll your own tree viewer.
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

# Don't roll your own tree viewer

**Don't roll your own tree viewer.** Use `pkg/tree` for any
hierarchical data the user needs to expand/collapse and search. Provide
a `Node` (Label + Children) over your own data shape — don't force
tuilib's structs into your domain model. Pre-flattening into a list +
manual indentation strings re-implements expand/collapse + filter-with-
ancestors badly.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
