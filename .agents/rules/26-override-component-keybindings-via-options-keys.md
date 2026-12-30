# Rule 26: Override component keybindings via `Options.Keys`

Every
interactive component (`list`, `table`, `logview`, `tree`,
`inspector`) exposes a `Keys` struct as `Options.Keys` plus a
`DefaultKeys()` builder. Each binding carries both `WithKeys(...)`
(dispatch) and `WithHelp(label, desc)` (hint text) so `Update` and
`Help()` read from the same source — a custom binding propagates to
the hint strip without restating anything. `theme.<Component>()`
pre-populates `Options.Keys` with `DefaultKeys()`, so users who
don't care get the stock bindings for free; users who do override
individual fields on the returned options before passing to `New`,
and any zero-valued bindings fall back to defaults via an internal
`fillDefaults` field-by-field merge. Horizontal scroll lives on the
embedded `pane.Keys` field at `Options.Keys.Pane` — mutate it to
rebind `←/h/→/l/0/$` without touching the rest. Per-screen tweaks
(one app's vim-only users get `dd` for delete) belong here; future
user-level config will route through the same struct via
`pkg/config`. Don't add a parallel package-level `var keys` — every
binding the component dispatches against must live in its `Keys`
struct. Mouse settings are the exception and deliberately do *not*
live here: the double-click threshold is a per-machine preference,
so it sits on `config.Config` (`double_click_ms`) with an
`app.Options.DoubleClickInterval` override, and no component carries
mouse configuration at all (rule 28).
