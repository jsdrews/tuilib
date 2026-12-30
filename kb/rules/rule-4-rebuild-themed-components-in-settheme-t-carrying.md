---
type: Library Rule
title: 'Rule 4: Rebuild themed components in `SetTheme(t)`, carrying state with `State` / `Restore`'
description: Rebuild themed components in `SetTheme(t)`, carrying state with `State` / `Restore`
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-04-rebuild-themed-components-in-settheme-t-carrying-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/04-rebuild-themed-components-in-settheme-t-carrying.md
  title: 'tuilib: .agents/rules/04-rebuild-themed-components-in-settheme-t-carrying.md @ v0.50.0'
---

# Rule 4: Rebuild themed components in `SetTheme(t)`, carrying state with `State` / `Restore`

Every stateful component — `list`, `table`,
`tree`, `inspector`, `logview`, `textview`, `eventlog`, `menu`,
`filter`, `input`, `toggle`, `form` — snapshots what the user and the data did to it,
and puts it back onto one built from new Options:

```go
func (s *Screen) SetTheme(t theme.Theme) {
    st := s.list.State()
    opts := t.List()
    opts.Title = "Cities"
    s.list = list.New(opts)
    s.list.Restore(st)
}
```

`State` is opaque and covers everything the component holds that
Options doesn't set: items or rows, cursor and scroll, filter or
query, sort (a staged one too), marks, row activity, open branches,
follow, loading, and remote state (the answered query, a failure).
`Restore` replays it in the order that keeps each part valid — rows
before the filter over them, marks after the rows they mark, the
cursor last — which is the part hand-written restores got wrong.
Don't restore field by field with the individual setters: that list
grows every time a component gains state, and the examples had
cursors restored before sorts and filters, lost tree expansion, and a
log that dropped its lines on every swap. A State taken from a
component never built (the first `SetTheme`, before anything exists)
restores nothing, so the same two lines work from the constructor.
A view bound with `pkg/remote` is `Restyle(opts)`, which does this
inside. The app shell calls `SetTheme` on the current screen during
theme swaps. Under the app shell you do *not* need a resize handler —
layout takes care of it.

From [.agents/rules/04-rebuild-themed-components-in-settheme-t-carrying.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/04-rebuild-themed-components-in-settheme-t-carrying.md).
