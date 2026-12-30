---
type: Anti-pattern
title: Don't call `SetLoading` or `SetCursor(0)` in a remote loop
description: Don't call `SetLoading` or `SetCursor(0)` in a remote loop.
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

# Don't call `SetLoading` or `SetCursor(0)` in a remote loop

**Don't call `SetLoading` or `SetCursor(0)` in a remote loop.** The
table decides both from the committed and answered queries: Loading
only before the first answer, stale rows after that, and the cursor to
the top when the new answer lands. A screen that blanks the body on
every commit brings back exactly the wait-in-front-of-a-spinner it
exists to remove, and resetting the cursor at commit throws the user
off the stale rows they were reading.

From [.agents/rules/anti-patterns.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/anti-patterns.md).
