---
type: Library Rule
title: 'Rule 36: For a set of places to go, use `pkg/menu`; file verbs with `Action.Group`'
description: For a set of places to go, use `pkg/menu`; file verbs with `Action.Group`
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-36-for-a-set-of-places-to-go-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/36-for-a-set-of-places-to-go.md
  title: 'tuilib: .agents/rules/36-for-a-set-of-places-to-go.md @ v0.50.0'
---

# Rule 36: For a set of places to go, use `pkg/menu`; file verbs with `Action.Group`

When a screen's content is a list of things to open
(an app's sections, a home screen that leads to twenty others), use
`menu.Model` from `t.Menu()`, not a `list.Model` with labels padded to
fake a group column. Tabs stop working well past a handful of sections.
An item is `menu.Item{ID, Label, Group, Description, Data}`. Enter or a
double click emits `menu.ChosenMsg`, and the screen decides what opening
means:

```go
if it, ok := s.menu.Chosen(msg); ok {   // matches this menu's token only
    return s, screen.Push(newSection(it, s.t))
}
```

It is a pane component: forward every message, gate `IsCapturingKeys`,
forward `HelpSections`, and carry `State()` / `Restore` in `SetTheme`
(rules 4–6, 10).

Groups follow one set of rules in both `pkg/menu` and the action menu
(`Action.Group`), implemented once in `internal/grouping`:

- Headers appear only when the items name **two or more groups**.
  Otherwise the list is flat.
- Groups appear in the order first seen, with header text as written.
  Nothing is title-cased.
- Items without a group go **last, under `other`**, merged with any
  group named `other`.
- The cursor, clicks, the wheel and the half-page keys skip headers.
  **`tab` / `shift+tab`** and **`]` / `[`** jump to the first item of the
  next or previous group, in both menus, wrapping past either end. A `pkg/menu` inside a
  `focus.Group` gives up `tab` / `shift+tab`, which cycle focus there
  (rule 27), and jumps on `[` / `]` alone: `focus.NewGroup` hands each
  `focus.Member` the cycling keys, because the screen forwards every key
  to the focused component as well as to the Group.
- The menu's filter matches the **label and the group**, never the
  description. A group with nothing left loses its header, but a menu
  that started grouped keeps its headers when the filter narrows it to
  one group, so the labels still read beside their group.

A header is a thin divider with the group's name set into it
(`── write ────`), drawn once in `internal/grouping` for both menus: the
surface's divider glyph in `RuleStyle`, the name in `HeaderStyle`. On a
card, with no line border for the rule to meet, the name sits in the
label column and the rule trails it (`  write ────`).
`GroupStyle func(group) lipgloss.Style` styles each name by its group (a
write group in `t.Warning`). Rows under a header never take a group style. The shell rebuilds the action menu's
options from the theme on every swap and drops a `GroupStyle` passed in
`Options.Actions`; set `app.Options.ActionGroupStyle(group, t)` instead,
which is called against each new theme. Likewise `app.Options.Glyphs`
rides on every theme the shell composes, so its own overlays match. See `examples/navigation` and
`docs/components/menu.md`.

From [.agents/rules/36-for-a-set-of-places-to-go.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/36-for-a-set-of-places-to-go.md).
