---
type: Library Rule
title: 'Rule 28: Mouse support comes from rects, not from markers'
description: Mouse support comes from rects, not from markers
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-28-mouse-support-comes-from-rects-not-from-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/28-mouse-support-comes-from-rects-not-from.md
  title: 'tuilib: .agents/rules/28-mouse-support-comes-from-rects-not-from.md @ v0.49.0'
---

# Rule 28: Mouse support comes from rects, not from markers

`pkg/layout`
hands every node a `geom.Rect` — absolute position *and* size — and
`layout.Sized(&c)` passes it to the component's `SetRect`. A
component stores that rect and answers mouse events by testing
against it. Nothing is injected into the rendered string, so there
is no marker for `ansi.Cut` or `ZStack` to corrupt.

Mouse is opt-in per app: `app.Options.Mouse = app.MouseClick`. The
shell enables reporting from `Init`, so `tea.NewProgram` needs no
mouse option of its own. It also translates each `tea.MouseMsg` into
a `mouse.Msg` carrying a resolved click count — screens never see
the raw event, and no component needs a double-click threshold
plumbed into it.

Inside a component, hit-test with `Rect.Hit(x, y)` rather than
`Contains`: `Hit` also rejects events aimed at a component that
wasn't drawn in the current frame, so a hidden tab body or a
dismissed modal declines clicks without needing to know it's hidden.
Decline anything outside your rect by returning the message
untouched so a sibling can claim it.

The verbs, library-wide:

- **Click** focuses the component (via `focus.RequestSelf`) and
  moves the cursor to the clicked row.
- **Double-click** does what enter does (rule 16) — components emit
  an `ActivatedMsg` and the screen decides what "open" means.
- **Wheel** does what `↓`/`j` does for the component *under the
  pointer*, focused or not (rule 25). Scrolling is navigation, not a
  claim on the keyboard.
- **Library-drawn chrome is clickable**: table headers sort, tree
  and inspector `▸`/`▾` glyphs toggle on a single click, modal
  buttons commit, tab labels switch, breadcrumb crumbs unwind via
  `screen.PopTo`, and scrollbars accept click-to-jump and drag.
- **Input-style components too**: clicking an `input` focuses it,
  clicking a side of a `toggle` picks that side outright, and
  clicking a `form` field moves the form's focus there. A `toggle`
  handles the mouse *before* its focus gate, since clicking an
  unfocused one is how it gets focused.

`pane.RowAt(x, y)` inverts the border inset and scroll offset for
components that scroll the pane. Components that window their own
rows (`table`, `inspector`) map through their own window start
instead — and must keep that computation in one place, shared with
rendering, or a click lands on a different row than the one under
the pointer.

From [.agents/rules/28-mouse-support-comes-from-rects-not-from.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/28-mouse-support-comes-from-rects-not-from.md).
