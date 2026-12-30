---
type: Library Rule
title: 'Rule 16: Enter means "open the focused selection."'
description: Enter means "open the focused selection."
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-16-enter-means-open-the-focused-selection-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/16-enter-means-open-the-focused-selection.md
  title: 'tuilib: .agents/rules/16-enter-means-open-the-focused-selection.md @ v0.50.0'
---

# Rule 16: Enter means "open the focused selection."

In multi-pane screens
with focus cycling, enter should have a single conceptual meaning
across the whole screen — open whatever is highlighted in the
focused pane. The *side effect* differs per pane: on a master list
enter loads the adjacent detail (and typically transfers focus to
it); on a detail list enter pushes a child screen via
`screen.Push(...)`; on a form it submits. The user never has to
remember "which pane uses enter for what" — same verb, different
object. This matches the launcher's enter-to-push convention and
avoids the alternative of overloading per-pane keys (e.g. `>`/`d`
just to drill in). The pattern's payoff is most visible in
`examples/navigation/drilldown` where enter on the cities list loads
detail + shifts focus right, and enter on the focused detail
pushes the level-3 attribute screen.

Double-click is the mouse spelling of the same verb, so route both
through one predicate rather than writing the open branch twice:

```go
if s.list.IsActivate(msg) {          // enter, or a double click
    return s, screen.Push(detailFor(s.list.Cursor()))
}
```

`list.Model.IsActivate` / `table.Model.IsActivate` match enter (when
the filter isn't taking input) *or* that component's own
`ActivatedMsg`. The message carries a `focus.Token`, so two lists on
one screen never claim each other's double clicks. Match
`ActivatedMsg` directly only when you need its payload.

A screen has to opt in: a component reports the activation, but what
"open" means is the screen's call, and a screen that only checks for
an enter `KeyMsg` will silently do nothing on double click. A
*single* click only focuses and moves the cursor — it must always be
safe to explore with.

From [.agents/rules/16-enter-means-open-the-focused-selection.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/16-enter-means-open-the-focused-selection.md).
