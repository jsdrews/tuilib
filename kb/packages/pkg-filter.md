---
type: Go Package
title: pkg/filter
description: Package filter provides a single-line textinput wrapped in a pane — the "press / to search, enter to commit, esc to clear" pattern every TUI eventually needs.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/filter
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-filter-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/filter
  title: github.com/jsdrews/tuilib/pkg/filter source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/filter
---

# pkg/filter

Package `github.com/jsdrews/tuilib/pkg/filter`.

## Package documentation

Package filter provides a single-line textinput wrapped in a pane — the "press
/ to search, enter to commit, esc to clear" pattern every TUI eventually needs.
Model owns its focus state and the commit/cancel key handling; the caller reads
Value() after each Update to drive whatever list or table is being filtered.
SetBottomLeft / SetBottomRight expose the surrounding pane's bottom-border slots
so a host (e.g. pkg/table) can paint hints, completion previews, or counts into
the filter chrome without wrapping it in a second pane.

## Dependencies

It imports [pkg/geom](/packages/pkg-geom.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/pane](/packages/pkg-pane.md), [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbles/textinput`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md). Imported by [pkg/eventlog](/packages/pkg-eventlog.md), [pkg/help](/packages/pkg-help.md), [pkg/inspector](/packages/pkg-inspector.md), [pkg/list](/packages/pkg-list.md), [pkg/logview](/packages/pkg-logview.md), [pkg/menu](/packages/pkg-menu.md), [pkg/table](/packages/pkg-table.md), [pkg/textview](/packages/pkg-textview.md), [pkg/theme](/packages/pkg-theme.md), [pkg/tree](/packages/pkg-tree.md).

## Guidance

- Component guide: [Filter](/docs/components/filter.md)
- Library Rule: [Rule 9: Components own their pane](/rules/rule-9-components-own-their-pane.md)
- Library Rule: [Rule 10: Components expose `Help() []key.Binding`](/rules/rule-10-components-expose-help-key-binding.md)

## Exported API

```go
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
type State struct{ ... }
```

Source: [pkg/filter](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/filter) at v0.50.0.
