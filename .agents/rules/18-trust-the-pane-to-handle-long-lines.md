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
