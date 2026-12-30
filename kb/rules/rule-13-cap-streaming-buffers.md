---
type: Library Rule
title: 'Rule 13: Cap streaming buffers'
description: Cap streaming buffers
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-13-cap-streaming-buffers-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/13-cap-streaming-buffers.md
  title: 'tuilib: .agents/rules/13-cap-streaming-buffers.md @ v0.50.0'
---

# Rule 13: Cap streaming buffers

Components that accept open-ended input
(`pkg/logview`) apply a default `MaxLines` cap so an unbounded
producer can't grow memory without limit. When wiring up a streaming
component, decide on an explicit cap if the default isn't right;
only set `-1` (unbounded) when the producer is itself bounded.

From [.agents/rules/13-cap-streaming-buffers.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/13-cap-streaming-buffers.md).
