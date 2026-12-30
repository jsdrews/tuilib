---
type: Go Package
title: pkg/remote
description: Package remote binds a component to a remote source, so a screen supplies only what varies between APIs — the fetch — and nothing of the routing between them.
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/remote
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-pkg-remote-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/remote
  title: github.com/jsdrews/tuilib/pkg/remote source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/remote
---

# pkg/remote

Package `github.com/jsdrews/tuilib/pkg/remote`.

## Package documentation

Package remote binds a component to a remote source, so a screen supplies only
what varies between APIs — the fetch — and nothing of the routing between them.

Without it, a screen showing paged remote data is the glue between two halves
of one state machine: it forwards the component's viewport to the source,
mirrors what the component holds back into it, turns each kind of reply into
the right component call, lands search hits, keeps "growing" set on both,
and replays all of it after a theme swap in the right order. Every one of those
is an ordering rule a screen can get wrong silently. Here they live once:

    s.log = remote.NewEventlog(t.Eventlog(), remote.Seekable[eventlog.Item]{
        Page: s.page,   // func(ctx, remote.Window) ([]eventlog.Item, total int, error)
        Find: s.find,   // optional: nil searches only what is loaded
    })

    func (s *Screen) Init() tea.Cmd { return s.log.Init() }
    func (s *Screen) Update(msg tea.Msg) (screen.Screen, tea.Cmd) {
        return s, s.log.Update(msg)
    }
    func (s *Screen) SetTheme(t theme.Theme) { s.log.Restyle(t.Eventlog()) }

The fetch functions are ordinary synchronous Go: take a context and a typed
request, return the items. They run off the UI goroutine, their context is
cancelled when a newer request supersedes them, and a reply nobody is waiting
for is dropped — none of which the function sees.

Each shape of data (rule 34) has its own request type: Seekable data is asked
for by Window (offset and limit), Anchored data by Edge (a direction and the
cursor to walk from), and both can answer a Find. Growing data is one call:
SetGrowing. Anchored data starts at Anchored.Anchor and moves with SetAnchor.

The views embed their component, so everything else — Selected, IsActivate,
focus, help, SetRect — is the component's own. pkg/source, pkg/table and
pkg/eventlog stay public for anything this doesn't cover.

## Dependencies

It imports [internal/remoteview](/packages/internal-remoteview.md), [pkg/eventlog](/packages/pkg-eventlog.md), [pkg/query](/packages/pkg-query.md), [pkg/source](/packages/pkg-source.md), [pkg/table](/packages/pkg-table.md). Third-party imports: [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md). Used by the examples [examples/remotedata/anchored](/examples/remotedata-anchored.md), [examples/remotedata/events](/examples/remotedata-events.md), [examples/remotedata/records](/examples/remotedata-records.md).

## Guidance

- Library Rule: [Rule 4: Rebuild themed components in `SetTheme(t)`, carrying state with `State` / `Restore`](/rules/rule-4-rebuild-themed-components-in-settheme-t-carrying.md)
- Library Rule: [Rule 29: Back a table with a remote source via `pkg/source`, and let scrolling be the pagination](/rules/rule-29-back-a-table-with-a-remote-source.md)
- Library Rule: [Rule 34: Choose the component by the data's shape](/rules/rule-34-choose-the-component-by-the-data-s.md)

## Exported API

```go
var ErrRefused = errors.New("refused")
func Refused(err error) error
type Anchored[T any] struct{ ... }
type Edge struct{ ... }
type Eventlog struct{ ... }
    func NewEventlog(opts eventlog.Options, s Shape[eventlog.Item]) *Eventlog
type Filter struct{ ... }
type Find struct{ ... }
type Seekable[T any] struct{ ... }
type Shape[T any] interface{ ... }
type Table struct{ ... }
    func NewTable(opts table.Options, s Shape[table.KeyedRow]) *Table
type Window struct{ ... }
```

Source: [pkg/remote](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/remote) at v0.49.0.
