---
type: Go Package
title: pkg/tree
description: Package tree provides a searchable, expand/collapse hierarchical view inside a bordered pane.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/tree
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-tree-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/tree
  title: github.com/jsdrews/tuilib/pkg/tree source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/tree
---

# pkg/tree

Package `github.com/jsdrews/tuilib/pkg/tree`.

## Package documentation

Package tree provides a searchable, expand/collapse hierarchical view inside
a bordered pane. It accepts any data shape that satisfies the minimal Node
interface (Label + Children) and renders a flat list of visible rows with
depth-aware indentation, a "▸/▾" expand glyph, and a cursor.

Use it for file trees, JSON browsers, nested categories — anything where
the user wants to drill into a hierarchy. The body is a pkg/pane.Pane (so
pgup/pgdn/arrows/mouse-wheel and horizontal scroll work out of the box) plus an
optional pkg/filter.Model for the "/-to-search" overlay.

Features:
  - Cursor + scroll across the flat visible-row slice
  - Space toggles the cursor's expand state, descending into children when
    expanded; enter selects; E expands every node in the tree, C collapses
    everything back to root. Arrow keys and hjkl follow the library-wide scroll
    convention (rule 23) and are reserved for vertical/horizontal scroll — they
    do not expand/collapse.
  - "/" focuses an embedded filter (case-insensitive substring against Label());
    matches highlight inline with MatchStyle
  - "\" toggles filter mode: when on, only matching nodes (and their ancestors,
    so the path stays readable) are shown; n/N step through matches
  - InitialDepth controls how deep the tree starts pre-expanded

Items are caller-owned via the Node interface — copy from your own data shape
without forcing tuilib's structs into your domain model.

## Dependencies

It imports [pkg/activity](/packages/pkg-activity.md), [pkg/ansi](/packages/pkg-ansi.md), [pkg/filter](/packages/pkg-filter.md), [pkg/focus](/packages/pkg-focus.md), [pkg/geom](/packages/pkg-geom.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/help](/packages/pkg-help.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/pane](/packages/pkg-pane.md), [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md). Imported by [pkg/theme](/packages/pkg-theme.md). Used by the examples [examples/workbench](/examples/workbench.md).

## Guidance

- Component guide: [Tree](/docs/components/tree.md)
- Library Rule: [Rule 9: Components own their pane](/rules/rule-9-components-own-their-pane.md)
- Library Rule: [Rule 25: Reserve arrows + hjkl for scroll, library-wide](/rules/rule-25-reserve-arrows-hjkl-for-scroll-library-wide.md)
- Library Rule: [Rule 32: For multi-select, set `Options.Markable` and read `Selection()`](/rules/rule-32-for-multi-select-set-options-markable-and.md)
- Library Rule: [Rule 33: For per-row in-flight state, use `pkg/activity`](/rules/rule-33-for-per-row-in-flight-state-use.md)
- Anti-pattern: [Don't roll your own tree viewer](/anti-patterns/don-t-roll-your-own-tree-viewer.md)

## Exported API

```go
type Keys struct{ ... }
    func DefaultKeys() Keys
type Model struct{ ... }
    func New(opts Options) Model
type Node interface{ ... }
type Options struct{ ... }
type SelectedChangedMsg struct{ ... }
type State struct{ ... }
```

Source: [pkg/tree](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/tree) at v0.50.0.
