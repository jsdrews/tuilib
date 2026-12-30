---
type: Library Rule
title: 'Rule 27: Compose multi-component focus with `pkg/focus`, not an int'
description: Compose multi-component focus with `pkg/focus`, not an int
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-27-compose-multi-component-focus-with-pkg-focus-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/27-compose-multi-component-focus-with-pkg-focus.md
  title: 'tuilib: .agents/rules/27-compose-multi-component-focus-with-pkg-focus.md @ v0.49.0'
---

# Rule 27: Compose multi-component focus with `pkg/focus`, not an int

A
screen with more than one interactive component holds a
`focus.Group` over them in tab order:

```go
s.focus = focus.NewGroup(&s.query, &s.results, &s.caseTgl)
```

The Group owns tab/shift-tab cycling, the blur-everything-focus-one
dance, and — the part a hand-rolled index can't do — granting focus
to a component that was *clicked*, since that request arrives at the
component rather than at the screen that knows the ordering. Batch
`Group.Init()` into the screen's `Init`, forward every message to
`Group.Update`, and route your own shortcuts with `Is`:

```go
switch {
case s.focus.Is(&s.cities): // …
case s.focus.Is(&s.detail): // …
}
```

Every interactive component satisfies `focus.Focusable`
(`Focus() tea.Cmd` / `Blur()` / `Focused() bool`). Components that
swallow printable keys also implement `focus.Capturer`
(`IsCapturingKeys() bool` — true while a text field is focused or a
filter is engaged), so a screen's rule-5 gate is usually just
`return s.focus.IsCapturingKeys()`. `Group.Help()` returns the
cycling bindings plus the focused component's, so the hint strip
tracks the active pane for free; relabel the cycling pair with
`WithKeys` when "pane" reads better than the default "field".

Rebuild the Group in `SetTheme` over the same field addresses and
restore the index with `SetIndex` — the components behind those
addresses are replaced, but the addresses are stable, so the Group
keeps pointing at the right panes. See `examples/workbench`.

**A filterable component has two focusable regions behind one
`Focusable`** — its filter and its body — and the two must stay
reconciled or focus drifts across the screen:

- `Focus()` lights the pane. It never blurs the filter, which
  matters because a click on the filter also asks the group for
  focus and that grant lands *after* — it must not undo what the
  click just did.
- `Blur()` clears **both**. A filter left focused on a blurred
  component is invisible and still swallows keys — that is what
  breaks a second filterable pane.
- `Focused()` is true if either region is active.
- `FocusFilter()` / `BlurFilter()` move input between the two. The
  pane border stays lit throughout — it means "this component has
  focus". Which *region* has input is shown by the filter's prompt
  and the rule beneath it taking `ActiveColor`; an inline filter has
  no border of its own to light up, so those carry the signal. A
  cursor alone is not enough: it blinks, so half the time there is
  no cue at all.
- **Any press inside the pane other than the filter row hands input
  back to the body** — the rule, the content, blank space below it,
  the borders. Leaving the filter focused after a click into the
  body is invisible and keeps swallowing keys. The exception is the
  scrollbar, which returns earlier: scrolling never claims the
  keyboard however it is expressed (rule 25), so dragging the bar
  leaves a half-typed query alive.

`Group.Update` also declines to cycle while `IsCapturingKeys()` is
true. Tabbing out of a half-typed filter would strand it, and
`pkg/table` binds tab to complete a `key:value` term — leave the
field with enter or esc, then cycle. `examples/workbench`, with four
filterable panes on one screen, is the shape these rules exist for.

From [.agents/rules/27-compose-multi-component-focus-with-pkg-focus.md](https://github.com/jsdrews/tuilib/blob/v0.49.0/.agents/rules/27-compose-multi-component-focus-with-pkg-focus.md).
