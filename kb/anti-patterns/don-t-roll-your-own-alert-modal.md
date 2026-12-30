---
type: Anti-pattern
title: Don't roll your own alert modal
description: Don't roll your own alert modal.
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

# Don't roll your own alert modal

**Don't roll your own alert modal.** `pkg/alert` covers the
acknowledgement case (single OK button, `DismissedMsg`); use it for
blocking errors and notices. For passive feedback prefer
`app.Info` / `app.Error` (rule 20) — modals break flow, statusbar
doesn't.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
