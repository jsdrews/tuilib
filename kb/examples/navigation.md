---
type: Example Program
title: examples/navigation
description: 'Package navigation is the navigation showcase: how an app moves between screens, from one home, so a change that breaks an older feature shows up where you can see it.'
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/examples/navigation
tags:
- example
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:33:18Z'
sources:
- id: tuilib-examples-navigation
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/examples/navigation
  title: tuilib examples/navigation @ v0.49.0
---

# examples/navigation

Package navigation is the navigation showcase: how an app moves between screens,
from one home, so a change that breaks an older feature shows up where you can
see it.

The home is a grouped, filterable pkg/menu — the shape tabs run out of room
for (rule 36). Its "navigation" group opens the screens beside this package,
each a different way of moving:

    screen stack   push with data, pop with a result into the parent's
                   OnEnter, Replace a screen with a fresh one of itself
                   (rule 7)
    sign in first  a screen pushed in front of another on first activation,
                   whose result decides what happens next
    drilldown      master and detail with async loads; enter moves focus to
                   the detail, enter there pushes a third level (rule 16)
    tabbed host    pkg/tab: bodies behind a strip inside one screen, never
                   touching the stack (rule 21)

The other groups are the menu's own subject: items filed under headers the
cursor skips, those without a group last under "other", tab / shift+tab or ] /
[ jumping between groups and wrapping, "/" filtering on the label and the group
(try "network" or "instance"). Enter or a double click emits ChosenMsg, and this
screen decides that opening means screen.Push. The breadcrumb names every level,
and clicking a crumb unwinds to it.

It builds on [pkg/help](/packages/pkg-help.md), [pkg/layout](/packages/pkg-layout.md), [pkg/menu](/packages/pkg-menu.md), [pkg/screen](/packages/pkg-screen.md), [pkg/textview](/packages/pkg-textview.md), [pkg/theme](/packages/pkg-theme.md).

Run it with `go run ./examples/navigation` from the tuilib repo. Files: [navigation.go](https://github.com/jsdrews/tuilib/blob/v0.49.0/examples/navigation/navigation.go).
