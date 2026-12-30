---
type: Go Package
title: pkg/source
description: Package source coordinates a windowed view over a paged remote source — the bookkeeping between "the user scrolled here" and "ask the server for that range", without ever doing the I/O itself.
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/source
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-pkg-source-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/source
  title: github.com/jsdrews/tuilib/pkg/source source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/pkg/source
---

# pkg/source

Package `github.com/jsdrews/tuilib/pkg/source`.

## Package documentation

Package source coordinates a windowed view over a paged remote source — the
bookkeeping between "the user scrolled here" and "ask the server for that
range", without ever doing the I/O itself.

It is shaped like pkg/poll: it owns no data and performs no requests. It tracks
which window is held, which is in flight, and which query each request belongs
to, and it emits RequestMsg when the rows on screen stop being rows it has.
Your screen answers that with whatever HTTP, gRPC, or database call it likes,
passing Query.Ctx so a superseded request is cancelled, then hands the result
back through Deliver and pushes the rows into the component. Keeping the
fetch in the screen is deliberate: every component in tuilib is synchronous,
and a coordinator that owned a retry policy would drag it into places that have
no business holding it.

It deliberately does not import pkg/table — nothing from tuilib but pkg/query,
and internal/tick for its timers. The table reports what happened
(ViewportChangedMsg, QueryChangedMsg) and the screen translates those into
Viewport and SetQuery calls here, which keeps this package usable for any
component that can say which rows are on screen — and keeps the dependency
pointing one way.

The loop, in full:

    func (s *Screen) Init() tea.Cmd { return s.src.Init() }

    case table.ViewportChangedMsg:
        cmds = append(cmds, s.src.Viewport(msg.FirstVisible, msg.LastVisible))
    case table.QueryChangedMsg:
        cmds = append(cmds, s.src.SetQuery(msg.Raw, msg.Terms, msg.Sort, msg.Desc))
    case source.RequestMsg:
        return s, s.fetch(msg.Query)          // your call, under msg.Query.Ctx
    case fetchedMsg:
        ok, cmd := s.src.Deliver(msg.Page)
        switch {
        case !ok:                             // superseded; drop it
        case msg.Page.Err != nil:
            s.table.SetFailed(answered(msg.Query))
        default:
            s.table.SetWindow(msg.Rows, msg.Page.Offset, msg.Page.Total, answered(msg.Query))
        }
        return s, cmd
    }
    cmds = append(cmds, s.src.Update(msg))     // every message, like pkg/poll

Installing the window makes the component emit a fresh ViewportChangedMsg,
which closes the loop: a short page that still doesn't cover the screen asks for
the rest on its own.

Three things keep a slow source bearable. Every request carries its own
context, cancelled the moment a newer request supersedes it — a new query,
or a newer window of the same one — so at most one request per source is
live on the server. Scrolling asks only once the viewport has been still for
Options.ViewportDelay, so a held key or a scrollbar drag is one request,
not one per page crossed. And while a committed query has no answer yet,
scrolling asks for nothing at all: the rows on screen answer the previous query,
and their positions mean nothing in the next.

The query history — each committed query answered, failed or cancelled — leaves
as QueryAnsweredMsg, QueryFailedMsg and QueryCancelledMsg in the commands
SetQuery and Deliver return. They are deliberately neutral, like pkg/runner's
messages: pkg/app turns them into output-console records.

## Dependencies

It imports [internal/tick](/packages/internal-tick.md), [pkg/query](/packages/pkg-query.md). Third-party imports: [`github.com/charmbracelet/bubbletea`](/external/bubbletea.md). Imported by [pkg/app](/packages/pkg-app.md), [pkg/remote](/packages/pkg-remote.md). Used by the examples [examples/remotedata/anchored](/examples/remotedata-anchored.md).

## Guidance

- Library Rule: [Rule 29: Back a table with a remote source via `pkg/source`, and let scrolling be the pagination](/rules/rule-29-back-a-table-with-a-remote-source.md)
- Library Rule: [Rule 34: Choose the component by the data's shape](/rules/rule-34-choose-the-component-by-the-data-s.md)

## Exported API

```go
const DefaultFollow = 2 * time.Second
const DefaultPageSize = 100
const DefaultViewportDelay = 150 * time.Millisecond
type Anchor struct{ ... }
    func At(c string) Anchor
    func Newest() Anchor
    func Oldest() Anchor
type Anchored struct{ ... }
    func NewAnchored(opts AnchoredOptions) Anchored
type AnchoredOptions struct{ ... }
type Dir int
    const Newer Dir = iota ...
type Mode int
    const ByOffset Mode = iota ...
type Model struct{ ... }
    func New(opts Options) Model
type Options struct{ ... }
type Page struct{ ... }
type Query struct{ ... }
type QueryAnsweredMsg struct{ ... }
type QueryCancelledMsg struct{ ... }
type QueryFailedMsg struct{ ... }
type QueryRecoveredMsg struct{ ... }
type RequestMsg struct{ ... }
```

Source: [pkg/source](https://github.com/jsdrews/tuilib/tree/v0.49.0/pkg/source) at v0.49.0.
