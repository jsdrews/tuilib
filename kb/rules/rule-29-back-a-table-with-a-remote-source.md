---
type: Library Rule
title: 'Rule 29: Back a table with a remote source via `pkg/source`, and let scrolling be the pagination'
description: Back a table with a remote source via `pkg/source`, and let scrolling be the pagination
tags:
- rule
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T23:52:45Z'
sources:
- id: tuilib-agents-rules-29-back-a-table-with-a-remote-source-md
  resource: https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/29-back-a-table-with-a-remote-source.md
  title: 'tuilib: .agents/rules/29-back-a-table-with-a-remote-source.md @ v0.50.0'
---

# Rule 29: Back a table with a remote source via `pkg/source`, and let scrolling be the pagination

Start with `pkg/remote`: it binds a
`table` or `eventlog` to its source, so the screen writes only the
fetch — ordinary functions taking a context and a typed request
(`Window`, `Edge`, `Find`) — and forwards messages:

```go
s.tab = remote.NewTable(opts, remote.Seekable[table.KeyedRow]{Page: s.page})
func (s *Screen) Init() tea.Cmd { return s.tab.Init() }
func (s *Screen) Update(msg tea.Msg) (screen.Screen, tea.Cmd) { return s, s.tab.Update(msg) }
func (s *Screen) SetTheme(t theme.Theme) { s.tab.Restyle(opts) }
```

Everything below is what the binding does for you, and the loop to
write by hand only when it doesn't fit. When the rows live behind an
API, three pieces divide the work and none of them does the others' job:

- **`pkg/table`** reports and displays. `FilterMode: FilterRemote`
  and `SortMode: SortRemote` stop it answering the filter and sort
  itself; it emits `QueryChangedMsg` instead. `SetWindow(rows,
  offset, total, answered)` makes it sparse — it holds one window,
  draws `Placeholder` elsewhere, and runs the cursor, scrollbar and
  counters against `total`. It also owns how a slow source *looks*
  (below).
- **`pkg/source`** decides *what to ask for*. It owns offset/limit
  (or the cursor token), the held window, the logical total, a
  generation and a context per request, and the query history. It
  does no I/O, exactly as `pkg/poll` touches no data.
- **Your screen** does the fetch. That is the whole reason the
  coordinator is a separate package: every component here is
  synchronous, and a component owning a context, a retry policy and
  an in-flight request would drag all three into a value-receiver
  `Update`.

The loop is a few lines of routing:

```go
func (s *Screen) Init() tea.Cmd { return s.src.Init() }

case table.ViewportChangedMsg:
    cmds = append(cmds, s.src.Viewport(m.FirstVisible, m.LastVisible))
case table.QueryChangedMsg:
    cmds = append(cmds, s.src.SetQuery(m.Raw, m.Terms, m.Sort, m.Desc))
case source.RequestMsg:
    return s, s.fetch(m.Query)          // your HTTP call, under m.Query.Ctx
case fetchedMsg:                        // carries the query, and page.Err on failure
    ok, cmd := s.src.Deliver(m.page)
    switch {
    case !ok:                           // superseded; drop it
    case m.page.Err != nil:
        s.tab.SetFailed(answered(m.query))
    default:
        s.tab.SetWindow(m.rows, m.page.Offset, m.page.Total, answered(m.query))
    }
    return s, cmd
}
cmds = append(cmds, s.src.Update(msg)) // every message, like pkg/poll
```

where `answered(q)` is `table.Answer{Raw: q.Raw, Sort: q.Sort, Desc:
q.Desc}` — the query this page answers, in the table's terms.

`SetWindow` makes the table emit a fresh `ViewportChangedMsg`, which
is what closes the loop — a short page that still doesn't cover the
screen asks for the rest by itself, and a covered viewport asks for
nothing. `Init` exists because an empty component reports no
viewport, so nothing else would ever request the first page.

**Check what `Deliver` returns, and return its command.** Every
request carries its own generation and only the newest is accepted,
which is what stops a slow reply to the previous filter painting
itself under the current one, and stops out-of-order window replies
fighting. A screen that ignores the bool re-introduces both races.
The command carries the query history (below) and, after a query's
first answer, the request for whatever of the screen it left
uncovered. Failures go through `Deliver` too, as `Page.Err`: it
decides whether anyone is still waiting for them.

**A slow source is the library's problem, not the screen's.** With
replies taking seconds:

- A committed query leaves the rows on screen, **stale**: dimmed,
  with the border naming the query they answer and the one loading.
  The body spinner (Loading) shows only before the first answer ever.
  The table does this by comparing its committed query with the
  `answered` each window brings, so the screen never calls
  `SetLoading` and never moves the cursor. The cursor stays on the
  stale rows, which can be read and scrolled, and goes to the top when
  the committed query's answer lands. `Stale()` lets a verb check.
- A remote sort is **staged** until sort input has been quiet for
  `Options.SortDebounce` (400ms), so `]` `]` `s` is one request. A
  filter commit carries a staged sort with it.
- Scrolling asks only once the viewport has been still for
  `source.Options.ViewportDelay` (150ms), and not at all while the
  committed query is unanswered — the stale rows' positions mean
  nothing in the next query. While rows on screen are `·`
  placeholders the border reads `⠙ loading rows 201–300`; a page that
  failed reads `✗ failed loading rows …` until it is scrolled away
  from or refetched. The border is where every "waiting on the
  server" signal lives.
- Every request carries `Query.Ctx`, cancelled when a newer request
  supersedes it. Pass it to your HTTP call. `Options.Context` is the
  parent; `Model.Cancel()` stops everything.
- A failed query stays stale, with `✗ failed` on the border and the
  user's filter and sort kept; committing it again, or `Refresh`,
  retries. Nothing retries automatically.
- A **refused sort** is not a failure. When the fetch marks its error
  with `remote.Refused(err)` (an API that lists a sort column and then
  400s on it) and the query differs from the answered one in its sort
  alone, the table goes back to the answered sort with **no request**,
  makes the column unavailable for its life (`[` `]` `s` and header
  clicks skip it, its title dims; `State`/`Restore` carry it), and
  `pkg/remote` returns `table.SortRefusedMsg{Column, Title, Err}`. On the
  first load it drops the sort and asks once more unsorted. Nothing is
  posted for you: the screen turns the message into a notice. The fetch
  decides what is a refusal — tuilib never guesses from a status code —
  and `errors.Is(err, remote.ErrRefused)` checks it. A screen driving
  `pkg/source` itself does the same with `source.Revert()` and
  `table.RefuseSort(col)`.
- The **query history** — each committed query answered (with how
  long it took), failed or cancelled — leaves `pkg/source` as neutral
  messages that the app shell writes to the output console (rule 14),
  failures on the statusbar too. The screen writes none of it.

Both durations follow `logview.MaxLines`: zero means the default,
negative means immediate. Across `SetTheme` (rule 4), `State()` /
`Restore` carry all of it — the window and the query it answers, a
failure, a staged sort — and a `pkg/remote` view does it in
`Restyle`.

Pagination is a wire protocol, not a UI. The user scrolls; windows
arrive under them. Don't add `n`/`p` page keys — they collide with
rule 25's reservations and impose a second navigation model on a
component that already scrolls. See `examples/remotedata/records`.

From [.agents/rules/29-back-a-table-with-a-remote-source.md](https://github.com/jsdrews/tuilib/blob/v0.50.0/.agents/rules/29-back-a-table-with-a-remote-source.md).
