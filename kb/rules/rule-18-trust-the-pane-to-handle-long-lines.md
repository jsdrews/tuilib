---
type: Library Rule
title: 'Rule 18: Trust the pane to handle long lines'
description: Trust the pane to handle long lines
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-18-trust-the-pane-to-handle-long-lines-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/18-trust-the-pane-to-handle-long-lines.md
  title: 'tuilib: .agents/rules/18-trust-the-pane-to-handle-long-lines.md @ v0.49.0'
---

# Rule 18: Trust the pane to handle long lines

`pane.Pane` truncates each
line to the inner width on `SetContent` (ANSI-aware via
`x/ansi.Cut`) and exposes left/right (and `h`/`l`) for horizontal
scroll, with an optional thin scrollbar via `Options.HScrollbar`.
Don't pre-wrap with newlines or `wordwrap.WrapString` to avoid
terminal-wrap glitches — the pane already prevents that. Pre-wrap
only when you specifically want soft-wrapping (prose paragraphs);
otherwise let truncation + horizontal scroll do the work.
`theme.Logview()` enables `HScrollbar` by default since long log
lines are common.

From [.agents/rules/18-trust-the-pane-to-handle-long-lines.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/18-trust-the-pane-to-handle-long-lines.md).
