---
type: Example Program
title: examples/navigation/tabs
description: Package tabs demonstrates pkg/tab as the layout primitive of a host screen.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/navigation/tabs
tags:
- example
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-examples-navigation-tabs
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/navigation/tabs
  title: tuilib examples/navigation/tabs @ v0.50.0
---

# examples/navigation/tabs

Package tabs demonstrates pkg/tab as the layout primitive of a host screen.
Three independent sub-screens — a filterable list, a streaming logview,
and a counter — coexist behind a single-row tab strip. Each tab preserves its
own state across switches: the logview keeps appending lines while the user is
on the cities tab, the list keeps its cursor and filter, and the counter keeps
its tally.

shift+left / shift+right and 1/2/3 switch tabs. tab/shift+tab is left alone
(reserved for inner pane focus cycling, per the library convention). "/" only
triggers the active body's filter or search; the tab strip suppresses its switch
keys while the active body is capturing input.

It builds on [pkg/help](/packages/pkg-help.md), [pkg/layout](/packages/pkg-layout.md), [pkg/list](/packages/pkg-list.md), [pkg/logview](/packages/pkg-logview.md), [pkg/pane](/packages/pkg-pane.md), [pkg/screen](/packages/pkg-screen.md), [pkg/tab](/packages/pkg-tab.md), [pkg/theme](/packages/pkg-theme.md).

Run it with `go run ./examples/navigation/tabs` from the tuilib repo. Files: [tabs.go](https://github.com/jsdrews/tuilib/blob/v0.50.0/examples/navigation/tabs/tabs.go).
