---
type: Library Rule
title: 'Rule 9: Components own their pane'
description: Components own their pane
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-09-components-own-their-pane-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/09-components-own-their-pane.md
  title: 'tuilib: .agents/rules/09-components-own-their-pane.md @ v0.50.0'
---

# Rule 9: Components own their pane

Every interactive component in `pkg/`
bundles a `pane.Pane` internally — `pkg/list`, `pkg/table`, `pkg/filter`,
`pkg/input`, `pkg/toggle`, `pkg/logview`, `pkg/eventlog`, `pkg/textview`, `pkg/tree`, `pkg/inspector`, `pkg/menu` all return a
bordered, titled render from `View()`. To put a label on a component,
set its `Title` field (which is rendered on the pane's top border) —
don't render a label line above the component, and don't wrap a
component in a second `pane.Pane`. The only things that *don't* own a
pane are bars (`breadcrumb`, `statusbar`), `help.Model` (the footer
strip — `help.Overlay` does own one), the layout primitives, `pkg/runner` (which is not a UI
component — it suspends the program to run a subprocess), and
`pkg/banner`, a heading drawn straight onto the screen. `pkg/form` owns
one pane for the whole form and draws its fields inside it — a label
over a value, never a box per field (rule 38). New
input-style components should follow the same shape: `Options.Title` +
an internal `pane.Pane` + `View()` returns the bordered render.

A filterable component draws its filter *inside* its own pane, as a
pinned header row above a rule (`pane.SetHeader`), not as a second
pane stacked above it. Two equal-weight boxes read as siblings when
the relationship is parent-child — people genuinely cannot tell which
filter belongs to which pane once there are two components on screen.
One border says it unambiguously, and costs 2 fewer rows.

A component owns its *geometry* as well as its pane: it stores the
rect `SetRect` gave it and does its own mouse hit-testing (rule 28).
Nothing outside the component knows where its rows, glyphs or buttons
are, which is exactly why the component has to be the one to decide a
click was its own.

From [.agents/rules/09-components-own-their-pane.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/09-components-own-their-pane.md).
