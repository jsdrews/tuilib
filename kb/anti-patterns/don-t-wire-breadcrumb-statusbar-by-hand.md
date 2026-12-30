---
type: Anti-pattern
title: Don't wire breadcrumb + statusbar by hand when you can use `pkg/app`
description: Don't wire breadcrumb + statusbar by hand when you can use `pkg/app`.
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

# Don't wire breadcrumb + statusbar by hand when you can use `pkg/app`

**Don't wire breadcrumb + statusbar by hand when you can use `pkg/app`.**
The shell owns them, including theme-swap rebuilds and re-placing them
on resize. It also owns mouse: enabling reporting, resolving double
clicks, and routing clicks on its own chrome (crumbs, the `? help`
affordance). The only reason to skip it is if you need something the
shell's shape doesn't support.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
