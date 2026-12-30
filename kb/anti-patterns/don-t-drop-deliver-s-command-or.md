---
type: Anti-pattern
title: Don't drop `Deliver`'s command, or fetch outside `Query.Ctx`
description: Don't drop `Deliver`'s command, or fetch outside `Query.Ctx`.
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

# Don't drop `Deliver`'s command, or fetch outside `Query.Ctx`

**Don't drop `Deliver`'s command, or fetch outside `Query.Ctx`.** The
command is the query history and the follow-up request after a first
answer; the context is what cancels a superseded request on the wire.
Without either the screen still works, which is why it is easy to miss:
the console stays silent and the server keeps answering requests nobody
is waiting for.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/anti-patterns.md).
