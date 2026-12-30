---
type: Example Program
title: examples/navigation/drilldown
description: 'Package drilldown demonstrates a master-detail screen with async fetches at both levels, plus a third level via push: - The cities list (left) loads on Init via tea.Tick.'
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/navigation/drilldown
tags:
- example
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-examples-navigation-drilldown
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/navigation/drilldown
  title: tuilib examples/navigation/drilldown @ v0.50.0
---

# examples/navigation/drilldown

Package drilldown demonstrates a master-detail screen with async fetches at both
levels, plus a third level via push:

  - The cities list (left) loads on Init via tea.Tick. Until it resolves the
    pane spins; the detail pane sits idle.
  - Pressing enter on a focused city fires another async fetch into the detail
    list (right). Each fetch is tagged with a request ID so hammering enter
    never races a slow response into the pane after a newer selection — the
    standard "stale-response cancel" pattern in Bubble Tea (you can't stop a
    tea.Cmd, so you discard its result on arrival instead).
  - Pressing enter on a focused attribute pushes a child screen. Esc pops back
    with parent state intact (focus index, fetched detail, cursor) — that's free
    because screen.Stack keeps parent screens alive while a child is on top.

Enter has a single conceptual meaning across the whole screen — "open the
focused selection" — with a different side effect per pane (load detail + shift
focus right, or push child screen). Tab/shift-tab cycles focus explicitly.

It builds on [pkg/focus](/packages/pkg-focus.md), [pkg/help](/packages/pkg-help.md), [pkg/layout](/packages/pkg-layout.md), [pkg/list](/packages/pkg-list.md), [pkg/pane](/packages/pkg-pane.md), [pkg/screen](/packages/pkg-screen.md), [pkg/theme](/packages/pkg-theme.md).

Run it with `go run ./examples/navigation/drilldown` from the tuilib repo. Files: [drilldown.go](https://github.com/jsdrews/tuilib/blob/v0.50.0/examples/navigation/drilldown/drilldown.go).
