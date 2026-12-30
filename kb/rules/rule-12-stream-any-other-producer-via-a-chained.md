---
type: Library Rule
title: 'Rule 12: Stream any other producer via a chained `tea.Cmd`'
description: Stream any other producer via a chained `tea.Cmd`
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-12-stream-any-other-producer-via-a-chained-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/12-stream-any-other-producer-via-a-chained.md
  title: 'tuilib: .agents/rules/12-stream-any-other-producer-via-a-chained.md @ v0.49.0'
---

# Rule 12: Stream any other producer via a chained `tea.Cmd`

For a
subprocess this is `runner.Capture`'s job and you should not write it
yourself (rule 15). For everything else that arrives over time — an
SSE response, a tailed file, a websocket — the shape is the same:
spawn one goroutine that owns the source and pushes into a channel,
then have a `tea.Cmd` read *one* item and post it as a message; on
receipt, `Update` appends and re-dispatches the read. EOF posts a
done message. No goroutine touches the model directly — every
mutation flows through `Update`, which is what keeps the value
receiver honest. `pkg/runner`'s `stream` is that pattern if you want
a reference implementation.

From [.agents/rules/12-stream-any-other-producer-via-a-chained.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/12-stream-any-other-producer-via-a-chained.md).
