---
type: Go Package
title: pkg/eventlog
description: 'Package eventlog shows Events and Lines read in order from a remote source too large to hold: an AWX job''s events, an Elasticsearch index, a Prefect run''s logs.'
resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/eventlog
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-pkg-eventlog-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/eventlog
  title: github.com/jsdrews/tuilib/pkg/eventlog source @ v0.50.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/eventlog
---

# pkg/eventlog

Package `github.com/jsdrews/tuilib/pkg/eventlog`.

## Package documentation

Package eventlog shows Events and Lines read in order from a remote source too
large to hold: an AWX job's events, an Elasticsearch index, a Prefect run's
logs. It is pkg/logview's counterpart for data that is fetched in pages rather
than streamed — logview stays the component for a stream held whole (rule 34).

The item is the unit. An Item has a Key, the Lines it draws as, and optional
Data for an inspector: a multi-line event is drawn as a block, a 0-line item
draws as a dim "· no output" line — it still happened, and may carry fields
worth opening — and the cursor moves item by item. There is no sort — the order
is the timeline.

Two kinds of source, one component:

  - Seekable data (item N fetchable, with a total) arrives through SetPage at
    logical offsets. Adjacent pages merge into one contiguous range; a far jump
    replaces it. Drive it with source.Model and Options.MaxHeld.
  - Anchored data (walked from an anchor, no total) is a Span: New with
    Options.Anchored, then Append and Prepend. Items are keyed by their cursors,
    and Edges gives the cursors to extend from. Drive it with source.Anchored.

Either way it holds at most Options.MaxItems, trimming the end furthest from
the viewport, and reports what it holds in ViewportChangedMsg so the source can
mirror it.

It shares its remote machinery with pkg/table: items that answer a query other
than the committed one stay on screen dimmed, the border names what they answer
and what is loading, and nothing blanks after the first answer. On top of that:

  - Follow keeps the view on the newest item while data is Growing. Move away
    and new items are counted instead ("↓ 42 new"); G returns.
  - Search jumps. "/" highlights resident items as you type; n/N jump among
    them, and past what is held emit FindMsg for the source to answer.
    The filter narrows the query instead (QueryChangedMsg) — they are separate
    controls.
  - Enter or a double click emits ActivatedMsg with the item's Key and Data,
    for the screen to open in an inspector.

## Dependencies

It imports [internal/remoteview](/packages/internal-remoteview.md), [internal/tick](/packages/internal-tick.md), [pkg/ansi](/packages/pkg-ansi.md), [pkg/filter](/packages/pkg-filter.md), [pkg/focus](/packages/pkg-focus.md), [pkg/geom](/packages/pkg-geom.md), [pkg/glyph](/packages/pkg-glyph.md), [pkg/help](/packages/pkg-help.md), [pkg/mouse](/packages/pkg-mouse.md), [pkg/pane](/packages/pkg-pane.md), [pkg/query](/packages/pkg-query.md), [pkg/surface](/packages/pkg-surface.md). Third-party imports: [`github.com/charmbracelet/bubbles/key`](/external/bubbles.md), [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md), [`github.com/charmbracelet/lipgloss`](/external/lipgloss.md), [`github.com/charmbracelet/x/ansi`](/external/charmbracelet-x-ansi.md). Imported by [pkg/remote](/packages/pkg-remote.md), [pkg/theme](/packages/pkg-theme.md). Used by the examples [examples/remotedata/anchored](/examples/remotedata-anchored.md), [examples/remotedata/events](/examples/remotedata-events.md).

## Guidance

- Component guide: [Eventlog](/docs/components/eventlog.md)
- Library Rule: [Rule 9: Components own their pane](/rules/rule-9-components-own-their-pane.md)

## Exported API

```go
const DefaultMaxItems = 5000
type ActivatedMsg struct{ ... }
type Answer = remoteview.Answer
type FindMsg struct{ ... }
type Item struct{ ... }
type Keys struct{ ... }
    func DefaultKeys() Keys
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
type QueryChangedMsg struct{ ... }
type State struct{ ... }
type ViewportChangedMsg struct{ ... }
```

Source: [pkg/eventlog](https://github.com/jsdrews/tuilib/tree/v0.50.0/pkg/eventlog) at v0.50.0.
