# Rule 22: For yes/no modals, use `pkg/confirm`

A `confirm.Model` renders a
bordered titled pane with two buttons and resolves via
`confirm.ConfirmedMsg` / `confirm.CancelledMsg` posted as `tea.Cmd`s.
The parent screen owns show/hide state, gates `IsCapturingKeys()`
while the modal is up, and matches the result messages in its own
`Update` to dismiss + act. The modal sits in a `ZStack` overlay on
top of the base layout via `layout.Center(w, h, layout.Sized(&m))`.
Default `Initial` is `false` (the cancel side starts highlighted),
which matches the safer choice for destructive actions. While the
modal is up, forward every `tea.Msg` to it; while down, don't.
Compose the modal's `Help()` into the host's `Help()` only while
the modal is up so the hint strip reflects the active context.
Don't roll your own ZStack + toggle + key-routing — it re-implements
what `pkg/confirm` already gets right (selection movement, y/n/esc
shortcuts, theme-aware styling).
