# Rule 1: Default to `pkg/app` + `pkg/screen` + `pkg/layout`

A tuilib TUI is a
root `screen.Screen` handed to `app.New(app.Options{...})`. The shell
owns breadcrumb + statusbar + theme cycling + global-key routing +
auto-esc-pop. Your screen declares a `layout.Node` tree in `Layout()`
and handles its own state in `Update`. Only drop to a bare
`tea.Model` + manual layout when you genuinely need something outside
the shell's shape (rare). See `examples/navigation/stack/stack.go` and
`examples/appearance/layouts/layouts.go`.
