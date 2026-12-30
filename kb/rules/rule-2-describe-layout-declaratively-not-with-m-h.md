---
type: Library Rule
title: 'Rule 2: Describe layout declaratively, not with `m.h - N` math'
description: Describe layout declaratively, not with `m.h - N` math
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-02-describe-layout-declaratively-not-with-m-h-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/02-describe-layout-declaratively-not-with-m-h.md
  title: 'tuilib: .agents/rules/02-describe-layout-declaratively-not-with-m-h.md @ v0.50.0'
---

# Rule 2: Describe layout declaratively, not with `m.h - N` math

Compose
`layout.VStack` / `HStack` / `ZStack` + `Fixed(n, …)` / `Flex(weight, …)`
and wrap components via `layout.Sized(&c)` or `layout.Bar(&c)` —
both take anything with `SetRect(geom.Rect)`, which every component
satisfies. (`Bar` is `Sized`; the name just documents that a bar
belongs in a `Fixed(1, …)` slot.) Never write `height - 2` to leave
room for a bar — put the bar in a `Fixed(1, …)` sibling.

A rect carries absolute position as well as size, which is what lets
components answer mouse events without any marker injection — see
rule 28.

From [.agents/rules/02-describe-layout-declaratively-not-with-m-h.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/02-describe-layout-declaratively-not-with-m-h.md).
