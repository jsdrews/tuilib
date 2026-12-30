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
