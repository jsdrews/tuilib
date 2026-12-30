---
type: Anti-pattern
title: Don't use `pkg/logview` for static text
description: Don't use `pkg/logview` for static text.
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

# Don't use `pkg/logview` for static text

**Don't use `pkg/logview` for static text.** Reach for `pkg/textview`
when the payload is a document rather than a stream — a rendered
README, a diff, a kubectl describe, an API response body. textview
drops logview's streaming machinery (follow / filter mode / MaxLines)
and keeps only what read-static-text needs: scroll + search + wrap
toggle. `SetContent(s)` replaces the buffer and resets scroll to the
top. Same key vocabulary (`/` search, `n`/`N` step, `g`/`G` bounds,
`w` toggles wrap) so users don't relearn per component.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
