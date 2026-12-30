---
type: Library Rule
title: 'Rule 21: For tabbed sub-screens, use `pkg/tab`'
description: For tabbed sub-screens, use `pkg/tab`
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-21-for-tabbed-sub-screens-use-pkg-tab-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/21-for-tabbed-sub-screens-use-pkg-tab.md
  title: 'tuilib: .agents/rules/21-for-tabbed-sub-screens-use-pkg-tab.md @ v0.50.0'
---

# Rule 21: For tabbed sub-screens, use `pkg/tab`

A `tab.Model` hosts multiple
`screen.Screen` bodies behind a one-row strip and lives entirely inside
one host screen — it never touches the screen stack. The host forwards
`Update` / `OnEnter` / `IsCapturingKeys` / `SetTheme` / `Help` to
`tabs`, and surfaces the active tab in its breadcrumb via
`Title() { return "Host › " + s.tabs.ActiveLabel() }`. Hold pointers to
each body on the host (not just inside `tab.Model`) so theme rebuilds
can reuse them and preserve cursors / queries / counters. Tab-switch
keys default to `shift+left` / `shift+right` + `1`–`9`; do **not**
rebind to `tab` / `shift+tab` — those are reserved across the library
for inner pane focus cycling. While the active body is capturing keys
the digits go to it (a text field must take them), but `shift+←/→`
still switch: no field uses them, and a tab whose field takes focus on
arrival — a form — would otherwise trap the keyboard. If a tab body pushes a child screen via
`screen.Push`, the cmd bubbles up through the host into the app stack
and the host (with its tab pane intact) is preserved underneath. When
that child later pops with a value, the host's `OnEnter(result)` should
forward to `tabs.OnEnterActive(result)` so the body that initiated the
push receives it (rather than a sibling tab).

Message routing inside `tab.Model`: `tea.KeyMsg` and `mouse.Msg` go to
the active body only (otherwise `/` filters, `j/k` cursors, etc. race
across hidden tabs — and a click would be claimed by a hidden body
still holding the rect it had when last drawn); everything else
(timers, async fetch results, custom messages) fans out to every body
so a `tea.Tick` re-arm in an inactive tab keeps streaming. See
`examples/navigation/tabs`, where the Logs tab keeps appending lines while
you're on the Cities or Counter tab.

Clicking a label in the strip switches to that tab. The strip's own
row is never part of the body, so this can't compete with whatever
the active body draws.

Strip position is configurable via `Options.StripPos`: `tab.StripTop`
(default) puts the strip on the first row; `tab.StripBottom` renders
the body first and the strip on the last row. Body height is the
same either way — the tabs Model consumes exactly one row for the
strip regardless of position. Reach for `StripBottom` in dashboard
shapes where the primary content is above the fold and tab switching
is a secondary affordance.

From [.agents/rules/21-for-tabbed-sub-screens-use-pkg-tab.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/21-for-tabbed-sub-screens-use-pkg-tab.md).
