---
type: Go Package
title: pkg/inspector
description: Package inspector provides a two-column label/value viewer for structured records — pod specs, REST responses, Prefect run details, any "show me the fields of this thing" surface.
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/inspector
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-inspector-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/inspector
  title: github.com/jsdrews/tuilib/pkg/inspector source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/inspector
---

# pkg/inspector

Package `github.com/jsdrews/tuilib/pkg/inspector`.

## Package documentation

Package inspector provides a two-column label/value viewer for structured
records — pod specs, REST responses, Prefect run details, any "show me the
fields of this thing" surface. Each Field carries a Label and a Value; nested
Children render below their parent with indent + ▸/▾ expand glyphs. Labels at
the same parent auto-align so sibling key:value pairs read in a clean column.

The body is a pkg/pane.Pane (so pgup/pgdn/arrows/mouse-wheel and horizontal
scroll work out of the box) plus an optional pkg/filter.Model for "/-to-search".
A field whose Label or Value matches the query highlights inline with
MatchStyle; backslash toggles filter mode, which hides non-matching subtrees
while keeping ancestors visible so the path stays readable. Same nav verbs
as pkg/tree: up/down/j/k per row, g/G top/bottom, ctrl+u/ctrl+d half-page,
space to toggle the cursor row, E/C to expand/collapse all. Arrow keys and
hjkl follow the library-wide scroll convention (rule 23) and are reserved for
vertical/horizontal scroll — they do not expand/collapse.

Use FromAny / FromMap to convert json-unmarshal output (or any map[string]any /
[]any soup) into Fields without writing per-shape converters by hand.

## Dependencies

It imports [pkg/ansi](/packages/pkg-ansi.md), [pkg/filter](/packages/pkg-filter.md), [pkg/focus](/packages/pkg-focus.md), [pkg/geom](/packages/pkg-geom.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/help](/packages/pkg-help.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/pane](/packages/pkg-pane.md), [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [pkg/theme](/packages/pkg-theme.md). Used by the examples [examples/quickstart](/examples/quickstart.md), [examples/remotedata/anchored](/examples/remotedata-anchored.md), [examples/remotedata/events](/examples/remotedata-events.md), [examples/workbench](/examples/workbench.md).

## Guidance

- Component guide: [Inspector](/docs/components/inspector.md)
- Library Rule: [Rule 9: Components own their pane](/rules/rule-9-components-own-their-pane.md)
- Library Rule: [Rule 24: For auto-refresh, use `pkg/poll` + keyed rows](/rules/rule-24-for-auto-refresh-use-pkg-poll-keyed.md)
- Library Rule: [Rule 25: Reserve arrows + hjkl for scroll, library-wide](/rules/rule-25-reserve-arrows-hjkl-for-scroll-library-wide.md)
- Library Rule: [Rule 32: For multi-select, set `Options.Markable` and read `Selection()`](/rules/rule-32-for-multi-select-set-options-markable-and.md)

## Exported API

```go
type Field struct{ ... }
    func FromAny(v any) []Field
    func FromMap(m map[string]any) []Field
type Keys struct{ ... }
    func DefaultKeys() Keys
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
type State struct{ ... }
```

Source: [pkg/inspector](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/inspector) at v0.50.0.
