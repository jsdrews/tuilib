---
type: Example Program
title: examples/navigation/stack
description: 'Package stack demonstrates a screen stack: how screens are pushed and popped, how data flows between them, and how a screen replaces itself.'
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/navigation/stack
tags:
- example
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-examples-navigation-stack
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/examples/navigation/stack
  title: tuilib examples/navigation/stack @ v0.50.0
---

# examples/navigation/stack

Package stack demonstrates a screen stack: how screens are pushed and popped,
how data flows between them, and how a screen replaces itself.

    Parent → child: via the constructor. cityList pushes newCityDetail(city).
    Child → parent: via Pop(result). timezonePicker calls Pop(chosenTZ),
                    which lands in cityDetail.OnEnter(chosenTZ).
    Self → self:    via Replace. Both the list and the detail bind r to
                    screen.Replace(fresh instance of themselves) — an atomic
                    top-of-stack swap. Stack depth doesn't change, nothing
                    flickers, and the screen underneath is untouched: its
                    OnEnter does not fire. A pop+push would do both.

Each screen uses a different layout to show that the stack doesn't care what its
children look like — it just hosts layout.Node trees.

It builds on [pkg/help](/packages/pkg-help.md), [pkg/layout](/packages/pkg-layout.md), [pkg/list](/packages/pkg-list.md), [pkg/pane](/packages/pkg-pane.md), [pkg/screen](/packages/pkg-screen.md), [pkg/theme](/packages/pkg-theme.md).

Run it with `go run ./examples/navigation/stack` from the tuilib repo. Files: [stack.go](https://github.com/jsdrews/tuilib/blob/v0.50.0/examples/navigation/stack/stack.go).
