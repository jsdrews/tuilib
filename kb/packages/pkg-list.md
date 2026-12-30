---
type: Go Package
title: pkg/list
description: Package list provides a cursor-driven, optionally filterable list inside a bordered pane.
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/list
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-list-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/list
  title: github.com/jsdrews/tuilib/pkg/list source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/list
---

# pkg/list

Package `github.com/jsdrews/tuilib/pkg/list`.

## Package documentation

Package list provides a cursor-driven, optionally filterable list inside a
bordered pane. It bundles item storage, cursor tracking, viewport auto- scroll,
and a filter.Model together so parents can drop it in with one New + Update +
View.

Items are plain []string — callers format their data before passing it in.
For filtering, the match is a case-insensitive substring across the item text.
Anything richer (fuzzy match, per-field search, struct items) is out of scope
and should be composed via pane + filter directly.

## Dependencies

It imports [pkg/activity](/packages/pkg-activity.md), [pkg/ansi](/packages/pkg-ansi.md), [pkg/filter](/packages/pkg-filter.md), [pkg/focus](/packages/pkg-focus.md), [pkg/geom](/packages/pkg-geom.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/help](/packages/pkg-help.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/pane](/packages/pkg-pane.md), [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md). Imported by [pkg/output](/packages/pkg-output.md), [pkg/theme](/packages/pkg-theme.md). Used by the examples [examples/appearance/layouts](/examples/appearance-layouts.md), [examples/appearance/look](/examples/appearance-look.md), [examples/navigation/drilldown](/examples/navigation-drilldown.md), [examples/navigation/stack](/examples/navigation-stack.md), [examples/navigation/tabs](/examples/navigation-tabs.md), [examples/quickstart](/examples/quickstart.md), [examples/workbench](/examples/workbench.md).

## Guidance

- Component guide: [List](/docs/components/list.md)
- Library Rule: [Rule 9: Components own their pane](/rules/rule-9-components-own-their-pane.md)
- Library Rule: [Rule 24: For auto-refresh, use `pkg/poll` + keyed rows](/rules/rule-24-for-auto-refresh-use-pkg-poll-keyed.md)
- Library Rule: [Rule 32: For multi-select, set `Options.Markable` and read `Selection()`](/rules/rule-32-for-multi-select-set-options-markable-and.md)
- Library Rule: [Rule 33: For per-row in-flight state, use `pkg/activity`](/rules/rule-33-for-per-row-in-flight-state-use.md)
- Anti-pattern: [Don't test shared behaviour in one component's package](/anti-patterns/don-t-test-shared-behaviour-in-one.md)
- Anti-pattern: [Don't use `bubbles/table` directly](/anti-patterns/don-t-use-bubbles-table-directly.md)

## Exported API

```go
type ActivatedMsg struct{ ... }
type KeyedItem struct{ ... }
type Keys struct{ ... }
    func DefaultKeys() Keys
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
type SelectedChangedMsg struct{ ... }
type State struct{ ... }
```

Source: [pkg/list](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/list) at v0.49.0.
