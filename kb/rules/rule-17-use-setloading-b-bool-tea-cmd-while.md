---
type: Library Rule
title: 'Rule 17: Use `SetLoading(b bool) tea.Cmd` while data is in flight'
description: Use `SetLoading(b bool) tea.Cmd` while data is in flight
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-17-use-setloading-b-bool-tea-cmd-while-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/17-use-setloading-b-bool-tea-cmd-while.md
  title: 'tuilib: .agents/rules/17-use-setloading-b-bool-tea-cmd-while.md @ v0.49.0'
---

# Rule 17: Use `SetLoading(b bool) tea.Cmd` while data is in flight

Any
component that owns a pane (`list`, `logview`, `tree`, …) inherits a
loading state from `pane.Pane`. Calling `SetLoading(true)` returns a
`tea.Cmd` you must batch into your screen's command stream — that's
the spinner's first tick. The pane then renders a centered spinner
(with optional `LoadingLabel`) in place of the body. On the fetched
message, push the data into the component (`SetItems`/`AppendLines`/
`SetRoot`) and call `SetLoading(false)`. Reset stale data before
`SetLoading(true)` on refetch so the spinner replaces the previous
result instead of overlaying it. Theme builders set `SpinnerStyle`
from `Theme.Accent`; override only when you need a different color.
See `examples/liveops`.

From [.agents/rules/17-use-setloading-b-bool-tea-cmd-while.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/17-use-setloading-b-bool-tea-cmd-while.md).
