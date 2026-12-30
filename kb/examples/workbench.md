---
type: Example Program
title: examples/workbench
description: 'Package workbench is the local-data showcase: every row component on one screen, cooperating, so a change that breaks an older feature shows up where you can see it.'
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/workbench
tags:
- example
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-examples-workbench
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/workbench
  title: tuilib examples/workbench @ v0.50.0
---

# examples/workbench

Package workbench is the local-data showcase: every row component on one screen,
cooperating, so a change that breaks an older feature shows up where you can see
it.

    ┌ deployments ───────────────────┐┌ cluster ──────────┐
    │ filterable, sortable, markable ││ searchable,       │
    │ table                          ││ markable tree     │
    └────────────────────────────────┘└───────────────────┘
    ┌ pods ─────────┐┌ detail ───────────┐┌ operations ───┐
    │ markable list ││ filterable        ││ grouped menu  │
    │               ││ inspector         ││               │
    └───────────────┘└───────────────────┘└───────────────┘

What it exercises:

  - focus.Group over five panes: tab / shift+tab cycle, a click focuses,
    keys go to the focused pane only and the mouse to all of them (rule 6).
    The operations menu sits in the Group, so it leaves tab to it and jumps its
    sections on [ / ].
  - Master-detail: the pods list follows the table's cursor, and the detail
    inspector follows whichever of table, tree or pods last had focus.
    Enter (or a double click) on the table moves focus to its pods; on a pod,
    to the detail (rule 16).
  - Marking (rule 32): x, X, A, D and the ✓ gutter in the table, the tree and
    the pods list. Counts sit on each border, so a mark filtered or folded out
    of sight is still visible as a number.
  - The action menu ("a" or right-click) offers verbs for the focused pane's
    selection, filed read / write / danger. Describe is not Multi, so a second
    mark dims it; Delete confirms first and is guarded. A marked tree branch
    cascades to its pods for Restart but not for Describe.
  - Feedback by weight: the operations menu runs statusbar notices, the confirm
    modal and the alert modal.
  - Mouse: header clicks sort, ▸/▾ glyphs toggle, the wheel scrolls the pane
    under it without taking focus, scrollbars drag.
  - SetTheme carries every pane's cursor, filter, marks and expansion across a
    palette or surface swap, including a modal that is up (rule 4).

It builds on [pkg/action](/packages/pkg-action.md), [pkg/alert](/packages/pkg-alert.md), [pkg/ansi](/packages/pkg-ansi.md), [pkg/app](/packages/pkg-app.md), [pkg/confirm](/packages/pkg-confirm.md), [pkg/focus](/packages/pkg-focus.md), [pkg/help](/packages/pkg-help.md), [pkg/inspector](/packages/pkg-inspector.md), [pkg/layout](/packages/pkg-layout.md), [pkg/list](/packages/pkg-list.md), [pkg/menu](/packages/pkg-menu.md), [pkg/screen](/packages/pkg-screen.md), [pkg/table](/packages/pkg-table.md), [pkg/theme](/packages/pkg-theme.md), [pkg/tree](/packages/pkg-tree.md).

Run it with `go run ./examples/workbench` from the tuilib repo. Files: [actions.go](https://github.com/jsdrews/tuilib/blob/v0.50.0/examples/workbench/actions.go), [data.go](https://github.com/jsdrews/tuilib/blob/v0.50.0/examples/workbench/data.go), [ops.go](https://github.com/jsdrews/tuilib/blob/v0.50.0/examples/workbench/ops.go), [workbench.go](https://github.com/jsdrews/tuilib/blob/v0.50.0/examples/workbench/workbench.go).
