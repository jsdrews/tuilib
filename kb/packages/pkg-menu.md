---
type: Go Package
title: pkg/menu
description: 'Package menu is a grouped, filterable list of things to open: the sections of an app, the screens a home page leads to.'
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/menu
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-menu-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/menu
  title: github.com/jsdrews/tuilib/pkg/menu source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/menu
---

# pkg/menu

Package `github.com/jsdrews/tuilib/pkg/menu`.

## Package documentation

Package menu is a grouped, filterable list of things to open: the sections
of an app, the screens a home page leads to. Each item is a label, a dimmed
description beside it, and an optional group it is filed under; choosing one
emits a ChosenMsg and the screen decides what opening it means — usually
screen.Push.

It is a pane component like pkg/list, and sits beside other components the same
way: it takes focus, filters with /, and answers the mouse from its own rect.
What it adds over a list is the groups, drawn as headers the cursor never lands
on, by the same rules pkg/action's menu draws them:

  - headers only once the items name two or more groups;
  - groups in the order first seen, header text as written;
  - items without a group last, under "other";
  - tab / shift+tab and ] / [ jump to the next and previous group.

In a focus.Group, tab and shift+tab move focus between components instead,
and the menu jumps on [ and ] alone (see JoinGroup).

A menu is not pkg/action's Menu. That one is a modal over a screen's verbs;
this one is a screen's content.

## Dependencies

It imports [internal/grouping](/packages/internal-grouping.md), [pkg/ansi](/packages/pkg-ansi.md), [pkg/filter](/packages/pkg-filter.md), [pkg/focus](/packages/pkg-focus.md), [pkg/geom](/packages/pkg-geom.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/help](/packages/pkg-help.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/pane](/packages/pkg-pane.md), [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [pkg/theme](/packages/pkg-theme.md). Used by the examples [examples/launcher](/examples/launcher.md), [examples/navigation](/examples/navigation.md), [examples/processes](/examples/processes.md), [examples/workbench](/examples/workbench.md).

## Guidance

- Component guide: [Menu](/docs/components/menu.md)
- Library Rule: [Rule 9: Components own their pane](/rules/rule-9-components-own-their-pane.md)
- Library Rule: [Rule 36: For a set of places to go, use `pkg/menu`; file verbs with `Action.Group`](/rules/rule-36-for-a-set-of-places-to-go.md)

## Exported API

```go
type ChosenMsg struct{ ... }
type Item struct{ ... }
type Keys struct{ ... }
    func DefaultKeys() Keys
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
type State struct{ ... }
```

Source: [pkg/menu](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/menu) at v0.49.0.
